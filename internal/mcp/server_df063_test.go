package mcp

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/totalwindupflightsystems/musterflow/internal/app"
	"github.com/wojons/muster/pkg/mcp/handlers"
)

// df063Server builds an MCP HTTP server wired exactly like production
// (cmd/musterflow): both the list and call handlers registered and the
// HTTPServer given the ToolRegistry as its tool-list source.
func df063Server(t *testing.T) *HTTPServer {
	t.Helper()
	specPath := writeTempSpec(t)

	reg := app.NewRegistry(t.TempDir())
	if err := reg.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	conn := &app.APIConnection{
		ID:      "test-api",
		Name:    "test-petstore",
		SpecURL: specPath,
		BaseURL: "http://localhost:1", // invalid port → fast failure
	}
	if err := reg.Add(conn); err != nil {
		t.Fatalf("add connection: %v", err)
	}

	tr := NewToolRegistry(reg)
	if err := tr.Refresh(); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	handlerReg := handlers.NewRegistry()
	handlerReg.Register(handlers.NewListToolsHandler(tr))
	handlerReg.Register(handlers.NewCallToolHandler(tr))

	return NewHTTPServer(handlerReg, WithToolLister(tr))
}

// DF-063 (option a): tools/call with a non-existent tool name returns a
// JSON-RPC error object — invalid params (-32602) — echoing the request id
// and naming the unknown tool in the message.
func TestHTTPServer_UnknownToolJSONRPCError(t *testing.T) {
	server := df063Server(t)

	body := `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":{"name":"no-such-tool"}}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp rpcResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v\nbody: %s", err, rr.Body.String())
	}

	if resp.Error == nil {
		t.Fatalf("expected JSON-RPC error object, got body: %s", rr.Body.String())
	}
	if resp.Result != nil {
		t.Errorf("expected no result on error envelope, got: %v", resp.Result)
	}
	if resp.Error.Code != -32602 {
		t.Errorf("expected error code -32602 (invalid params), got %d", resp.Error.Code)
	}
	if !strings.Contains(resp.Error.Message, "no-such-tool") {
		t.Errorf("expected error message to name the unknown tool, got: %q", resp.Error.Message)
	}
	if resp.ID != float64(42) {
		t.Errorf("expected id 42 echoed back, got %v (%T)", resp.ID, resp.ID)
	}
}

// DF-063: a tools/call for a PUBLISHED tool keeps the success shape — the
// CallToolResult envelope (isError=true is acceptable for an in-call network
// failure, since no real API is reachable here).
func TestHTTPServer_KnownToolCallShapeUnchanged(t *testing.T) {
	server := df063Server(t)

	body := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"listPets","arguments":{"limit":3}}}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp rpcResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v\nbody: %s", err, rr.Body.String())
	}

	if resp.Error != nil {
		t.Fatalf("known tool must not be rejected as unknown, got error: %+v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("expected result for known tool call")
	}
	resultBytes, _ := json.Marshal(resp.Result)
	var callResult handlers.CallToolResult
	if err := json.Unmarshal(resultBytes, &callResult); err != nil {
		t.Fatalf("result is not a CallToolResult: %v\nresult: %s", err, string(resultBytes))
	}
	if len(callResult.Content) == 0 {
		t.Error("expected content in CallToolResult")
	}
}

// DF-063: a server built WITHOUT WithToolLister keeps the legacy behavior —
// an unknown tool is dispatched to the handler and wrapped into a
// CallToolResult (isError) rather than rejected with a JSON-RPC error.
func TestHTTPServer_NoToolListerKeepsLegacyBehavior(t *testing.T) {
	specPath := writeTempSpec(t)

	reg := app.NewRegistry(t.TempDir())
	if err := reg.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	conn := &app.APIConnection{
		ID:      "test-api",
		Name:    "test-petstore",
		SpecURL: specPath,
		BaseURL: "http://localhost:1",
	}
	if err := reg.Add(conn); err != nil {
		t.Fatalf("add connection: %v", err)
	}

	tr := NewToolRegistry(reg)
	if err := tr.Refresh(); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	handlerReg := handlers.NewRegistry()
	handlerReg.Register(handlers.NewCallToolHandler(tr))

	server := NewHTTPServer(handlerReg) // no WithToolLister

	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"no-such-tool"}}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	rr := httptest.NewRecorder()
	server.ServeHTTP(rr, req)

	var resp rpcResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v\nbody: %s", err, rr.Body.String())
	}
	if resp.Error != nil {
		t.Fatalf("legacy server must not return a JSON-RPC error, got: %+v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("expected legacy CallToolResult result")
	}
	resultBytes, _ := json.Marshal(resp.Result)
	var callResult handlers.CallToolResult
	if err := json.Unmarshal(resultBytes, &callResult); err != nil {
		t.Fatalf("result is not a CallToolResult: %v\nresult: %s", err, string(resultBytes))
	}
}

// DF-063 live-probe harness: boots the production-wired server in-process
// (httptest) and hits it over real HTTP with an unknown and a known tool
// name, printing both raw response bodies. Run with:
//
//	go test ./internal/mcp/ -run TestDF063LiveProbeUnknownVsKnown -v
func TestDF063LiveProbeUnknownVsKnown(t *testing.T) {
	if testing.Short() {
		t.Skip("live probe; skipped in -short")
	}
	server := df063Server(t)
	ts := httptest.NewServer(server)
	defer ts.Close()

	call := func(id int, name string) string {
		payload, _ := json.Marshal(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  "tools/call",
			"params":  map[string]interface{}{"name": name},
		})
		resp, err := http.Post(ts.URL+"/mcp", "application/json", strings.NewReader(string(payload)))
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		buf := new(strings.Builder)
		if _, err := io.Copy(buf, resp.Body); err != nil {
			t.Fatalf("read body: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
		}
		return buf.String()
	}

	unknown := call(1, "no-such-tool")
	known := call(2, "listPets")
	t.Logf("unknown tool body: %s", unknown)
	t.Logf("known tool body:   %s", known)

	var unknownResp, knownResp rpcResponse
	if err := json.Unmarshal([]byte(unknown), &unknownResp); err != nil {
		t.Fatalf("decode unknown response: %v", err)
	}
	if err := json.Unmarshal([]byte(known), &knownResp); err != nil {
		t.Fatalf("decode known response: %v", err)
	}

	// Distinguishable without parsing content text: the unknown-name call
	// carries a JSON-RPC error object; the known-name call a result.
	if unknownResp.Error == nil || unknownResp.Error.Code != -32602 {
		t.Fatalf("unknown call not a -32602 error envelope: %s", unknown)
	}
	if unknownResp.Error.Message == "" || !strings.Contains(unknownResp.Error.Message, "no-such-tool") {
		t.Fatalf("error message does not name the tool: %s", unknown)
	}
	if knownResp.Error != nil || knownResp.Result == nil {
		t.Fatalf("known call does not carry a result: %s", known)
	}
}
