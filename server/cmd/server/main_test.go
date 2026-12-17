package main

import "testing"

func TestIsLoopbackListenAddr(t *testing.T) {
	allowed := []string{
		"127.0.0.1:9090",
		"[::1]:9090",
		"localhost:9090",
	}
	for _, addr := range allowed {
		if !isLoopbackListenAddr(addr) {
			t.Errorf("expected %q to be treated as loopback", addr)
		}
	}

	rejected := []string{
		"",
		":9090",
		"0.0.0.0:9090",
		"[::]:9090",
		"192.168.1.25:9090",
		"34.150.27.71:9090",
		"not-an-addr",
	}
	for _, addr := range rejected {
		if isLoopbackListenAddr(addr) {
			t.Errorf("expected %q NOT to be treated as loopback", addr)
		}
	}
}
