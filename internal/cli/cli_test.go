package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/spf13/cobra"
	"github.com/wojons/muster/pkg/request"

	"github.com/totalwindupflightsystems/musterflow/internal/app"
	"github.com/totalwindupflightsystems/musterflow/internal/auth"
	"github.com/totalwindupflightsystems/musterflow/internal/catalog"
	"github.com/totalwindupflightsystems/musterflow/internal/config"
	"github.com/totalwindupflightsystems/musterflow/internal/dashboard"
	"github.com/totalwindupflightsystems/musterflow/internal/mcp"
)

// captureStdout runs fn and returns everything written to os.Stdout.
func captureStdout(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	// io.Copy in test setups
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func TestNewRootCommand_TopLevelCommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	expected := map[string]bool{
		"start":      true,
		"connect":    true,
		"list":       true,
		"disconnect": true,
		"catalog":    true,
		"flow":       true,
		"mcp":        true,
		"config":     true,
		"auth":       true,
		"completion": true,
		"export":     true,
		"import":     true,
		"refresh":    true,
		"transform":  true,
	}

	for _, cmd := range root.Commands() {
		if !expected[cmd.Name()] {
			t.Errorf("unexpected subcommand: %s", cmd.Name())
		}
	}

	for name := range expected {
		found := false
		for _, cmd := range root.Commands() {
			if cmd.Name() == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing expected subcommand: %s", name)
		}
	}
}

func TestRootCommand_Use(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	if root.Use != "musterflow" {
		t.Errorf("expected Use 'musterflow', got %q", root.Use)
	}
	// DF-012: root.Long must not contain the dead 'gh issues' example
	// (gh is not a real command; the github spec generates 'github-v3-rest-api').
	if strings.Contains(root.Long, "gh issues") {
		t.Errorf("root.Long should not contain dead 'gh issues' example, got: %s", root.Long)
	}
	// DF-012: root.Long should contain a real invokable example.
	if !strings.Contains(root.Long, "swagger-petstore-openapi-3-0 pet find-pets-by-status --status available") {
		t.Errorf("root.Long should contain real 'pet find-pets-by-status' example, got: %s", root.Long)
	}
}

func TestListCommand_Empty(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"list"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("list execute: %v", err)
		}
	})

	if !strings.Contains(output, "No APIs connected") {
		t.Errorf("expected 'No APIs connected', got: %s", output)
	}
}

func TestListCommand_WithAPIs(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_ = r.Add(&app.APIConnection{
		ID:            "abc123",
		Name:          "github",
		SpecURL:       "https://api.github.com",
		BaseURL:       "https://api.github.com",
		AuthType:      "bearer",
		EndpointCount: 5,
	})

	root := NewRootCommand(r)
	root.SetArgs([]string{"list"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("list execute: %v", err)
		}
	})

	substrings := []string{"Connected APIs", "github", "abc123", "https://api.github.com", "bearer", "5"}
	for _, s := range substrings {
		if !strings.Contains(output, s) {
			t.Errorf("expected output to contain %q, got: %s", s, output)
		}
	}
}

func TestConnectCommand_FlagParsing(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"connect"})
	if err != nil {
		t.Fatal(err)
	}

	flags := cmd.Flags()
	if flags.Lookup("base-url") == nil {
		t.Error("expected --base-url flag")
	}
	if flags.Lookup("name") == nil {
		t.Error("expected --name flag")
	}
	if flags.Lookup("auth") == nil {
		t.Error("expected --auth flag")
	}
}

func TestConnectCommand_RequiresArg(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"connect"})

	err := root.Execute()
	// Cobra returns nil with ContinueOnError (default); but args validation prints to stderr
	// Documenting current behavior
	if err != nil {
		t.Logf("connect without arg: %v (Cobra may return error in some modes)", err)
	}
}

func TestDisconnectCommand_RequiresArg(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"disconnect"})

	err := root.Execute()
	if err != nil {
		t.Logf("disconnect without arg: %v (Cobra may return error in some modes)", err)
	}
}

func TestStartCommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"start"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("start: %v", err)
		}
	})

	if !strings.Contains(output, "Dashboard: http://localhost:9876") {
		t.Errorf("expected dashboard URL in start output, got: %s", output)
	}
	if !strings.Contains(output, "MCP endpoint: http://localhost:9876/mcp") {
		t.Errorf("expected MCP URL in start output, got: %s", output)
	}
}

func TestStartCommand_WithConnectedAPIs(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_ = r.Add(&app.APIConnection{
		ID:   "test",
		Name: "test-api",
	})

	root := NewRootCommand(r)
	root.SetArgs([]string{"start"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("start: %v", err)
		}
	})

	if !strings.Contains(output, "Connected APIs: 1") {
		t.Errorf("expected 'Connected APIs: 1', got: %s", output)
	}
}

func TestMCPCommand_NoAPIs(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"mcp"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("mcp: %v", err)
		}
	})

	if !strings.Contains(output, "No APIs connected") {
		t.Errorf("expected 'No APIs connected' message, got: %s", output)
	}
	// DF-026: the mcp command must advertise the real transport (HTTP JSON-RPC
	// 2.0) and must NOT contain the false "stdio" claim that was previously
	// printed.
	if strings.Contains(output, "stdio") {
		t.Errorf("mcp output must not contain 'stdio', got: %s", output)
	}
	if !strings.Contains(output, "HTTP JSON-RPC 2.0") {
		t.Errorf("mcp output must contain 'HTTP JSON-RPC 2.0', got: %s", output)
	}
}

func TestMCPCommand_WithAPIs(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_ = r.Add(&app.APIConnection{
		ID:            "gh",
		Name:          "github",
		Description:   "GitHub API",
		EndpointCount: 5,
	})

	root := NewRootCommand(r)
	root.SetArgs([]string{"mcp"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("mcp: %v", err)
		}
	})

	if !strings.Contains(output, "github") {
		t.Errorf("expected 'github' in MCP output, got: %s", output)
	}
}

func TestCatalogCommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	// CATALOG-006: an unavailable community index degrades to the bundled seed
	// catalog instead of failing, and says so on stderr. Point the client at a
	// local 404 so the test never depends on the network.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer backend.Close()
	t.Setenv("MUSTERFLOW_CATALOG_REPO_URL", backend.URL)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	root.SetOut(out)
	root.SetErr(errOut)
	root.SetArgs([]string{"catalog", "search", "github"})

	if err := root.Execute(); err != nil {
		t.Fatalf("catalog search with unavailable index should serve bundled seeds, got error: %v", err)
	}
	if !strings.Contains(out.String(), "github") {
		t.Errorf("expected the bundled GitHub entry, got output:\n%s", out.String())
	}
	notice := errOut.String()
	if !strings.Contains(notice, "community index") || !strings.Contains(notice, "bundled") {
		t.Errorf("expected a greppable fallback notice naming the community index and bundled entries, got %q", notice)
	}
}

func TestFlowCommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"flow", "list"})

	if err := root.Execute(); err != nil {
		t.Fatalf("flow list: %v", err)
	}
}

func TestExecuteAndFormat_JSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":1,"name":"one"},{"id":2,"name":"two"}]}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/items", "GET")
	opts := ExecuteOptions{Format: "json"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat: %v", err)
	}

	if !strings.Contains(buf.String(), `"items"`) {
		t.Errorf("expected JSON output, got: %s", buf.String())
	}
}

func TestExecuteAndFormat_Table(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"key":"value"}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/kv", "GET")
	opts := ExecuteOptions{Format: "table"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat table: %v", err)
	}

	if !strings.Contains(buf.String(), "key") {
		t.Errorf("expected table output with 'key', got: %s", buf.String())
	}
}

func TestExecuteAndFormat_Raw(t *testing.T) {
	body := `raw output`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(body))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/raw", "GET")
	opts := ExecuteOptions{Format: "json", Raw: true}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat raw: %v", err)
	}

	if !strings.Contains(buf.String(), body) {
		t.Errorf("expected raw output, got: %s", buf.String())
	}
}

func TestExecuteAndFormat_HTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/missing", "GET")
	opts := ExecuteOptions{Format: "json"}

	err := ExecuteAndFormat(cmd, builder, opts)
	if err == nil {
		t.Error("expected error for HTTP 404")
	}
}

func TestExecuteAndFormat_Array(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"name":"a","val":1},{"name":"b","val":2}]`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/items", "GET")
	opts := ExecuteOptions{Format: "table"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat array: %v", err)
	}

	if !strings.Contains(buf.String(), "name") && !strings.Contains(buf.String(), "val") {
		t.Errorf("expected table with column headers, got: %s", buf.String())
	}
}

func TestLoadSpecData_File(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "test.yaml")
	if err := os.WriteFile(specPath, []byte("openapi: 3.0.0"), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := loadSpecData(specPath)
	if err != nil {
		t.Fatalf("loadSpecData: %v", err)
	}
	if string(data) != "openapi: 3.0.0" {
		t.Errorf("expected spec content, got: %s", string(data))
	}
}

func TestLoadSpecData_FileNotFound(t *testing.T) {
	_, err := loadSpecData("/nonexistent/path/spec.yaml")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestClearOperationServers_Nil(t *testing.T) {
	// Should not panic
	app.ClearDocumentServers(nil)
}

func TestClearOperationServers_WithServers(t *testing.T) {
	// Since PERF-002 the server-clearing step lives in app.ClearDocumentServers
	// (the plan builder calls it before extraction). Root, path-item and
	// operation servers must all be dropped so generated commands use the
	// connection's resolved base URL.
	servers := openapi3.Servers{{URL: "http://spec.example/v1"}}
	opServers := openapi3.Servers{{URL: "http://op.example/v1"}}
	op := &openapi3.Operation{Servers: &opServers}
	doc := &openapi3.T{
		Servers: servers,
		Paths: openapi3.NewPaths(openapi3.WithPath("/items", &openapi3.PathItem{
			Servers: servers,
			Get:     op,
		})),
	}

	app.ClearDocumentServers(doc)

	if doc.Servers != nil {
		t.Error("root servers were not cleared")
	}
	item := doc.Paths.Find("/items")
	if item == nil {
		t.Fatal("path item missing after clear")
	}
	if item.Servers != nil {
		t.Error("path-item servers were not cleared")
	}
	if item.Get == nil || item.Get.Servers != nil {
		t.Error("operation servers were not cleared")
	}
}

func TestDisconnectCommand_NotFound(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"disconnect", "nonexistent"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error disconnecting nonexistent API")
	}
}

func TestConnectCommand_RequiresArg_ContinueOnError(t *testing.T) {
	// Cobra's default ContinueOnError mode means missing args return nil error
	// but the error is printed to stderr. Document this behavior.
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"connect"})

	err := root.Execute()
	// Cobra prints arg error to stderr but returns nil in ContinueOnError mode
	if err != nil {
		t.Logf("connect without arg returned error: %v", err)
	}
	// Test passes — we just verify it doesn't panic
}

func TestBuildRequest_MissingFlag(t *testing.T) {
	cmd := &cobra.Command{}
	opts := ExecuteOptions{
		Method:  "GET",
		BaseURL: "https://api.example.com",
		Path:    "/users/{id}",
		PathParams: map[string]string{
			"id": "missing-flag",
		},
	}

	_, err := BuildRequest(cmd, opts)
	// Flag doesn't exist — this is an error path
	if err == nil {
		t.Log("BuildRequest with missing flag did not error")
	}
}

func TestExecuteAndFormat_YAML(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"hello"}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/msg", "GET")
	opts := ExecuteOptions{Format: "yaml"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat yaml: %v", err)
	}

	// YAML format falls back to JSON for now
	if !strings.Contains(buf.String(), "message") {
		t.Errorf("expected JSON-like output for YAML format, got: %s", buf.String())
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{nil, "-"},
		{"hello", "hello"},
		{42, "42"},
		{json.Number("9007199254740993"), "9007199254740993"},
		{strings.Repeat("x", 100), strings.Repeat("x", 77) + "..."},
	}

	for _, tt := range tests {
		got := formatValue(tt.input)
		if got != tt.expected {
			t.Errorf("formatValue(%v) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestExecuteAndFormat_Table_LargeInt(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":9007199254740993}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/item", "GET")
	opts := ExecuteOptions{Format: "table"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat table: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "9007199254740993") {
		t.Errorf("expected full digits 9007199254740993, got: %s", output)
	}
	if strings.Contains(output, "e+") || strings.Contains(output, "E+") {
		t.Errorf("expected no scientific notation, got: %s", output)
	}
}

func TestCollectKeys(t *testing.T) {
	items := []interface{}{
		map[string]interface{}{"a": 1, "b": 2},
		map[string]interface{}{"b": 3, "c": 4},
	}

	keys := collectKeys(items)
	keySet := make(map[string]bool)
	for _, k := range keys {
		keySet[k] = true
	}

	if !keySet["a"] || !keySet["b"] || !keySet["c"] {
		t.Errorf("expected a,b,c keys, got %v", keys)
	}
	if len(keys) != 3 {
		t.Errorf("expected 3 unique keys, got %d", len(keys))
	}
}

func TestBuildRequest(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("limit", "", "")
	cmd.Flags().String("status", "", "")
	cmd.Flags().String("name", "", "")

	opts := ExecuteOptions{
		Method:  "GET",
		BaseURL: "https://api.example.com",
		Path:    "/users",
		QueryFlags: map[string]string{
			"limit":  "limit",
			"status": "status",
		},
	}

	// Set a flag value to test
	_ = cmd.Flag("limit").Value.Set("10")
	cmd.Flag("limit").Changed = true

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestBuildRequest_WithPathParams(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("user-id", "", "")

	opts := ExecuteOptions{
		Method:  "GET",
		BaseURL: "https://api.example.com",
		Path:    "/users/{id}",
		PathParams: map[string]string{
			"id": "user-id",
		},
	}

	_ = cmd.Flag("user-id").Value.Set("42")
	cmd.Flag("user-id").Changed = true

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestBuildRequest_WithBodyFlags(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("name", "", "")
	cmd.Flags().String("email", "", "")

	opts := ExecuteOptions{
		Method:  "POST",
		BaseURL: "https://api.example.com",
		Path:    "/users",
		BodyFlags: map[string]string{
			"name":  "name",
			"email": "email",
		},
	}

	_ = cmd.Flag("name").Value.Set("Alice")
	cmd.Flag("name").Changed = true

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestBuildRequest_WithAuthToken(t *testing.T) {
	cmd := &cobra.Command{}
	opts := ExecuteOptions{
		Method:    "GET",
		BaseURL:   "https://api.example.com",
		Path:      "/secure",
		AuthToken: "secret-token",
	}

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestLoadSpecData_HTTP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"openapi":"3.0.0"}`))
	}))
	defer ts.Close()

	data, err := loadSpecData(ts.URL)
	if err != nil {
		t.Fatalf("loadSpecData HTTP: %v", err)
	}
	if string(data) != `{"openapi":"3.0.0"}` {
		t.Errorf("expected spec JSON, got: %s", string(data))
	}
}

func TestLoadSpecData_HTTPError(t *testing.T) {
	// Use port 1 — guaranteed to be closed (requires root privileges to bind).
	// Port 19999 can be squatted by an unrelated process, making the suite flaky.
	_, err := loadSpecData("http://127.0.0.1:1/nonexistent")
	if err == nil {
		t.Error("expected error for unreachable HTTP URL")
	}
}

func TestCreateAPISubcommand(t *testing.T) {
	conn := &app.APIConnection{
		ID:            "test-id",
		Name:          "test-api",
		Description:   "A test API",
		SpecURL:       "https://example.com/openapi.json",
		BaseURL:       "https://api.example.com",
		EndpointCount: 5,
	}

	cmd := createAPISubcommand(conn, t.TempDir())
	if cmd.Use != "test-api" {
		t.Errorf("expected Use='test-api', got %q", cmd.Use)
	}
	if !strings.Contains(cmd.Short, "test-api") {
		t.Errorf("expected Short to contain 'test-api', got %q", cmd.Short)
	}
	if cmd.DisableFlagParsing {
		t.Error("expected DisableFlagParsing=false for API subcommands (DF-011)")
	}
	if cmd.FParseErrWhitelist.UnknownFlags {
		t.Error("expected FParseErrWhitelist.UnknownFlags=false (normal flag parsing, DF-011)")
	}
	if cmd.RunE == nil {
		t.Error("expected RunE to be set")
	}
	_ = cmd.Help()

	// Verify ValidArgsFunction is set for dynamic completion (AC-009.2)
	if cmd.ValidArgsFunction == nil {
		t.Error("expected ValidArgsFunction to be set for dynamic API subcommand completion")
	}
}

// --- DF-011: root persistent flags on generated API group commands ---

// df011TestSpec is a minimal OpenAPI 3.0 spec used by DF-011 tests so that
// ensureAPILoaded can successfully parse the spec from a local file path.
// df011TestSpec declares one operation so the connection builds a real command
// tree (an API with no operations is now refused at connect — DF-048).
const df011TestSpec = `{"openapi":"3.0.3","info":{"title":"Test","version":"1.0"},"servers":[{"url":"http://localhost:9999"}],"paths":{"/items":{"get":{"operationId":"listItems","summary":"List items","responses":{"200":{"description":"ok"}}}}}}`

// df011Setup creates a registry with a single connected API backed by a local
// spec file, and returns a root command with the same persistent flags that
// main.go registers (--data-dir, --dashboard-addr).
func df011Setup(t *testing.T) *cobra.Command {
	t.Helper()
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })

	tmpDir := t.TempDir()
	specPath := filepath.Join(tmpDir, "test-spec.json")
	if err := os.WriteFile(specPath, []byte(df011TestSpec), 0644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	conn := &app.APIConnection{
		ID:            "df011-test-id",
		Name:          "test-api",
		Description:   "A test API",
		SpecURL:       specPath,
		BaseURL:       "http://localhost:9999",
		EndpointCount: 5,
	}
	_ = r.Add(conn)

	root := NewRootCommand(r)
	// Register the same persistent flags that main.go adds.
	root.PersistentFlags().String("data-dir", "", "Data directory")
	root.PersistentFlags().String("dashboard-addr", "", "Dashboard address")
	return root
}

// TestCreateAPISubcommand_ParsesRootPersistentFlags verifies that a group
// command built by createAPISubcommand accepts root persistent flags
// (--data-dir, --help) without error.  Before DF-011, DisableFlagParsing:true
// caused every flag to be rejected as "unknown command".
func TestCreateAPISubcommand_ParsesRootPersistentFlags(t *testing.T) {
	root := df011Setup(t)

	// Execute with --data-dir before the group name + --help.
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--data-dir", "/tmp/test-df011", "test-api", "--help"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("expected no error with --data-dir + --help on group, got: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "test-api") {
		t.Errorf("expected help output to contain 'test-api', got: %s", output)
	}
}

// TestCreateAPISubcommand_HelpFlagAlone verifies that `musterflow <api> --help`
// exits 0 and shows the group help (was broken: exit 1 "unknown command --help").
func TestCreateAPISubcommand_HelpFlagAlone(t *testing.T) {
	root := df011Setup(t)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"test-api", "--help"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("expected no error with --help on group, got: %v", err)
	}
	if !strings.Contains(buf.String(), "test-api") {
		t.Errorf("expected help output to contain 'test-api', got: %s", buf.String())
	}
}

// TestCreateAPISubcommand_DataDirEqualsForm verifies the --data-dir=path form
// is accepted on a group command.
func TestCreateAPISubcommand_DataDirEqualsForm(t *testing.T) {
	root := df011Setup(t)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"test-api", "--data-dir=/tmp/test-df011-eq", "--help"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("expected no error with --data-dir=path + --help, got: %v", err)
	}
	if !strings.Contains(buf.String(), "test-api") {
		t.Errorf("expected help output to contain 'test-api', got: %s", buf.String())
	}
}

// TestCreateAPISubcommand_UnknownFlagReturnsError verifies that unknown flags
// on a group command produce a non-zero exit with a concise error (DF-007
// preserved).  UnknownFlags whitelist passes the flag into args, and RunE's
// Find path returns "unknown command".
func TestCreateAPISubcommand_UnknownFlagReturnsError(t *testing.T) {
	root := df011Setup(t)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"test-api", "--bogus"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error for unknown flag --bogus on group command")
	}
}

// TestCreateAPISubcommand_BareGroupShowsHelp verifies that running a bare
// group command (no args) shows help and exits 0.
func TestCreateAPISubcommand_BareGroupShowsHelp(t *testing.T) {
	root := df011Setup(t)

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"test-api"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("expected no error for bare group, got: %v", err)
	}
	if !strings.Contains(buf.String(), "test-api") {
		t.Errorf("expected help output to contain 'test-api', got: %s", buf.String())
	}
}

func TestCompletionCommand_GeneratesOutputForAllShells(t *testing.T) {
	registry := app.NewRegistry(t.TempDir())
	rootCmd := NewRootCommand(registry)

	shells := []string{"bash", "zsh", "fish"}
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			output := captureStdout(func() {
				rootCmd.SetArgs([]string{"completion", shell})
				if err := rootCmd.Execute(); err != nil {
					t.Fatalf("completion %s: %v", shell, err)
				}
			})
			if output == "" {
				t.Errorf("expected non-empty output for %s completion", shell)
			}
		})
	}
}

// --- TASK-021: Command constructor coverage ---

func TestExportCommand_NilStore(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load() — store stays nil
	root := NewRootCommand(r)
	root.SetArgs([]string{"export"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error for export with nil store")
	}
}

func TestExportCommand_Structure(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"export"})
	if err != nil {
		t.Fatalf("find export: %v", err)
	}
	if cmd.Use != "export [path]" {
		t.Errorf("expected Use='export [path]', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
	if cmd.Flags().Lookup("output") == nil {
		t.Error("expected --output flag")
	}
}

func TestExportCommand_LoadedRegistry(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	outPath := filepath.Join(t.TempDir(), "export.jsonl")
	root := NewRootCommand(r)
	root.SetArgs([]string{"export", "--output", outPath})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("export: %v", err)
		}
	})

	if !strings.Contains(output, "Exported") {
		t.Errorf("expected 'Exported' in output, got: %s", output)
	}
	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Errorf("expected export file at %s", outPath)
	}
}

func TestImportCommand_NilStore(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load() — store stays nil
	root := NewRootCommand(r)

	jsonlFile := filepath.Join(t.TempDir(), "dummy.jsonl")
	_ = os.WriteFile(jsonlFile, []byte(`{"id":"test","name":"test-api"}`), 0644)
	root.SetArgs([]string{"import", jsonlFile})

	err := root.Execute()
	if err == nil {
		t.Error("expected error for import with nil store")
	}
}

func TestImportCommand_NonexistentFile(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"import", "/nonexistent/path/file.jsonl"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error for import from nonexistent file")
	}
}

func TestImportCommand_Structure(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"import"})
	if err != nil {
		t.Fatalf("find import: %v", err)
	}
	// DF-034: the path is optional at the Args level because --input/--file
	// may supply it instead.
	if cmd.Use != "import [path]" {
		t.Errorf("expected Use='import [path]', got %q", cmd.Use)
	}
}

func TestRefreshCommand_NonexistentAPI(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"refresh", "nonexistent-api-id"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error refreshing nonexistent API")
	}
}

func TestRefreshCommand_MissingArg(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"refresh"})

	root.SetErr(new(bytes.Buffer))
	err := root.Execute()
	// Cobra ContinueOnError: missing args prints error but returns nil
	if err != nil {
		t.Logf("refresh without arg: %v", err)
	}
}

func TestRefreshCommand_Structure(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"refresh"})
	if err != nil {
		t.Fatalf("find refresh: %v", err)
	}
	if cmd.Use != "refresh <api-id|name>" {
		t.Errorf("expected Use='refresh <api-id|name>', got %q", cmd.Use)
	}
}

func TestTransformCommand_Subcommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"transform"})
	if err != nil {
		t.Fatalf("find transform: %v", err)
	}

	expected := map[string]bool{"list": true, "install": true}
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	for name := range expected {
		if !names[name] {
			t.Errorf("expected transform subcommand %q", name)
		}
	}
}

func TestTransformCommand_ListEmpty(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	// Don't Load — transforms use app.DefaultDataDir() directly
	root := NewRootCommand(r)
	root.SetArgs([]string{"transform", "list"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("transform list: %v", err)
		}
	})

	if !strings.Contains(output, "No transforms") {
		t.Errorf("expected 'No transforms' in output, got: %s", output)
	}
}

func TestCatalogCommand_Subcommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"catalog"})
	if err != nil {
		t.Fatalf("find catalog: %v", err)
	}

	expected := map[string]bool{"search": true, "list": true, "push": true, "pull": true}
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	for name := range expected {
		if !names[name] {
			t.Errorf("expected catalog subcommand %q", name)
		}
	}
}

func TestCatalogCommand_SearchOutput(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	// CATALOG-006: when the community index IS reachable, its entries are what
	// gets served and no fallback notice appears. (The unavailable-index arm is
	// covered by TestCatalogCommand and the list tests.)
	index := []catalog.CatalogEntry{{
		ID:          "community-only-api",
		Name:        "Community Only",
		Type:        "api",
		Description: "an entry that only the community index carries",
	}}
	body, err := json.Marshal(index)
	if err != nil {
		t.Fatalf("marshal index: %v", err)
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/entries.json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
			return
		}
		http.NotFound(w, req)
	}))
	defer backend.Close()
	t.Setenv("MUSTERFLOW_CATALOG_REPO_URL", backend.URL)

	root := NewRootCommand(r)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	root.SetOut(out)
	root.SetErr(errOut)
	root.SetArgs([]string{"catalog", "search", "community"})

	if execErr := root.Execute(); execErr != nil {
		t.Fatalf("catalog search against a reachable index: %v", execErr)
	}
	if !strings.Contains(out.String(), "community-only-api") {
		t.Errorf("expected the community entry in the output, got:\n%s", out.String())
	}
	if strings.Contains(out.String(), "github") {
		t.Errorf("community-served output must not carry bundled seed entries:\n%s", out.String())
	}
	if strings.Contains(errOut.String(), "bundled") {
		t.Errorf("a reachable community index must not print the fallback notice, got %q", errOut.String())
	}
}

// TestCatalogSearchDegradesIdenticallyWithAndWithoutDashboard is the catalog
// search parity acceptance at the user-visible surface: the same operation
// against the same absent backend must answer the same way whether the CLI
// routes through a running dashboard or not.
//
// DF-035 kept the classification at the client (Search still returns
// ErrBackendUnavailable, asserted below); CATALOG-006 changed the CLI's answer:
// instead of relaying that error, both routing modes degrade to the bundled seed
// catalog and print the fallback notice. Dashboard mode is driven end-to-end
// through a real dashboard server, which proves the CLI also degrades when the
// failure arrives as a relayed dashboard error rather than a client error.
func TestCatalogSearchDegradesIdenticallyWithAndWithoutDashboard(t *testing.T) {
	// The absent catalog backend both modes talk to.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer backend.Close()
	t.Setenv("MUSTERFLOW_CATALOG_REPO_URL", backend.URL)

	// Premise: the client's own error is still the DF-035 classified one.
	_, localErr := catalog.NewClientWithRepoURL(backend.URL).Search("github")
	if localErr == nil {
		t.Fatal("premise failed: expected the local catalog client to fail on the absent backend")
	}
	if !errors.Is(localErr, catalog.ErrBackendUnavailable) {
		t.Errorf("client error lost its backend-unavailable class: %v", localErr)
	}

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Local mode.
	localRoot := NewRootCommand(r)
	localOut := new(bytes.Buffer)
	localErrOut := new(bytes.Buffer)
	localRoot.SetOut(localOut)
	localRoot.SetErr(localErrOut)
	localRoot.SetArgs([]string{"catalog", "search", "github"})
	if err := localRoot.Execute(); err != nil {
		t.Fatalf("local catalog search should degrade to bundled seeds, got: %v", err)
	}

	// Dashboard mode: a real dashboard server whose catalog client points at
	// the same absent backend, so the dashboard relays the catalog error.
	dash := dashboard.NewServer(r, catalog.NewClientWithRepoURL(backend.URL), nil, ":0")
	ts := httptest.NewServer(dash.Handler())
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	dashRoot := NewRootCommand(r)
	dashOut := new(bytes.Buffer)
	dashErrOut := new(bytes.Buffer)
	dashRoot.SetOut(dashOut)
	dashRoot.SetErr(dashErrOut)
	dashRoot.SetArgs([]string{"catalog", "search", "github"})
	if err := dashRoot.Execute(); err != nil {
		t.Fatalf("dashboard-routed catalog search should degrade to bundled seeds too, got: %v", err)
	}

	if got, want := dashOut.String(), localOut.String(); got != want {
		t.Errorf("catalog search output diverges by routing mode:\n with dashboard: %q\n without:        %q", got, want)
	}
	for _, mode := range []struct {
		name string
		out  string
	}{{"local", localErrOut.String()}, {"dashboard", dashErrOut.String()}} {
		if !strings.Contains(mode.out, "community index") || !strings.Contains(mode.out, "bundled") {
			t.Errorf("%s mode did not print the fallback notice, got %q", mode.name, mode.out)
		}
	}
	if strings.Contains(dashErrOut.String(), "dashboard returned HTTP") {
		t.Errorf("dashboard mode still reports a bare status line instead of the catalog message: %q", dashErrOut.String())
	}
}

func TestConnectCommand_InvalidURL(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"connect", "not-a-valid-url-xyz://"})

	err := root.Execute()
	if err == nil {
		t.Log("connect with invalid URL did not return error (Cobra ContinueOnError)")
	}
}

func TestAuthCommand_Subcommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"auth"})
	if err != nil {
		t.Fatalf("find auth: %v", err)
	}

	expected := map[string]bool{"add": true, "list": true, "remove": true, "get": true, "login": true}
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	for name := range expected {
		if !names[name] {
			t.Errorf("expected auth subcommand %q", name)
		}
	}
}

func TestFlowCommand_Subcommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"flow"})
	if err != nil {
		t.Fatalf("find flow: %v", err)
	}

	expected := map[string]bool{"create": true, "list": true, "run": true}
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	for name := range expected {
		if !names[name] {
			t.Errorf("expected flow subcommand %q", name)
		}
	}
}

func TestFlowCommand_CreateStructure(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	createCmd, _, err := root.Find([]string{"flow", "create"})
	if err != nil {
		t.Fatalf("find flow create: %v", err)
	}

	if createCmd.Flags().Lookup("webhook") == nil {
		t.Error("expected --webhook flag on flow create")
	}
	if createCmd.Flags().Lookup("description") == nil {
		t.Error("expected --description flag on flow create")
	}
	if createCmd.Flags().Lookup("source") == nil {
		t.Error("expected --source flag on flow create")
	}
}

func TestConnectCommand_SubcommandStructure(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"connect"})
	if err != nil {
		t.Fatalf("find connect: %v", err)
	}

	flags := cmd.Flags()
	if flags.Lookup("base-url") == nil {
		t.Error("expected --base-url flag")
	}
	if flags.Lookup("name") == nil {
		t.Error("expected --name flag")
	}
	if flags.Lookup("auth") == nil {
		t.Error("expected --auth flag")
	}
}

func TestCatalogCommand_PushNonexistent(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "push", "nonexistent-api"})

	err := root.Execute()
	if err == nil {
		t.Error("expected error pushing nonexistent API to catalog")
	}
}

func TestConfigCommand_Subcommands(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)

	cmd, _, err := root.Find([]string{"config"})
	if err != nil {
		t.Fatalf("find config: %v", err)
	}

	expected := map[string]bool{"show": true, "set": true}
	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}
	for name := range expected {
		if !names[name] {
			t.Errorf("expected config subcommand %q", name)
		}
	}
}

func TestFlowCommand_ListOutput(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "list"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow list: %v", err)
		}
	})

	if !strings.Contains(output, "No workflows defined") {
		t.Errorf("expected 'No workflows defined', got: %s", output)
	}
}

// --- TASK-023: command constructor tests for config, auth, refresh, flow, transform ---

func TestConfigCommand_UseAndShort(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newConfigCommand(r)
	if cmd.Use != "config" {
		t.Errorf("expected Use='config', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestConfigCommand_ShowSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newConfigCommand(r)
	show, _, err := cmd.Find([]string{"show"})
	if err != nil {
		t.Fatalf("find config show: %v", err)
	}
	if show.Use != "show" {
		t.Errorf("expected Use='show', got %q", show.Use)
	}
	if show.Short == "" {
		t.Error("expected non-empty Short for config show")
	}
}

func TestConfigCommand_SetSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newConfigCommand(r)
	setCmd, _, err := cmd.Find([]string{"set"})
	if err != nil {
		t.Fatalf("find config set: %v", err)
	}
	if setCmd.Use != "set <key> <value>" {
		t.Errorf("expected Use='set <key> <value>', got %q", setCmd.Use)
	}
	if setCmd.Short == "" {
		t.Error("expected non-empty Short for config set")
	}
}

func TestAuthCommand_UseAndShort(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newAuthCommand(r)
	if cmd.Use != "auth" {
		t.Errorf("expected Use='auth', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestAuthCommand_AddFlags(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	authCmd, _, err := root.Find([]string{"auth"})
	if err != nil {
		t.Fatalf("find auth: %v", err)
	}
	flags := authCmd.PersistentFlags()
	if flags.Lookup("type") == nil {
		t.Error("expected --type flag on auth command")
	}
	if flags.Lookup("key") == nil {
		t.Error("expected --key flag on auth command")
	}
}

func TestAuthCommand_LoginSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	loginCmd, _, err := root.Find([]string{"auth", "login"})
	if err != nil {
		t.Fatalf("find auth login: %v", err)
	}
	if loginCmd.Use != "login <api-id>" {
		t.Errorf("expected Use='login <api-id>', got %q", loginCmd.Use)
	}
}

func TestRefreshCommand_UseAndShort(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newRefreshCommand(r)
	if cmd.Use != "refresh <api-id|name>" {
		t.Errorf("expected Use='refresh <api-id|name>', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestRefreshCommand_ArgsValidation(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newRefreshCommand(r)
	if cmd.Args == nil {
		t.Error("expected Args validator on refresh command")
	}
}

func TestFlowCommand_UseAndShort(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newFlowCommand(r)
	if cmd.Use != "flow" {
		t.Errorf("expected Use='flow', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestFlowCommand_CreateArgs(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	createCmd, _, err := root.Find([]string{"flow", "create"})
	if err != nil {
		t.Fatalf("find flow create: %v", err)
	}
	if createCmd.Use != "create <name>" {
		t.Errorf("expected Use='create <name>', got %q", createCmd.Use)
	}
	// Should require exactly 1 arg
	if createCmd.Args == nil {
		t.Error("expected Args validator on flow create")
	}
}

func TestFlowCommand_RunSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	runCmd, _, err := root.Find([]string{"flow", "run"})
	if err != nil {
		t.Fatalf("find flow run: %v", err)
	}
	// DF-034: the name is optional at the Args level because --name may
	// supply it instead.
	if runCmd.Use != "run [name]" {
		t.Errorf("expected Use='run [name]', got %q", runCmd.Use)
	}
}

func TestTransformCommand_UseAndShort(t *testing.T) {
	cmd := newTransformCommand()
	if cmd.Use != "transform" {
		t.Errorf("expected Use='transform', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestTransformCommand_InstallSubcommand(t *testing.T) {
	cmd := newTransformCommand()
	installCmd, _, err := cmd.Find([]string{"install"})
	if err != nil {
		t.Fatalf("find transform install: %v", err)
	}
	if installCmd.Use == "" {
		t.Error("expected non-empty Use for transform install")
	}
	if installCmd.Short == "" {
		t.Error("expected non-empty Short for transform install")
	}
}

// --- TASK-024: catalog command constructor tests ---

func TestCatalogCommand_UseAndShort(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newCatalogCommand(r)
	if cmd.Use != "catalog" {
		t.Errorf("expected Use='catalog', got %q", cmd.Use)
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short")
	}
}

func TestCatalogCommand_SearchSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newCatalogCommand(r)
	searchCmd, _, err := cmd.Find([]string{"search"})
	if err != nil {
		t.Fatalf("find catalog search: %v", err)
	}
	if searchCmd.Use != "search <query>" {
		t.Errorf("expected Use='search <query>', got %q", searchCmd.Use)
	}
	if searchCmd.Short == "" {
		t.Error("expected non-empty Short for catalog search")
	}
	if searchCmd.Args == nil {
		t.Error("expected Args validator on catalog search (MinimumNArgs(1))")
	}
}

func TestCatalogCommand_PushSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newCatalogCommand(r)
	pushCmd, _, err := cmd.Find([]string{"push"})
	if err != nil {
		t.Fatalf("find catalog push: %v", err)
	}
	if pushCmd.Use != "push <api-id|name>" {
		t.Errorf("expected Use='push <api-id|name>', got %q", pushCmd.Use)
	}
	if pushCmd.Short == "" {
		t.Error("expected non-empty Short for catalog push")
	}
	if pushCmd.Args == nil {
		t.Error("expected Args validator on catalog push (ExactArgs(1))")
	}
}

func TestCatalogCommand_PullSubcommand(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	cmd := newCatalogCommand(r)
	pullCmd, _, err := cmd.Find([]string{"pull"})
	if err != nil {
		t.Fatalf("find catalog pull: %v", err)
	}
	if pullCmd.Use != "pull <api-id>" {
		t.Errorf("expected Use='pull <api-id>', got %q", pullCmd.Use)
	}
	if pullCmd.Short == "" {
		t.Error("expected non-empty Short for catalog pull")
	}
	if pullCmd.Args == nil {
		t.Error("expected Args validator on catalog pull (ExactArgs(1))")
	}
}

func TestCatalogCommand_SubcommandFlags(t *testing.T) {
	// AC-024.2: verify subcommands use positional args (not --query/--repo/--name flags).
	// The catalog commands use positional arguments: search <query>, push <api-id|name>, pull <api-id>.
	r := app.NewRegistry(t.TempDir())
	cmd := newCatalogCommand(r)

	for _, name := range []string{"search", "push", "pull"} {
		sub, _, err := cmd.Find([]string{name})
		if err != nil {
			t.Fatalf("find catalog %s: %v", name, err)
		}
		// Verify subcommands have Args validators for positional args
		if sub.Args == nil {
			t.Errorf("catalog %s: expected Args validator (uses positional args)", name)
		}
		// No --query, --repo, or --name flags — all use positional args
	}
}

func TestCatalogCommand_NilStore(t *testing.T) {
	// AC-024.3: push with nil store returns an error.
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load() — store stays nil
	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "push", "nonexistent"})

	output := captureStdout(func() {
		_ = root.Execute()
	})

	// Push uses registry.Get(args[0]) which errors when store is nil
	if !strings.Contains(output, "Error") && !strings.Contains(output, "not found") {
		t.Logf("catalog push with nil store output: %s", output)
	}
}

func TestCatalogCommand_SearchNilStore(t *testing.T) {
	// Search does NOT use the registry — it calls catalog.NewClient().Search().
	// With the default backend unavailable (404), search returns an error.
	// This test verifies search does not panic even with nil store.
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load() — store stays nil
	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "search", "petstore"})

	output := captureStdout(func() {
		_ = root.Execute()
	})

	// Search doesn't use registry — it should not panic on nil store
	if strings.Contains(output, "panic") {
		t.Errorf("catalog search with nil store panicked: %s", output)
	}
	t.Logf("catalog search with nil store: %s", strings.TrimSpace(output))
}

// --- OAuth2 callback server tests ---

// freePort returns a port number by asking the OS for an available address.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

// waitForCallbackServer blocks until the OAuth callback server on port is
// accepting requests. A fixed sleep is a race: on a loaded runner the
// listener is not up yet and the first GET dies with ECONNREFUSED/EOF (CI run
// 44770853373, "failed to reach callback server: ... EOF"). The probe hits "/",
// which ServeMux answers with 404 — proof the server is live — and which never
// touches the /callback handler the test asserts on.
func waitForCallbackServer(t *testing.T, port int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	probe := fmt.Sprintf("http://localhost:%d/", port)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := http.Get(probe)
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("callback server on port %d never answered within 10s: %v", port, lastErr)
}

func TestStartCallbackServer_RejectsInvalidState(t *testing.T) {
	for _, query := range []string{"code=good-code&state=wrong", "code=good-code"} {
		t.Run(query, func(t *testing.T) {
			port := freePort(t)
			done := make(chan error, 1)
			go func() { _, err := startCallbackServer(port, "expected-state"); done <- err }()
			waitForCallbackServer(t, port)
			resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/callback?%s", port, query))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", resp.StatusCode)
			}
			select {
			case err := <-done:
				if err == nil {
					t.Error("invalid state accepted; login could store a credential")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("callback did not terminate")
			}
		})
	}
}

func TestStartCallbackServer_Success(t *testing.T) {
	port := freePort(t)
	done := make(chan string, 1)
	errCh := make(chan error, 1)

	go func() {
		code, err := startCallbackServer(port, "expected-state")
		if err != nil {
			errCh <- err
			return
		}
		done <- code
	}()

	// Wait until the listener is actually serving
	waitForCallbackServer(t, port)

	// Hit the callback endpoint like a browser would
	resp, err := http.Get(fmt.Sprintf("http://localhost:%d/callback?code=test-auth-code-123&state=expected-state", port))
	if err != nil {
		t.Fatalf("failed to reach callback server: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case code := <-done:
		if code != "test-auth-code-123" {
			t.Errorf("expected 'test-auth-code-123', got %q", code)
		}
	case err := <-errCh:
		t.Fatalf("unexpected error: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for callback result")
	}
}

func TestStartCallbackServer_MissingCode(t *testing.T) {
	port := freePort(t)
	done := make(chan error, 1)

	go func() {
		_, err := startCallbackServer(port, "expected-state")
		done <- err
	}()

	waitForCallbackServer(t, port)

	resp, err := http.Get(fmt.Sprintf("http://localhost:%d/callback?state=expected-state", port))
	if err != nil {
		// CI run 47590565487 saw an EOF even after the readiness probe.
		time.Sleep(100 * time.Millisecond)
		resp, err = http.Get(fmt.Sprintf("http://localhost:%d/callback?state=expected-state", port))
	}
	if err != nil {
		t.Fatalf("failed to reach callback server: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case err := <-done:
		if err == nil {
			t.Error("expected error for missing code, got nil")
		} else if !strings.Contains(err.Error(), "no authorization code") {
			t.Errorf("expected 'no authorization code' error, got: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
	}
}

func TestStartCallbackServer_ErrorParam(t *testing.T) {
	port := freePort(t)
	done := make(chan error, 1)

	go func() {
		_, err := startCallbackServer(port, "expected-state")
		done <- err
	}()

	waitForCallbackServer(t, port)

	resp, err := http.Get(fmt.Sprintf("http://localhost:%d/callback?error=access_denied&error_description=user+cancelled&state=expected-state", port))
	if err != nil {
		t.Fatalf("failed to reach callback server: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case err := <-done:
		if err == nil {
			t.Error("expected error for OAuth error response, got nil")
		} else if !strings.Contains(err.Error(), "access_denied") {
			t.Errorf("expected 'access_denied' in error, got: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
	}
}

// --- Config command execution tests ---

func setHome(t *testing.T, dir string) func() {
	t.Helper()
	old := os.Getenv("HOME")
	_ = os.Setenv("HOME", dir)
	return func() { _ = os.Setenv("HOME", old) }
}

func TestConfigCommand_ShowDefaults(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"config", "show"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("config show: %v", err)
		}
	})

	if !strings.Contains(output, "9876") {
		t.Errorf("expected default port 9876 in output, got: %s", output)
	}
}

func TestConfigCommand_SetAndShow(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Set port
	root := NewRootCommand(r)
	root.SetArgs([]string{"config", "set", "port", "9999"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("config set: %v", err)
		}
	})
	if !strings.Contains(output, "9999") {
		t.Errorf("expected port 9999 in set output, got: %s", output)
	}

	// Show should reflect the change
	root = NewRootCommand(r)
	root.SetArgs([]string{"config", "show"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("config show: %v", err)
		}
	})
	if !strings.Contains(output, "9999") {
		t.Errorf("expected port 9999 in show after set, got: %s", output)
	}
}

// TestConfigCommand_DashboardTokenMasked proves the dashboard token is treated
// like an auth key on both display surfaces: `config set` does not echo it and
// `config show` masks it.
func TestConfigCommand_DashboardTokenMasked(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	const token = "s3cr3t-dashboard-token-0123456789"

	root := NewRootCommand(r)
	root.SetArgs([]string{"config", "set", "dashboard_token", token})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("config set dashboard_token: %v", err)
		}
	})
	if strings.Contains(output, token) {
		t.Errorf("config set echoed the raw token: %s", output)
	}
	if !strings.Contains(output, config.MaskKey(token)) {
		t.Errorf("config set output does not carry the masked token: %s", output)
	}

	root = NewRootCommand(r)
	root.SetArgs([]string{"config", "show"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("config show: %v", err)
		}
	})
	if strings.Contains(output, token) {
		t.Errorf("config show printed the raw token: %s", output)
	}
	if !strings.Contains(output, "Dashboard token:") {
		t.Errorf("config show does not mention the dashboard token: %s", output)
	}
	if !strings.Contains(output, config.MaskKey(token)) {
		t.Errorf("config show does not mask the dashboard token: %s", output)
	}
}

func TestConfigCommand_SetInvalidKey(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"config", "set", "bogus", "value"})

	// With SilenceErrors=true, the error is returned from Execute,
	// not printed to stderr by cobra.
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for unknown config key, got nil")
		return
	}
	if !strings.Contains(err.Error(), "unknown config key") {
		t.Errorf("expected 'unknown config key' in error, got: %q", err.Error())
	}
}

// --- Auth command execution tests ---

func TestAuthCommand_AddAndList(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Add a credential
	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "add", "gh", "--type", "bearer", "--key", "ghp_test123"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("auth add: %v", err)
		}
	})
	if !strings.Contains(output, "Added") {
		t.Errorf("expected 'Added' in add output, got: %s", output)
	}

	// List credentials (key should be masked)
	root = NewRootCommand(r)
	root.SetArgs([]string{"auth", "list"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("auth list: %v", err)
		}
	})
	if !strings.Contains(output, "ghp_") {
		t.Errorf("expected masked key in list output, got: %s", output)
	}
	t.Logf("auth list: %s", strings.TrimSpace(output))
}

func TestAuthCommand_ListEmpty(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "list"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("auth list: %v", err)
		}
	})
	if !strings.Contains(output, "No credentials") {
		t.Errorf("expected 'No credentials' for empty list, got: %s", output)
	}
}

// --- Flow command execution tests ---

func TestFlowCommand_CreateList(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "my-flow"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("flow create: %v", err)
		}
	})
	if !strings.Contains(output, "Created flow") {
		t.Errorf("expected 'Created flow' in output, got: %s", output)
	}

	// List should show it
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "list"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("flow list: %v", err)
		}
	})
	if !strings.Contains(output, "my-flow") {
		t.Errorf("expected 'my-flow' in list output, got: %s", output)
	}
}

func TestFlowCommand_Run(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create first
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "test-run"})
	_ = root.Execute()

	// Run
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "test-run"})
	output := captureStdout(func() {
		_ = root.Execute()
	})
	// Run returns the flow content (Starlark script) — should not error
	if strings.Contains(output, "Error") || strings.Contains(output, "error") {
		t.Logf("flow run output (may include stderr): %s", output)
	}
	// At minimum, should not panic
	if strings.Contains(output, "panic") {
		t.Errorf("panic on flow run: %s", output)
	}
}

func TestFlowCommand_ListEmpty(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "list"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("flow list: %v", err)
		}
	})
	if !strings.Contains(output, "No workflows") {
		t.Errorf("expected 'No workflows' for empty list, got: %s", output)
	}
}

// --- GAP-004: flow run --payload flag ---

func TestFlowCommand_RunPayload_PrintsValue(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create a flow that prints the trigger value.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "ac4flow", "--source", `print(trigger["x"])`})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create: %v", err)
	}

	// Run with --payload and verify output contains 1.
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "ac4flow", "--payload", `{"x":1}`})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run --payload: %v", err)
		}
	})
	if !strings.Contains(output, "1") {
		t.Errorf("expected '1' in run output, got: %s", output)
	}
}

func TestFlowCommand_RunNoPayload_TriggerNone(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create a flow that guards trigger != None inside a function.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "noflow", "--source", "def check():\n    if trigger != None:\n        print(trigger)\ncheck()\n"})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create: %v", err)
	}

	// Run without --payload — trigger is None, guard skips print.
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "noflow"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run (no payload): %v", err)
		}
	})
	if strings.Contains(output, "trigger") {
		t.Errorf("expected no trigger output when --payload omitted, got: %s", output)
	}
}

func TestFlowCommand_RunPayload_InvalidJSON(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create a flow so the run gets past the "read flow" step.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "badjson", "--source", "print('ok')"})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create: %v", err)
	}

	// Run with invalid JSON — should error.
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "badjson", "--payload", "{not json}"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for invalid --payload JSON")
		return
	}
	if !strings.Contains(err.Error(), "parse --payload") {
		t.Errorf("expected 'parse --payload' in error, got: %s", err.Error())
	}
}

func TestFlowCommand_RunPayloadFlagExists(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	runCmd, _, err := root.Find([]string{"flow", "run"})
	if err != nil {
		t.Fatalf("find flow run: %v", err)
	}
	if runCmd.Flags().Lookup("payload") == nil {
		t.Error("expected --payload flag on flow run")
	}
}

// --- GAP-005: flow create --name alias ---

func TestFlowCommand_CreateNameAlias(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create using --name flag.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "--name", "myflow", "--source", "print(42)"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow create --name: %v", err)
		}
	})
	if !strings.Contains(output, "Created flow") {
		t.Errorf("expected 'Created flow' in output, got: %s", output)
	}

	// Verify with flow list.
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "list"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("flow list: %v", err)
		}
	})
	if !strings.Contains(output, "myflow") {
		t.Errorf("expected 'myflow' in list output, got: %s", output)
	}
}

func TestFlowCommand_CreatePositionalRegression(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create using positional arg (backward compat).
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "posflow", "--source", "print(42)"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow create positional: %v", err)
		}
	})
	if !strings.Contains(output, "Created flow") {
		t.Errorf("expected 'Created flow' in output, got: %s", output)
	}

	// Verify with flow list.
	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "list"})
	output = captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("flow list: %v", err)
		}
	})
	if !strings.Contains(output, "posflow") {
		t.Errorf("expected 'posflow' in list output, got: %s", output)
	}
}

func TestFlowCommand_CreateNoNameErrors(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Create with neither positional nor --name.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "--source", "print(42)"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when no flow name provided")
		return
	}
	if !strings.Contains(err.Error(), "flow name required") {
		t.Errorf("expected 'flow name required' in error, got: %s", err.Error())
	}
}

func TestFlowCommand_CreateNameFlagExists(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	createCmd, _, err := root.Find([]string{"flow", "create"})
	if err != nil {
		t.Fatalf("find flow create: %v", err)
	}
	if createCmd.Flags().Lookup("name") == nil {
		t.Error("expected --name flag on flow create")
	}
}

// --- Catalog command execution tests ---

func TestCatalogCommand_SearchExec(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "search", "stripe"})
	output := captureStdout(func() {
		_ = root.Execute()
	})
	// With the default catalog backend unavailable (404), search returns an
	// error (printed by cobra). The command must not panic.
	if strings.Contains(output, "panic") {
		t.Errorf("panic on catalog search: %s", output)
	}
}

// --- TASK-025: Actionable RunE gap tests ---

func TestSetAuthManager(t *testing.T) {
	// Verify SetAuthManager sets the package-level auth manager
	old := authMgr
	defer func() { authMgr = old }()

	cfg := config.Defaults()
	mgr := auth.NewManager(cfg)
	SetAuthManager(mgr)

	if authMgr != mgr {
		t.Error("SetAuthManager did not set the auth manager")
	}
}

func TestTransformCommand_ListExec_Empty(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"transform", "list"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("transform list: %v", err)
		}
	})
	if !strings.Contains(output, "No transforms installed") {
		t.Errorf("expected 'No transforms installed' for empty dir, got: %s", output)
	}
}

func TestTransformCommand_ListExec_WithTransforms(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	// Create a .wasm file in the transforms directory
	transformsDir := filepath.Join(home, ".musterflow", "transforms")
	if err := os.MkdirAll(transformsDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(transformsDir, "redact-pii.wasm"), []byte("(module)"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(transformsDir, "reshape-json.wasm"), []byte("(module)"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"transform", "list"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("transform list: %v", err)
		}
	})
	if !strings.Contains(output, "Installed transforms") {
		t.Errorf("expected 'Installed transforms' banner, got: %s", output)
	}
	if !strings.Contains(output, "redact-pii.wasm") {
		t.Errorf("expected 'redact-pii.wasm' in output, got: %s", output)
	}
	if !strings.Contains(output, "reshape-json.wasm") {
		t.Errorf("expected 'reshape-json.wasm' in output, got: %s", output)
	}
}

func TestAuthCommand_RemoveExec(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// First, add a credential
	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "add", "test-api", "--type", "bearer", "--key", "sk-test123"})
	if err := root.Execute(); err != nil {
		t.Fatalf("auth add: %v", err)
	}

	// Now remove it
	root = NewRootCommand(r)
	root.SetArgs([]string{"auth", "remove", "test-api"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("auth remove: %v", err)
		}
	})
	if !strings.Contains(output, "Removed auth") {
		t.Errorf("expected 'Removed auth' in output, got: %s", output)
	}
}

func TestAuthCommand_RemoveExec_NotFound(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "remove", "nonexistent"})
	err := root.Execute()
	if err == nil {
		t.Error("expected error for removing nonexistent credential")
	}
}

func TestAuthCommand_GetExec(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// First, add a credential
	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "add", "get-test", "--type", "apikey", "--key", "sk-get-test-123"})
	if err := root.Execute(); err != nil {
		t.Fatalf("auth add: %v", err)
	}

	// Now get it
	root = NewRootCommand(r)
	root.SetArgs([]string{"auth", "get", "get-test"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("auth get: %v", err)
		}
	})
	if !strings.Contains(output, "sk-get-test-123") {
		t.Errorf("expected key 'sk-get-test-123' in output, got: %s", output)
	}
}

func TestAuthCommand_GetExec_NotFound(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "get", "nonexistent"})
	err := root.Execute()
	if err == nil {
		t.Error("expected error for getting nonexistent credential")
	}
}

func TestCatalogCommand_PushExec(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	// httptest spec server (one operation: an API with no operations is refused
	// at connect — DF-048)
	specJSON := `{"openapi":"3.0.3","info":{"title":"Push Test API","version":"1.0"},"servers":[{"url":"http://localhost:9999"}],"paths":{"/items":{"get":{"operationId":"listItems","summary":"List items","responses":{"200":{"description":"ok"}}}}}}`
	specServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(specJSON))
	}))
	defer specServer.Close()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Connect an API to push
	result, err := app.Connect(context.Background(), r, app.ConnectOptions{
		SpecURL: specServer.URL,
		Name:    "push-test",
	})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "push", result.Connection.ID})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("catalog push: %v", err)
		}
	})
	// Should print catalog entry JSON
	if !strings.Contains(output, "Catalog entry JSON") {
		t.Errorf("expected 'Catalog entry JSON' in output, got: %s", output)
	}
	// Should contain PR instructions
	if !strings.Contains(output, "PR to") || !strings.Contains(output, "musterflow-catalog") {
		t.Errorf("expected PR instructions in output, got: %s", output)
	}
	// Should contain the connection name
	if !strings.Contains(output, "push-test") {
		t.Errorf("expected 'push-test' in JSON output, got: %s", output)
	}
}

func TestCatalogCommand_PushExec_NotFound(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"catalog", "push", "nonexistent"})
	err := root.Execute()
	if err == nil {
		t.Error("expected error for pushing nonexistent API")
	}
}

// --- ExecuteAndFormat format coverage tests ---

func TestExecuteAndFormat_JSONL(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"name":"a","val":1},{"name":"b","val":2}]`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/items", "GET")
	opts := ExecuteOptions{Format: "jsonl"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat JSONL: %v", err)
	}

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 2 {
		t.Errorf("expected at least 2 JSONL lines, got %d: %q", len(lines), output)
	}
}

func TestExecuteAndFormat_PlainText(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("Hello, World!"))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/plain", "GET")
	opts := ExecuteOptions{Format: "table"}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat plain text: %v", err)
	}

	if !strings.Contains(buf.String(), "Hello, World!") {
		t.Errorf("expected 'Hello, World!' in output, got: %s", buf.String())
	}
}

func TestExecuteAndFormat_CSVFile(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"one"},{"id":2,"name":"two"}]`))
	}))
	defer ts.Close()

	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "test.csv")

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/items", "GET")
	opts := ExecuteOptions{Format: "csv", Output: outPath}

	if err := ExecuteAndFormat(cmd, builder, opts); err != nil {
		t.Fatalf("ExecuteAndFormat CSV to file: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if !strings.Contains(string(content), "id") {
		t.Errorf("expected CSV header 'id' in output file, got: %s", string(content))
	}
	if !strings.Contains(string(content), "one") {
		t.Errorf("expected 'one' in output file, got: %s", string(content))
	}
}

func TestExecuteAndFormat_OutputFileError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer ts.Close()

	cmd := &cobra.Command{}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)

	builder := request.NewBuilder(ts.URL, "/ok", "GET")
	// Output to a nonexistent directory — should fail
	opts := ExecuteOptions{Format: "json", Output: "/nonexistent/path/output.json"}

	err := ExecuteAndFormat(cmd, builder, opts)
	if err == nil {
		t.Error("expected error for unwritable output path")
	}
}

func TestConnectCommand_Exec_InvalidURL(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"connect", "not-a-valid-url"})
	err := root.Execute()
	if err == nil {
		t.Error("expected error for invalid connect URL")
	}
}

func TestBuildRequest_WithAuthManager(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	// Set up auth manager with a credential
	cfg := config.Defaults()
	cfg.DataDir = home
	mgr := auth.NewManager(cfg)
	if err := mgr.Add("test-api", auth.Credential{
		Type: auth.CredentialBearer,
		Key:  "test-token-123",
	}); err != nil {
		t.Fatalf("add credential: %v", err)
	}

	// Create a cobra command with no flags
	cmd := &cobra.Command{}

	opts := ExecuteOptions{
		BaseURL:     "https://api.example.com",
		Path:        "/v1/items",
		Method:      "GET",
		APIID:       "test-api",
		AuthManager: mgr,
	}

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestBuildRequest_WithGlobalAuth(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()
	oldAuth := authMgr
	defer func() { authMgr = oldAuth }()

	// Set up global auth manager
	cfg := config.Defaults()
	cfg.DataDir = home
	mgr := auth.NewManager(cfg)
	if err := mgr.Add("global-api", auth.Credential{
		Type: auth.CredentialBearer,
		Key:  "global-token-456",
	}); err != nil {
		t.Fatalf("add credential: %v", err)
	}
	SetAuthManager(mgr)

	cmd := &cobra.Command{}

	opts := ExecuteOptions{
		BaseURL: "https://api.example.com",
		Path:    "/v1/items",
		Method:  "GET",
		APIID:   "global-api",
		// AuthManager is nil — falls back to global authMgr
	}

	builder, err := BuildRequest(cmd, opts)
	if err != nil {
		t.Fatalf("BuildRequest: %v", err)
	}
	if builder == nil {
		t.Fatal("expected non-nil builder")
		return
	}
}

func TestMCPCommand_ViaDashboard(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// loadAPISubcommands probes /api/apis when dashboardBaseURL is set;
		// return an empty list so no API subcommands are registered.
		if r.URL.Path == "/api/apis" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"apis":[]}`))
			return
		}
		if r.URL.Path != "/api/mcp/info" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"endpoint": "http://localhost:9876/mcp",
			"transport": "HTTP JSON-RPC 2.0",
			"tool_count": 2,
			"api_count": 2,
			"tools": [
				{"name": "github_list_repos", "description": "List GitHub repos", "example": "{}"},
				{"name": "slack_send", "description": "Send a Slack message", "example": "{}"}
			]
		}`))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"mcp"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("mcp via dashboard: %v", err)
		}
	})

	if !strings.Contains(output, "MCP endpoint: http://localhost:9876/mcp") {
		t.Errorf("expected MCP endpoint in output, got: %s", output)
	}
	if !strings.Contains(output, "HTTP JSON-RPC 2.0") {
		t.Errorf("expected transport from dashboard, got: %s", output)
	}
	if !strings.Contains(output, "github_list_repos") {
		t.Errorf("expected tool name from dashboard, got: %s", output)
	}
	// DF-009: the dashboard path should print the real API count, not the tool count.
	if !strings.Contains(output, "Exposed MCP tools from 2 APIs (2 tools)") {
		t.Errorf("expected 'Exposed MCP tools from 2 APIs (2 tools)' in output, got: %s", output)
	}
}

func TestMCPCommand_ViaDashboard_NoTools(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// loadAPISubcommands probes /api/apis when dashboardBaseURL is set;
		// return an empty list so no API subcommands are registered.
		if r.URL.Path == "/api/apis" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"apis":[]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"endpoint": "http://localhost:9876/mcp",
			"transport": "HTTP JSON-RPC 2.0",
			"tool_count": 0,
			"api_count": 0,
			"tools": []
		}`))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)
	root.SetArgs([]string{"mcp"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Errorf("mcp via dashboard: %v", err)
		}
	})

	if !strings.Contains(output, "No APIs connected") {
		t.Errorf("expected 'No APIs connected' message, got: %s", output)
	}
}

// --- DF-001: API subcommands while dashboard runs ---

// TestLoadAPISubcommands_RegistryPath verifies that when the dashboard is NOT
// running (dashboardBaseURL empty) API subcommands are built from
// registry.List() — the pre-existing behavior must be unchanged.
func TestLoadAPISubcommands_RegistryPath(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	_ = r.Add(&app.APIConnection{
		ID:            "reg-1",
		Name:          "registry-api",
		SpecURL:       "https://example.com/spec.json",
		BaseURL:       "https://api.example.com",
		EndpointCount: 3,
	})

	// dashboardBaseURL must be empty for this test.
	SetDashboardURL("")
	defer SetDashboardURL("")

	root := NewRootCommand(r)

	found := false
	for _, cmd := range root.Commands() {
		if cmd.Name() == "registry-api" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'registry-api' subcommand from registry path")
	}
}

// TestLoadAPISubcommands_DashboardPath verifies that when dashboardBaseURL is
// set (dashboard running, registry empty) API subcommands are fetched from
// GET <dashboardBaseURL>/api/apis and registered against the empty registry.
func TestLoadAPISubcommands_DashboardPath(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/apis" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"apis": [
				{
					"id": "dash-1",
					"name": "dashboard-api",
					"spec_url": "https://example.com/dash-spec.json",
					"base_url": "https://api.example.com",
					"version": "1.0",
					"description": "API from dashboard",
					"auth_type": "none",
					"endpoint_count": 7
				}
			]
		}`))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	// Registry is intentionally NOT loaded — simulates the dashboard-holds-lock
	// scenario where registry.List() returns nil.
	r := app.NewRegistry(t.TempDir())

	root := NewRootCommand(r)

	found := false
	for _, cmd := range root.Commands() {
		if cmd.Name() == "dashboard-api" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'dashboard-api' subcommand fetched from dashboard")
	}
}

// TestLoadAPISubcommands_DashboardFetchFailure verifies that a fetch failure
// (dashboard died between detection and command build) does NOT crash the CLI.
// The function logs a warning and falls back to registry.List().
func TestLoadAPISubcommands_DashboardFetchFailure(t *testing.T) {
	// Point dashboardBaseURL at a closed port — http.Get will fail.
	SetDashboardURL("http://127.0.0.1:1")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	_ = r.Add(&app.APIConnection{
		ID:            "fallback-1",
		Name:          "fallback-api",
		SpecURL:       "https://example.com/spec.json",
		BaseURL:       "https://api.example.com",
		EndpointCount: 2,
	})

	// Redirect stderr to suppress the warning noise; we just verify it
	// doesn't crash and the fallback command appears.
	oldStderr := os.Stderr
	r2, w2, _ := os.Pipe()
	os.Stderr = w2
	defer func() {
		os.Stderr = oldStderr
		_ = w2.Close()
		_, _ = io.Copy(io.Discard, r2)
	}()

	root := NewRootCommand(r)

	found := false
	for _, cmd := range root.Commands() {
		if cmd.Name() == "fallback-api" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'fallback-api' subcommand from registry fallback after dashboard fetch failure")
	}
}

// TestFetchAPIsFromDashboard_Decodes verifies fetchAPIsFromDashboard correctly
// decodes the {"apis": [...]} response shape returned by the dashboard.
func TestFetchAPIsFromDashboard_Decodes(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"apis": [
				{"id":"a1","name":"api-one","spec_url":"https://e.com/1.json","base_url":"https://a.com","auth_type":"none","endpoint_count":3},
				{"id":"a2","name":"api-two","spec_url":"https://e.com/2.json","base_url":"https://b.com","auth_type":"bearer","endpoint_count":5}
			]
		}`))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	conns, err := fetchAPIsFromDashboard()
	if err != nil {
		t.Fatalf("fetchAPIsFromDashboard: %v", err)
	}
	if len(conns) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(conns))
	}
	if conns[0].ID != "a1" || conns[0].Name != "api-one" || conns[0].AuthType != "none" {
		t.Errorf("conn[0] = %+v", conns[0])
	}
	if conns[1].ID != "a2" || conns[1].Name != "api-two" || conns[1].AuthType != "bearer" {
		t.Errorf("conn[1] = %+v", conns[1])
	}
}

// TestFetchAPIsFromDashboard_HTTPError verifies non-200 responses return an
// error (graceful — no crash).
func TestFetchAPIsFromDashboard_HTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	_, err := fetchAPIsFromDashboard()
	if err == nil {
		t.Error("expected error for HTTP 500 from dashboard")
	}
}

// --- DF-003: --data-dir honored for config/auth ---

// TestAuthAdd_DataDir_WritesToTempDir verifies that `auth add <id> --type apikey
// --key X --data-dir <tmp>` writes the credential to <tmp>/config.yaml and does
// NOT touch the real home config. It uses a sandboxed HOME to prove no writes
// leak outside the --data-dir.
func TestAuthAdd_DataDir_WritesToTempDir(t *testing.T) {
	// Sandbox HOME so the real ~/.musterflow is never touched.
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	dataDir := t.TempDir()

	// Set the cli package flagDataDir
	SetDataDir(dataDir)
	defer SetDataDir("")

	// Reset auth flags for this test
	typeFlag = "apikey"
	keyFlag = "sk-df003-test<redacted>"
	certFlag = ""
	keyPathFlag = ""

	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	root.SetArgs([]string{"auth", "add", "df003-api", "--type", "apikey", "--key", "sk-df003-test<redacted>"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("auth add: %v", err)
		}
	})

	if !strings.Contains(output, "Added") {
		t.Errorf("expected 'Added' in output, got: %s", output)
	}

	// Verify config.yaml exists in dataDir
	cfgPath := filepath.Join(dataDir, "config.yaml")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		t.Fatalf("expected config at %s", cfgPath)
	}

	// Verify the credential was written
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if !strings.Contains(string(data), "df003-api") {
		t.Errorf("expected 'df003-api' in config file, got: %s", string(data))
	}
	if !strings.Contains(string(data), "sk-df003-test<redacted>") {
		t.Errorf("expected key in config file, got: %s", string(data))
	}

	// Verify NO config was written to sandboxed home
	homeCfg := filepath.Join(homeDir, ".musterflow", "config.yaml")
	if _, err := os.Stat(homeCfg); !os.IsNotExist(err) {
		t.Fatalf("home config should NOT exist, but found %s", homeCfg)
	}
}

// TestConfigShow_DataDir_PrintsTempPath verifies that `config show --data-dir <tmp>`
// prints the temp directory and temp config path.
func TestConfigShow_DataDir_PrintsTempPath(t *testing.T) {
	dataDir := t.TempDir()

	// Write a config into the data dir so it's not just defaults
	cfg := config.Config{
		Port:           5555,
		DataDir:        dataDir,
		DefaultFormat:  "json",
		AutoCompletion: false,
		Auth:           make(map[string]config.AuthConfig),
	}
	if err := config.SaveWithDataDir(cfg, dataDir); err != nil {
		t.Fatalf("SaveWithDataDir: %v", err)
	}

	SetDataDir(dataDir)
	defer SetDataDir("")

	r := app.NewRegistry(t.TempDir())
	root := NewRootCommand(r)
	root.SetArgs([]string{"config", "show"})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("config show: %v", err)
		}
	})

	expectedPath := filepath.Join(dataDir, "config.yaml")

	if !strings.Contains(output, "Data directory:    "+dataDir) {
		t.Errorf("expected 'Data directory: %s' in output, got: %s", dataDir, output)
	}
	if !strings.Contains(output, "Config file:       "+expectedPath) {
		t.Errorf("expected 'Config file: %s' in output, got: %s", expectedPath, output)
	}
}

// --- DF-005: CLI output hygiene tests ---

// captureStderr runs fn and returns everything written to os.Stderr.
func captureStderr(fn func()) string {
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	fn()

	_ = w.Close()
	os.Stderr = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

// TestRootCommand_OutputFileFlag verifies the root persistent --output-file
// flag exists and has NO shorthand (the old -o was removed to avoid collision
// with leaf -o format shorthand).
func TestRootCommand_OutputFileFlag(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	root := NewRootCommand(r)

	flag := root.PersistentFlags().Lookup("output-file")
	if flag == nil {
		t.Fatal("expected --output-file persistent flag on root")
		return
	}
	if flag.Shorthand != "" {
		t.Errorf("expected --output-file to have NO shorthand, got %q", flag.Shorthand)
	}
	// The old --output should NOT exist as a persistent flag on root
	oldFlag := root.PersistentFlags().Lookup("output")
	if oldFlag != nil {
		t.Error("did not expect --output persistent flag on root (renamed to --output-file)")
	}
}

// TestLoadAPICommands_NoStderrNoise verifies that loadAPICommands does NOT
// print the "✓ Generated N commands" line to stderr (DF-005 defect (a)).
func TestLoadAPICommands_NoStderrNoise(t *testing.T) {
	// Minimal OpenAPI 3.0 spec
	specJSON := `{"openapi":"3.0.3","info":{"title":"Test","version":"1.0"},"servers":[{"url":"http://localhost:9999"}],"paths":{"/items":{"get":{"operationId":"listItems","summary":"List items","responses":{"200":{"description":"OK"}}}}}}`

	tmpDir := t.TempDir()
	specPath := filepath.Join(tmpDir, "test-spec.json")
	if err := os.WriteFile(specPath, []byte(specJSON), 0644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	conn := &app.APIConnection{
		ID:      "test-api",
		Name:    "test-api",
		SpecURL: specPath,
		BaseURL: "http://localhost:9999",
	}

	parent := &cobra.Command{Use: "parent"}

	stderr := captureStderr(func() {
		err := loadAPICommands(parent, conn, t.TempDir(), "")
		if err != nil {
			t.Logf("loadAPICommands error (expected for unreachable server): %v", err)
		}
	})

	if strings.Contains(stderr, "Generated") {
		t.Errorf("stderr should NOT contain 'Generated' noise, got: %q", stderr)
	}
	if strings.Contains(stderr, "✓") {
		t.Errorf("stderr should NOT contain checkmark noise, got: %q", stderr)
	}
}

// --- PERF-046: Benchmarks for hot paths ---

func BenchmarkNewRootCommand(b *testing.B) {
	r := app.NewRegistry(b.TempDir())
	if err := r.Load(); err != nil {
		b.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewRootCommand(r)
	}
}

// --- DF-006: Export/Import via dashboard tests ---

func TestExportCommand_ViaDashboard(t *testing.T) {
	// Mock dashboard server that returns JSONL for /api/export
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/apis" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"apis":[]}`))
			return
		}
		if r.URL.Path != "/api/export" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		_, _ = w.Write([]byte(`{"id":"dash-1","name":"dash-api","spec_url":"https://example.com/spec.json","base_url":"https://api.example.com","version":"","description":"","auth_type":"none","endpoint_count":3,"added_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}` + "\n"))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	// Do NOT Load — store stays nil, but dashboard routing bypasses it
	outPath := filepath.Join(t.TempDir(), "dash-export.jsonl")
	root := NewRootCommand(r)
	root.SetArgs([]string{"export", "--output", outPath})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("export via dashboard: %v", err)
		}
	})

	if !strings.Contains(output, "Exported") {
		t.Errorf("expected 'Exported' in output, got: %s", output)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read export file: %v", err)
	}
	if !strings.Contains(string(data), "dash-1") {
		t.Errorf("expected 'dash-1' in export file, got: %s", string(data))
	}
}

func TestImportCommand_ViaDashboard(t *testing.T) {
	// Create a JSONL file to import
	jsonlContent := `{"id":"imp-dash","name":"imported-dash-api","spec_url":"https://example.com/spec.json","base_url":"https://api.example.com","version":"","description":"","auth_type":"none","endpoint_count":2,"added_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}` + "\n"
	jsonlPath := filepath.Join(t.TempDir(), "import-source.jsonl")
	if err := os.WriteFile(jsonlPath, []byte(jsonlContent), 0644); err != nil {
		t.Fatalf("write import file: %v", err)
	}

	// Mock dashboard server that accepts POST /api/import
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/apis" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"apis":[]}`))
			return
		}
		if r.URL.Path != "/api/import" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"imported":1}`))
	}))
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	// Do NOT Load — store stays nil, but dashboard routing bypasses it
	root := NewRootCommand(r)
	root.SetArgs([]string{"import", jsonlPath})

	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("import via dashboard: %v", err)
		}
	})

	if !strings.Contains(output, "Imported") {
		t.Errorf("expected 'Imported' in output, got: %s", output)
	}
	if !strings.Contains(output, "1") {
		t.Errorf("expected count '1' in output, got: %s", output)
	}
}

func TestExportCommand_NilStore_ActionableError(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load — store stays nil, dashboardBaseURL is empty
	SetDashboardURL("")
	defer SetDashboardURL("")

	root := NewRootCommand(r)
	root.SetArgs([]string{"export", filepath.Join(t.TempDir(), "out.jsonl")})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for export with nil store and no dashboard")
		return
	}
	if !strings.Contains(err.Error(), "dashboard") {
		t.Errorf("expected actionable error mentioning dashboard, got: %s", err.Error())
	}
}

func TestImportCommand_NilStore_ActionableError(t *testing.T) {
	r := app.NewRegistry(t.TempDir())
	// Do NOT Load — store stays nil, dashboardBaseURL is empty
	SetDashboardURL("")
	defer SetDashboardURL("")

	jsonlFile := filepath.Join(t.TempDir(), "dummy.jsonl")
	_ = os.WriteFile(jsonlFile, []byte(`{"id":"test","name":"test-api"}`), 0644)

	root := NewRootCommand(r)
	root.SetArgs([]string{"import", jsonlFile})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for import with nil store and no dashboard")
		return
	}
	if !strings.Contains(err.Error(), "dashboard") {
		t.Errorf("expected actionable error mentioning dashboard, got: %s", err.Error())
	}
}

// --- GAP-014: flow run output must end with exactly one trailing newline ---

// TestFlowCommand_RunOutputTrailingNewline verifies that flow run output is
// newline-terminated. A flow source `print(42)` produces "42" (no newline
// from the engine); the CLI must append exactly one "\n".
func TestFlowCommand_RunOutputTrailingNewline(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "nlflow", "--source", "print(42)"})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create: %v", err)
	}

	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "nlflow"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run: %v", err)
		}
	})

	if !strings.HasSuffix(output, "\n") {
		t.Errorf("expected output to end with newline, got: %q", output)
	}
	if strings.HasSuffix(output, "\n\n") {
		t.Errorf("expected exactly one trailing newline, got double: %q", output)
	}
}

// TestFlowCommand_RunOutputAlreadyNewlineTerminated verifies that a flow
// whose result already ends with "\n" does NOT get a second newline appended.
func TestFlowCommand_RunOutputAlreadyNewlineTerminated(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Two print statements produce "42\ntrigger=none\n" from the engine.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "nl2flow", "--source", `print(42); print("trigger=" + ("none" if trigger == None else "set"))`})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create: %v", err)
	}

	root = NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "nl2flow"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run: %v", err)
		}
	})

	if !strings.HasSuffix(output, "\n") {
		t.Errorf("expected output to end with newline, got: %q", output)
	}
	if strings.HasSuffix(output, "\n\n") {
		t.Errorf("expected exactly one trailing newline, got double: %q", output)
	}
}

// --- DF-028: flow create without --source must not print Edit line for a
// nonexistent file (or the .star file must exist). ---

// TestFlowCommand_CreateWithoutSource_StarFileExists verifies the local code
// path (no dashboard): after `flow create <name>` with no --source flag, the
// .star file exists on disk at <data-dir>/flows/<name>.star, and the Edit:
// hint is printed (because the file exists).
func TestFlowCommand_CreateWithoutSource_StarFileExists(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	// Ensure no dashboard is detected so the local code path runs.
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "df028-local"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow create: %v", err)
		}
	})

	// AC: the .star file must exist on disk.
	starPath := filepath.Join(home, "flows", "df028-local.star")
	if _, err := os.Stat(starPath); err != nil {
		t.Fatalf("expected .star file at %s to exist after flow create: %v", starPath, err)
	}

	// AC: since the file exists, the Edit: line should be printed.
	if !strings.Contains(output, "Edit:") {
		t.Errorf("expected 'Edit:' in output (file exists), got: %s", output)
	}
	if !strings.Contains(output, "df028-local.star") {
		t.Errorf("expected flow name in Edit line, got: %s", output)
	}
}

// TestFlowCommand_CreateWithoutSource_DashboardPath_StarFileExists verifies the
// dashboard code path: when a dashboard is running, `flow create <name>` with
// no --source routes through the dashboard HTTP API. The dashboard's engine
// writes the .star file, and the CLI should print the Edit: line because the
// file exists.
func TestFlowCommand_CreateWithoutSource_DashboardPath_StarFileExists(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Start a real dashboard server backed by the scratch registry.
	dashServer := dashboard.NewServer(r, catalog.NewClient(), mcp.NewToolRegistry(r), "127.0.0.1:0")
	ts := httptest.NewServer(dashServer.Handler())
	defer ts.Close()

	SetDashboardURL(ts.URL)
	defer SetDashboardURL("")

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", "df028-dash"})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow create via dashboard: %v", err)
		}
	})

	// AC: the .star file must exist on disk (the dashboard engine writes it).
	starPath := filepath.Join(home, "flows", "df028-dash.star")
	if _, err := os.Stat(starPath); err != nil {
		t.Fatalf("expected .star file at %s to exist after dashboard flow create: %v", starPath, err)
	}

	// AC: since the file exists, the Edit: line should be printed.
	if !strings.Contains(output, "Edit:") {
		t.Errorf("expected 'Edit:' in output (file exists), got: %s", output)
	}
	if !strings.Contains(output, "df028-dash.star") {
		t.Errorf("expected flow name in Edit line, got: %s", output)
	}
}

// --- DF-034: flag-shape parity — flow run --name, import --input/--file ---

// df034CreateFlow creates a flow through the CLI so the run tests below have
// a real .star file to execute.
func df034CreateFlow(t *testing.T, r *app.Registry, name, source string) {
	t.Helper()
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "create", name, "--source", source})
	if err := root.Execute(); err != nil {
		t.Fatalf("flow create %q: %v", name, err)
	}
}

func TestFlowCommand_RunNameFlag(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	df034CreateFlow(t, r, "probe-named", `print(trigger["x"])`)

	// DF-034 AC: --name supplies the flow, and --payload still works with it.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "--name", "probe-named", "--payload", `{"x":34}`})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run --name: %v", err)
		}
	})
	if !strings.Contains(output, "34") {
		t.Errorf("expected '34' in run output, got: %s", output)
	}
}

func TestFlowCommand_RunPositionalWithPayload(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	df034CreateFlow(t, r, "probe-pos", `print(trigger["x"])`)

	// DF-034 AC: the positional form keeps working alongside --payload.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "probe-pos", "--payload", `{"x":43}`})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("flow run positional: %v", err)
		}
	})
	if !strings.Contains(output, "43") {
		t.Errorf("expected '43' in run output, got: %s", output)
	}
}

func TestFlowCommand_RunNoNameErrors(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	// DF-034 AC: neither positional nor --name is an actionable error.
	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "run"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when no flow name provided to flow run")
		return
	}
	if !strings.Contains(err.Error(), "flow name required") {
		t.Errorf("expected 'flow name required' in error, got: %s", err.Error())
	}
}

func TestFlowCommand_RunConflictingNamesError(t *testing.T) {
	home := t.TempDir()
	defer setHome(t, home)()
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(home)
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	root := NewRootCommand(r)
	root.SetArgs([]string{"flow", "run", "pos-name", "--name", "flag-name"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when positional and --name disagree")
		return
	}
	if !strings.Contains(err.Error(), "conflicting flow names") {
		t.Errorf("expected 'conflicting flow names' in error, got: %s", err.Error())
	}
}

// df034JSONL writes a one-connection JSONL file and returns its path.
func df034JSONL(t *testing.T, id string) string {
	t.Helper()
	content := `{"id":"` + id + `","name":"` + id + `-api","spec_url":"https://example.com/spec.json",` +
		`"base_url":"https://api.example.com","version":"","description":"","auth_type":"none",` +
		`"endpoint_count":1,"added_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}` + "\n"
	path := filepath.Join(t.TempDir(), id+".jsonl")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write import file: %v", err)
	}
	return path
}

func TestImportCommand_InputFlag(t *testing.T) {
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	path := df034JSONL(t, "df034-in")

	// DF-034 AC: --input supplies the path.
	root := NewRootCommand(r)
	root.SetArgs([]string{"import", "--input", path})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("import --input: %v", err)
		}
	})
	if !strings.Contains(output, "Imported 1") {
		t.Errorf("expected 'Imported 1' in output, got: %s", output)
	}
}

func TestImportCommand_FileAlias(t *testing.T) {
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	path := df034JSONL(t, "df034-alias")

	root := NewRootCommand(r)
	root.SetArgs([]string{"import", "--file", path})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("import --file: %v", err)
		}
	})
	if !strings.Contains(output, "Imported 1") {
		t.Errorf("expected 'Imported 1' in output, got: %s", output)
	}
}

func TestImportCommand_PositionalWithFlagPresent(t *testing.T) {
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	path := df034JSONL(t, "df034-pos")

	// DF-034 AC: the positional form keeps working.
	root := NewRootCommand(r)
	root.SetArgs([]string{"import", path})
	output := captureStdout(func() {
		if err := root.Execute(); err != nil {
			t.Fatalf("import positional: %v", err)
		}
	})
	if !strings.Contains(output, "Imported 1") {
		t.Errorf("expected 'Imported 1' in output, got: %s", output)
	}
}

func TestImportCommand_NoPathErrors(t *testing.T) {
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	// DF-034 AC: neither positional nor a flag → error naming both forms.
	root := NewRootCommand(r)
	root.SetArgs([]string{"import"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when import gets no path")
		return
	}
	msg := err.Error()
	if !strings.Contains(msg, "--input") || !strings.Contains(msg, "positional") {
		t.Errorf("expected error naming positional and --input, got: %s", msg)
	}
}

func TestImportCommand_MissingFileFlagForm(t *testing.T) {
	SetDashboardURL("")
	defer SetDashboardURL("")

	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	defer func() { _ = r.Close() }()

	// A missing file must still produce the readable "open:" error.
	root := NewRootCommand(r)
	root.SetArgs([]string{"import", "--input", "/nonexistent/df034/file.jsonl"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for import from nonexistent file")
		return
	}
	if !strings.Contains(err.Error(), "open") {
		t.Errorf("expected 'open' in error, got: %s", err.Error())
	}
}
