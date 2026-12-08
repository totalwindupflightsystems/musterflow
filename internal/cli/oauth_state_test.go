package cli

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/totalwindupflightsystems/musterflow/internal/app"
)

func TestLoginInvalidStateNeverStoresCredential(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"wrong", "code=good-code&state=wrong"},
		{"missing", "code=good-code"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			bin := filepath.Join(home, "bin")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(bin, "xdg-open"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			dataDir := t.TempDir()
			SetDataDir(dataDir)
			defer SetDataDir("")
			port := freePort(t)
			root := NewRootCommand(app.NewRegistry(dataDir))
			root.SetArgs([]string{"auth", "login", "invalid-state", "--client-id", "client", "--client-secret", "secret", "--auth-url", "http://127.0.0.1/authorize", "--token-url", "http://127.0.0.1/token", "--redirect-port", fmt.Sprint(port)})
			done := make(chan error, 1)
			go func() { done <- root.Execute() }()
			waitForCallbackServer(t, port)
			resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/callback?%s", port, tc.query))
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", resp.StatusCode)
			}
			select {
			case err := <-done:
				if err == nil {
					t.Error("login succeeded for invalid state")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("login did not abort")
			}
			for _, path := range []string{filepath.Join(dataDir, "config.yaml"), filepath.Join(home, ".musterflow", "tokens")} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("credential store %s exists or is inaccessible: %v", path, err)
				}
			}
		})
	}
}
