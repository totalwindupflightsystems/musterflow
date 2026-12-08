== MCP transcript @20310/mcp (curl, 2026-12-08 ~06:37Z) ==
tools/list -> 4 tools (names):
  df-probe-shdw__getEcho  df-probe-shdw__getSecure  df-probe-shdw-2__getSecure  df-probe-shdw-2__getEcho
df-probe-shdw__getSecure inputSchema: {"properties":{},"type":"object"}
tools/call getSecure {auth:df-probe-shdw} -> 200 isError=true "Error: HTTP error: 404 Not Found"
tools/call getSecure {} (after auth add + --key stored) -> 200 isError=true "Error: HTTP error: 401 Unauthorized"
tools/call getSecure {auth:no-such-cred} -> 200 isError=true "Error: HTTP error: 404 Not Found"
tools/call getEcho {} -> isError:null content served_by alpha
Origin: https://evil.example on POST /mcp -> 200 (tools/list served)
Origin: https://evil.example on GET /api/apis -> 200
