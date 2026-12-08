// Package cli provides the OAuth2 callback server for the CLI.
package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// startCallbackServer starts an HTTP server on the given port and waits for
// a single OAuth2 callback. Returns the authorization code from the query.
func startCallbackServer(port int, expectedState string) (string, error) {
	type result struct {
		code string
		err  error
	}
	ch := make(chan result, 1)

	mux := http.NewServeMux()
	var once sync.Once
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		handled := false
		once.Do(func() {
			handled = true
			var res result
			defer func() { ch <- res }()
			q := r.URL.Query()
			states := q["state"]
			if expectedState == "" || len(states) != 1 || states[0] != expectedState {
				res.err = fmt.Errorf("invalid OAuth2 state")
				http.Error(w, "Invalid OAuth2 state", http.StatusBadRequest)
				return
			}
			code := q.Get("code")
			errStr := q.Get("error")
			if errStr != "" {
				res.err = fmt.Errorf("authorization error: %s (%s)", errStr, q.Get("error_description"))
				http.Error(w, "Authorization failed", http.StatusBadRequest)
				return
			}
			if code == "" {
				res.err = fmt.Errorf("no authorization code received")
				http.Error(w, "Missing authorization code", http.StatusBadRequest)
				return
			}
			res.code = code
			_, _ = fmt.Fprint(w, "Authorization successful! You may close this window.")
		})
		if !handled {
			http.Error(w, "Callback already received", http.StatusBadRequest)
		}
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return "", fmt.Errorf("listen on callback address: %w", err)
	}
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(listener) }()

	// Wait for callback or timeout
	select {
	case res := <-ch:
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		_ = srv.Close()
		if res.err != nil {
			return "", res.err
		}
		return res.code, nil
	case err := <-serveErr:
		_ = srv.Close()
		return "", fmt.Errorf("serve callback: %w", err)
	case <-time.After(5 * time.Minute):
		_ = srv.Close()
		return "", fmt.Errorf("timed out waiting for authorization (5 minutes)")
	}
}
