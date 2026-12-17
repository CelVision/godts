package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "1" || v == "true" || v == "yes"
}

func envBoolDefault(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}

func isLoopbackListenAddr(addr string) bool {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return false
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func main() {
	dataDir := flag.String("data", "./data", "path to normalized JSON game data directory")
	dbPath := flag.String("db", "./dts2d.db", "path to SQLite database file")
	addr := flag.String("addr", envOrDefault("DTS2D_ADDR", ":8080"), "player HTTP/WS listen address")
	imgDir := flag.String("img-dir", "../client/public/img", "path to static /img/ directory")
	webDir := flag.String("web-dir", "../client/dist", "path to built player PixiJS/Vue client dist directory")
	adminAddr := flag.String("admin-addr", envOrDefault("DTS2D_ADMIN_ADDR", "127.0.0.1:9090"), "isolated admin HTTP listen address (empty disables admin plane)")
	adminWebDir := flag.String("admin-web-dir", "../client/dist-admin", "path to built admin console dist directory")
	adminAllowRemote := flag.Bool("admin-allow-remote", envBool("DTS2D_ADMIN_ALLOW_REMOTE"), "allow binding -admin-addr to a non-loopback address (requires strong DTS2D_AUTH_SECRET)")
	regChallenge := flag.Bool("reg-challenge", envBoolDefault("DTS2D_REG_CHALLENGE", true), "require anti-spam registration challenge (built-in PNG CAPTCHA or Turnstile)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	gd, err := config.LoadAll(*dataDir)
	if err != nil {
		log.Fatalf("load config baseline failed: %v", err)
	}

	repo, err := store.OpenSQLite(ctx, *dbPath)
	if err != nil {
		log.Fatalf("open sqlite store failed: %v", err)
	}
	defer func() {
		if err := repo.Close(); err != nil {
			log.Printf("close store error: %v", err)
		}
	}()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	defaultRoom := rooms.DefaultRoom()
	lobbySrv := lobby.NewServer(gd, repo, rooms, *imgDir, *webDir)
	lobbySrv.SetAdminWebDir(*adminWebDir)
	lobbySrv.Security.SetRequireRegisterChallenge(*regChallenge)
	defer lobbySrv.Close()

	log.Printf("Security posture: %s", lobbySrv.Security.Summary())

	originPolicy := "any (InsecureSkipVerify)"
	if !lobbySrv.WS.InsecureSkipVerify {
		if len(lobbySrv.WS.OriginPatterns) == 0 {
			originPolicy = "same-origin"
		} else {
			originPolicy = strings.Join(lobbySrv.WS.OriginPatterns, ",")
		}
	}
	log.Printf("WS config: compression=%s writeTimeout=%s originPolicy=%s",
		lobbySrv.WS.CompressionName, lobbySrv.WS.WriteTimeout, originPolicy)
	if lobbySrv.Auth.IsEphemeralSecret() {
		log.Printf("WARNING: DTS2D_AUTH_SECRET is not set; using ephemeral secret (login sessions invalidate on restart)")
	}

	cleanAdminAddr := strings.TrimSpace(*adminAddr)
	if cleanAdminAddr != "" {
		if isLoopbackListenAddr(cleanAdminAddr) {
			lobbySrv.SetAdminAddrMode("loopback")
		} else {
			if !*adminAllowRemote {
				log.Fatalf("REFUSED: -admin-addr %q is not loopback; bind 127.0.0.1:9090 or pass -admin-allow-remote with strong DTS2D_AUTH_SECRET", cleanAdminAddr)
			}
			if !lobbySrv.Auth.HasStrongSecret() {
				log.Fatalf("REFUSED: -admin-allow-remote requires a non-ephemeral DTS2D_AUTH_SECRET (>= 32 bytes)")
			}
			lobbySrv.SetAdminAddrMode("remote")
			log.Printf("WARNING: admin listener bound to non-loopback address %s (-admin-allow-remote enabled)", cleanAdminAddr)
		}
	}

	playerSrv := &http.Server{
		Addr:              *addr,
		Handler:           lobbySrv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	var adminSrv *http.Server
	if cleanAdminAddr != "" {
		adminSrv = &http.Server{
			Addr:              cleanAdminAddr,
			Handler:           lobbySrv.AdminRoutes(),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      60 * time.Second,
			IdleTimeout:       120 * time.Second,
			MaxHeaderBytes:    1 << 20,
		}
	}

	go func() {
		log.Printf("PHPDTS-2D player plane listening on %s (30Hz defaultRoom=%s, maps=%d, npcs=%d, clubs=%d)",
			*addr, defaultRoom.ID, len(gd.Maps), len(gd.NPCs.NPCs), len(gd.Clubs.Clubs))
		if err := playerSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("player http server error: %v", err)
		}
	}()

	if adminSrv != nil {
		go func() {
			log.Printf("PHPDTS-2D admin plane listening on %s (adminWebDir=%s)", cleanAdminAddr, *adminWebDir)
			if err := adminSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Fatalf("admin http server error: %v", err)
			}
		}()
	} else {
		log.Printf("PHPDTS-2D admin plane disabled (-admin-addr is empty)")
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := playerSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("player http shutdown error: %v", err)
	}
	if adminSrv != nil {
		if err := adminSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("admin http shutdown error: %v", err)
		}
	}
}
