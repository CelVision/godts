package lobby

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func (s *Server) handleAdminDbTables(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	tables, err := s.Store.ListAdminTables(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取数据库表信息失败: "+err.Error())
		return
	}
	out := make([]protocol.AdminDbTableSummary, 0, len(tables))
	for _, t := range tables {
		cols := make([]protocol.AdminDbColumnInfo, 0, len(t.Columns))
		for _, c := range t.Columns {
			cols = append(cols, protocol.AdminDbColumnInfo{
				Name:       c.Name,
				Type:       c.Type,
				NotNull:    c.NotNull,
				PrimaryKey: c.PrimaryKey,
				Redacted:   c.Redacted,
			})
		}
		out = append(out, protocol.AdminDbTableSummary{
			Name:     t.Name,
			RowCount: t.RowCount,
			Columns:  cols,
		})
	}
	writeJSON(w, http.StatusOK, protocol.AdminDbTablesResponse{Tables: out})
}

func (s *Server) handleAdminDbTableRows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	table := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/db/tables/"), "/")
	if table == "" || strings.Contains(table, "/") {
		writeError(w, http.StatusBadRequest, "无效表名")
		return
	}
	qp := r.URL.Query()
	limit := 50
	if v, err := strconv.Atoi(qp.Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	offset := 0
	if v, err := strconv.Atoi(qp.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	res, err := s.Store.QueryAdminTableRows(r.Context(), table, qp.Get("q"), limit, offset)
	if errors.Is(err, store.ErrDisallowedAdminTable) {
		writeError(w, http.StatusBadRequest, "该表不在管理后台白名单内")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询数据表失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, protocol.AdminDbTableRowsResponse{
		Table:   res.Table,
		Total:   res.Total,
		Limit:   res.Limit,
		Offset:  res.Offset,
		Columns: res.Columns,
		Rows:    res.Rows,
	})
}

func (s *Server) handleAdminDbQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		SQL string `json:"sql"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	res, err := s.Store.RunAdminReadOnlySQL(r.Context(), req.SQL, 200)
	if errors.Is(err, store.ErrInvalidReadOnlySQL) {
		s.recordAdminAudit(r, admin, "db.query", "sql", struct {
			SQL string `json:"sql"`
			Err string `json:"error"`
		}{SQL: req.SQL, Err: err.Error()}, "rejected")
		writeError(w, http.StatusBadRequest, "只读 SQL 校验未通过: "+err.Error())
		return
	}
	if err != nil {
		s.recordAdminAudit(r, admin, "db.query", "sql", struct {
			SQL string `json:"sql"`
			Err string `json:"error"`
		}{SQL: req.SQL, Err: err.Error()}, "error")
		writeError(w, http.StatusBadRequest, "只读查询执行失败: "+err.Error())
		return
	}
	s.recordAdminAudit(r, admin, "db.query", "sql", struct {
		SQL      string `json:"sql"`
		RowCount int    `json:"rowCount"`
	}{SQL: req.SQL, RowCount: res.RowCount}, "ok")
	writeJSON(w, http.StatusOK, protocol.AdminDbQueryResponse{
		Columns:    res.Columns,
		Rows:       res.Rows,
		RowCount:   res.RowCount,
		Truncated:  res.Truncated,
		DurationMs: res.DurationMs,
	})
}

func categoryForConfigRelPath(rel string) (string, bool) {
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, "..") {
		return "", false
	}
	if !strings.HasSuffix(strings.ToLower(rel), ".json") {
		return "", false
	}
	parts := strings.Split(rel, "/")
	switch len(parts) {
	case 1:
		if parts[0] == "" || parts[0] == "." {
			return "", false
		}
		return "core", true
	case 2:
		if (parts[0] == "items" || parts[0] == "maps") && parts[1] != "" && parts[1] != "." {
			return parts[0], true
		}
		return "", false
	default:
		return "", false
	}
}

func resolveAllowedConfigPath(dataDir, rel string) (absPath string, cleanRel string, category string, err error) {
	if strings.TrimSpace(dataDir) == "" {
		return "", "", "", errors.New("服务端未配置 DataDir 路径")
	}
	cat, ok := categoryForConfigRelPath(rel)
	if !ok {
		return "", "", "", errors.New("路径不在允许编辑的白名单目录（仅允许 data/*.json、items/*.json、maps/*.json）")
	}
	cleanRel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	absDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return "", "", "", err
	}
	realDataDir, err := filepath.EvalSymlinks(absDataDir)
	if err != nil {
		realDataDir = absDataDir
	}
	candidate := filepath.Join(realDataDir, filepath.FromSlash(cleanRel))
	if linfo, statErr := os.Lstat(candidate); statErr == nil && (linfo.Mode()&os.ModeSymlink) != 0 {
		return "", "", "", errors.New("禁止访问符号链接配置文件")
	}
	relCheck, err := filepath.Rel(realDataDir, candidate)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(os.PathSeparator)) {
		return "", "", "", errors.New("非法路径穿越")
	}
	return candidate, cleanRel, cat, nil
}

func collectAllowedConfigFiles(dataDir string) ([]protocol.AdminConfigFileSummary, error) {
	absDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	var out []protocol.AdminConfigFileSummary
	scanDir := func(subDir string) error {
		dirPath := absDataDir
		if subDir != "" {
			dirPath = filepath.Join(absDataDir, subDir)
		}
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		for _, ent := range entries {
			if ent.IsDir() || (ent.Type()&os.ModeSymlink) != 0 {
				continue
			}
			name := ent.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".json") {
				continue
			}
			rel := name
			if subDir != "" {
				rel = subDir + "/" + name
			}
			cat, ok := categoryForConfigRelPath(rel)
			if !ok {
				continue
			}
			info, err := ent.Info()
			if err != nil {
				continue
			}
			out = append(out, protocol.AdminConfigFileSummary{
				Path:       rel,
				Category:   cat,
				SizeBytes:  info.Size(),
				ModifiedAt: info.ModTime().UTC(),
			})
		}
		return nil
	}
	if err := scanDir(""); err != nil {
		return nil, err
	}
	if err := scanDir("items"); err != nil {
		return nil, err
	}
	if err := scanDir("maps"); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (s *Server) handleAdminConfigsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	if gd == nil || gd.DataDir == "" {
		writeError(w, http.StatusBadRequest, "服务端未配置 DataDir 路径")
		return
	}
	files, err := collectAllowedConfigFiles(gd.DataDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "枚举配置文件失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, protocol.AdminConfigsListResponse{
		DataDir: gd.DataDir,
		Files:   files,
	})
}

func (s *Server) handleAdminConfigRefs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	items := make(map[string]protocol.AdminConfigRefItem)
	npcs := make(map[string]protocol.AdminConfigRefNpc)
	maps := make(map[string]protocol.AdminConfigRefMap)
	skills := make(map[string]protocol.AdminConfigRefSkill)
	if gd != nil {
		for _, tmpl := range gd.Templates {
			if tmpl == nil || tmpl.TemplateID == "" {
				continue
			}
			items[tmpl.TemplateID] = protocol.AdminConfigRefItem{
				TemplateID: tmpl.TemplateID,
				Name:       tmpl.Name,
				Kind:       tmpl.Kind,
				Effect:     tmpl.Effect,
				Stack:      tmpl.Stack,
			}
		}
		for _, n := range gd.NPCs.NPCs {
			npcs[strconv.Itoa(n.ID)] = protocol.AdminConfigRefNpc{
				ID:     n.ID,
				Name:   n.Name,
				TypeID: n.TypeID,
				Tier:   n.AIProfile.Tier,
			}
		}
		for _, m := range gd.Maps {
			maps[strconv.Itoa(m.ID)] = protocol.AdminConfigRefMap{
				ID:   m.ID,
				Name: m.Name,
			}
		}
		for _, sk := range gd.Skills.Skills {
			skills[sk.ID] = protocol.AdminConfigRefSkill{
				ID:               sk.ID,
				Name:             sk.Name,
				Scope:            string(sk.Scope),
				Kind:             sk.Kind,
				DIYAllowed:       sk.DIYAllowed,
				MaxLevel:         sk.MaxLevel,
				Desc:             sk.Desc,
				DefaultAITrigger: sk.AITrigger,
			}
		}
	}
	writeJSON(w, http.StatusOK, protocol.AdminConfigRefsResponse{
		Items:  items,
		NPCs:   npcs,
		Maps:   maps,
		Skills: skills,
	})
}

func (s *Server) handleAdminConfigFile(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	gd := s.currentGameData()
	if gd == nil || gd.DataDir == "" {
		writeError(w, http.StatusBadRequest, "服务端未配置 DataDir 路径")
		return
	}

	switch r.Method {
	case http.MethodGet:
		relPath := r.URL.Query().Get("path")
		absPath, cleanRel, cat, err := resolveAllowedConfigPath(gd.DataDir, relPath)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		raw, err := os.ReadFile(absPath)
		if err != nil {
			if os.IsNotExist(err) {
				writeError(w, http.StatusNotFound, "配置文件不存在")
				return
			}
			writeError(w, http.StatusInternalServerError, "读取配置文件失败")
			return
		}
		info, _ := os.Stat(absPath)
		var modAt time.Time
		if info != nil {
			modAt = info.ModTime().UTC()
		}
		writeJSON(w, http.StatusOK, protocol.AdminConfigFileContentResponse{
			Path:       cleanRel,
			Category:   cat,
			Content:    string(raw),
			SHA256:     sha256HexBytes(raw),
			SizeBytes:  int64(len(raw)),
			ModifiedAt: modAt,
		})

	case http.MethodPut:
		var req struct {
			Path           string `json:"path"`
			Content        string `json:"content"`
			ExpectedSHA256 string `json:"expectedSha256"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
		s.devMu.Lock()
		defer s.devMu.Unlock()

		gd = s.currentGameData()
		absPath, cleanRel, _, err := resolveAllowedConfigPath(gd.DataDir, req.Path)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		curRaw, err := os.ReadFile(absPath)
		if err != nil {
			if os.IsNotExist(err) {
				writeError(w, http.StatusNotFound, "仅允许更新已存在的白名单配置文件")
				return
			}
			writeError(w, http.StatusInternalServerError, "读取原配置文件失败")
			return
		}
		oldHash := sha256HexBytes(curRaw)
		if exp := strings.TrimSpace(req.ExpectedSHA256); exp != "" && !strings.EqualFold(exp, oldHash) {
			writeError(w, http.StatusConflict, "配置文件已在磁盘上被修改，请刷新后再保存")
			return
		}

		// Normalize UTF-8 No-BOM + LF and validate JSON before attempting reload.
		normalized := strings.TrimPrefix(req.Content, "\uFEFF")
		normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
		normalized = strings.ReplaceAll(normalized, "\r", "\n")
		if normalized != "" && !strings.HasSuffix(normalized, "\n") {
			normalized += "\n"
		}
		newBytes := []byte(normalized)
		if !json.Valid(newBytes) {
			writeError(w, http.StatusBadRequest, "JSON 语法错误，已拒绝写入")
			return
		}
		newHash := sha256HexBytes(newBytes)

		nextGD, err := s.commitDevDataChange([]string{absPath}, func(_ *config.GameData) error {
			return os.WriteFile(absPath, newBytes, 0o644)
		})
		if err != nil {
			s.recordAdminAudit(r, admin, "config.update", cleanRel, struct {
				Err string `json:"error"`
			}{Err: err.Error()}, "rollback")
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.recordAdminAudit(r, admin, "config.update", cleanRel, struct {
			OldSHA256 string `json:"oldSha256"`
			NewSHA256 string `json:"newSha256"`
		}{OldSHA256: oldHash, NewSHA256: newHash}, "ok")
		writeJSON(w, http.StatusOK, protocol.AdminConfigSaveResponse{
			Saved:    true,
			Path:     cleanRel,
			SHA256:   newHash,
			Reloaded: true,
			Health:   nextGD.Health,
		})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	qp := r.URL.Query()
	limit := 50
	if v, err := strconv.Atoi(qp.Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	offset := 0
	if v, err := strconv.Atoi(qp.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := s.Store.ListAdminAuditLogs(r.Context(), qp.Get("action"), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取审计日志失败")
		return
	}
	writeJSON(w, http.StatusOK, protocol.AdminAuditListResponse[store.AdminAuditLog]{
		Total:  total,
		Limit:  limit,
		Offset: offset,
		Items:  items,
	})
}

func (s *Server) handleAdminBackupDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	tmpDir, err := os.MkdirTemp("", "dts2d-db-backup-*")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "创建临时备份目录失败")
		return
	}
	defer os.RemoveAll(tmpDir)

	snapPath := filepath.Join(tmpDir, "snapshot.db")
	if err := s.Store.BackupSQLiteSnapshot(r.Context(), snapPath); err != nil {
		writeError(w, http.StatusInternalServerError, "生成 SQLite 在线快照失败: "+err.Error())
		return
	}
	f, err := os.Open(snapPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取快照文件失败")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取快照信息失败")
		return
	}

	filename := fmt.Sprintf("dts2d-backup-%s.db", time.Now().UTC().Format("20060102-150405"))
	s.recordAdminAudit(r, admin, "backup.db", filename, struct {
		SizeBytes int64 `json:"sizeBytes"`
	}{SizeBytes: info.Size()}, "ok")

	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

func (s *Server) handleAdminBackupData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	gd := s.currentGameData()
	if gd == nil || gd.DataDir == "" {
		writeError(w, http.StatusBadRequest, "服务端未配置 DataDir 路径")
		return
	}
	files, err := collectAllowedConfigFiles(gd.DataDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "收集配置文件列表失败")
		return
	}

	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	for _, fmeta := range files {
		absPath, cleanRel, _, err := resolveAllowedConfigPath(gd.DataDir, fmeta.Path)
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(absPath)
		if err != nil {
			continue
		}
		hdr := &tar.Header{
			Name:    "data/" + cleanRel,
			Mode:    0o644,
			Size:    int64(len(raw)),
			ModTime: fmeta.ModifiedAt,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			_ = tw.Close()
			_ = gzw.Close()
			writeError(w, http.StatusInternalServerError, "写入配置备份归档失败")
			return
		}
		if _, err := tw.Write(raw); err != nil {
			_ = tw.Close()
			_ = gzw.Close()
			writeError(w, http.StatusInternalServerError, "写入配置备份归档失败")
			return
		}
	}
	if err := tw.Close(); err != nil {
		_ = gzw.Close()
		writeError(w, http.StatusInternalServerError, "封装归档失败")
		return
	}
	if err := gzw.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "压缩归档失败")
		return
	}

	filename := fmt.Sprintf("dts2d-data-%s.tar.gz", time.Now().UTC().Format("20060102-150405"))
	s.recordAdminAudit(r, admin, "backup.data", filename, struct {
		FileCount int   `json:"fileCount"`
		SizeBytes int64 `json:"sizeBytes"`
	}{FileCount: len(files), SizeBytes: int64(buf.Len())}, "ok")

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
