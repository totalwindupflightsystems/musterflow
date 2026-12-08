// Package mcp provides the HTTP-based MCP (Model Context Protocol) server
// that bridges muster's JSON-RPC handler registry to HTTP transport.
package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/wojons/muster/pkg/mcp/handlers"
)

// rpcRequest is a JSON-RPC 2.0 request (local envelope type for the
// HTTP transport; independent of the engine's handler types).
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// rpcResponse is a JSON-RPC 2.0 response.
type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

// rpcError is a JSON-RPC 2.0 error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// HTTPServer bridges muster's MCP handler registry to HTTP transport.
// It accepts JSON-RPC 2.0 POST requests and dispatches them to the
// registered handlers.
type HTTPServer struct {
	registry *handlers.Registry

	// tools is the optional source of published tool names (DF-063).
	// When set, tools/call requests naming an unpublished tool are
	// answered with a JSON-RPC error before reaching the dispatch
	// handler, which would otherwise wrap the not-found case into a
	// CallToolResult with isError=true — MCP's envelope for errors
	// INSIDE a known tool, not for a tool that does not exist.
	tools toolLister
}

// toolLister is the optional source of published tool names used to
// classify a tools/call for an unpublished tool (DF-063). The internal
// ToolRegistry satisfies it with its existing ListTools method, so no
// registry changes are needed to opt a server in.
type toolLister interface {
	ListTools() []handlers.Tool
}

// Option configures optional HTTPServer behavior.
type Option func(*HTTPServer)

// WithToolLister enables the DF-063 unknown-tool contract: with a tool
// source wired, tools/call for a name the source does not publish gets a
// JSON-RPC invalid-params error (-32602) whose message names the tool.
// Servers built without this option keep the legacy behavior (the call is
// dispatched to the handler, which may wrap the failure in a
// CallToolResult).
func WithToolLister(l toolLister) Option {
	return func(s *HTTPServer) {
		s.tools = l
	}
}

// NewHTTPServer creates a new HTTP MCP server backed by the given handler registry.
func NewHTTPServer(registry *handlers.Registry, opts ...Option) *HTTPServer {
	s := &HTTPServer{registry: registry}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// ServeHTTP implements http.Handler. It accepts only POST requests,
// parses the JSON-RPC 2.0 body, dispatches to the handler registry,
// and returns a JSON-RPC 2.0 response.
func (s *HTTPServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(rpcResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &rpcError{
				Code:    -32000,
				Message: "method not allowed: use POST",
			},
		})
		return
	}

	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, nil, -32700, "Parse error")
		return
	}

	// DF-058: `ping` is the MCP keepalive — the receiver MUST answer
	// promptly with a success response whose id echoes the request id
	// and whose result is an empty object (MCP spec). Intercept before
	// the registry so it works even with no handlers registered.
	if req.Method == "ping" {
		writeRPCResult(w, req.ID, json.RawMessage("{}"))
		return
	}

	// DF-063: a tools/call naming a tool that is not published is an
	// error in the request parameters, not a tool execution failure.
	// The dispatch handler wraps any Execute error — including
	// not-found — into a CallToolResult with isError=true, which is
	// MCP's contract for failures INSIDE a known tool. Here the unknown
	// tool gets the JSON-RPC invalid-params error (-32602) with the tool
	// named, so a client can tell it apart from a successful or
	// in-tool-failed call without parsing content text. A server built
	// without WithToolLister keeps the legacy behavior.
	if req.Method == "tools/call" && s.tools != nil {
		var params struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(req.Params, &params); err == nil && !s.hasTool(params.Name) {
			writeRPCError(w, req.ID, -32602, fmt.Sprintf("tool %q not found", params.Name))
			return
		}
	}

	result, err := s.registry.Handle(r.Context(), req.Method, req.Params)
	if err != nil {
		// Check for MCPError to extract code/message
		if mcpErr, ok := err.(*handlers.MCPError); ok {
			writeRPCError(w, req.ID, mcpErr.Code, mcpErr.Message)
			return
		}
		// Generic error → -32000
		writeRPCError(w, req.ID, -32000, err.Error())
		return
	}

	// Notifications (id is nil/absent) get no response per JSON-RPC spec,
	// but we still return a response for robustness — MCP clients vary.
	resp := rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
	// If result is nil (e.g. notification), omit it from JSON
	if result == nil {
		resp.Result = nil
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// Best-effort: can't change status code after header sent
		_ = fmt.Errorf("encode rpc response: %w", err)
	}
}

// hasTool reports whether name is among the wired tool source's published
// tool names. Used to classify tools/call requests for unpublished tools
// before dispatch (DF-063).
func (s *HTTPServer) hasTool(name string) bool {
	for _, t := range s.tools.ListTools() {
		if t.Name == name {
			return true
		}
	}
	return false
}

// writeRPCError writes a JSON-RPC error response.
func writeRPCError(w http.ResponseWriter, id interface{}, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &rpcError{
			Code:    code,
			Message: message,
		},
	})
}

// writeRPCResult writes a JSON-RPC success response with the given result.
// Pass json.RawMessage("{}") for an explicit empty result object (the
// omitempty tag would otherwise drop an empty map).
func writeRPCResult(w http.ResponseWriter, id interface{}, result interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}
