#!/usr/bin/env python3
"""Raw JSON-RPC MCP battery for MusterFlow /mcp (dogfood r10 fire 10).

Sends each probe as one HTTP POST, captures label/status/wall-ms/body, and
appends one record per call to results.jsonl as it completes.
"""
import json
import time
import urllib.request
import urllib.error

BASE = "http://127.0.0.1:20100"
OUT = "results.jsonl"
PROTO = "2025-03-26"


def send(label, method=None, params=None, body=None, headers=None, notify=False, rid=None):
    if body is None:
        req = {"jsonrpc": "2.0", "method": method}
        if rid is not None:
            req["id"] = rid
        if params is not None:
            req["params"] = params
        body = json.dumps(req)
    h = {"Content-Type": "application/json"}
    if headers:
        h.update(headers)
    r = urllib.request.Request(BASE + "/mcp", data=body.encode(), headers=h, method="POST")
    t0 = time.monotonic()
    rec = {"label": label, "sent_body": body if len(body) < 400 else body[:400] + "..."}
    try:
        with urllib.request.urlopen(r, timeout=15) as resp:
            payload = resp.read()
            rec.update({
                "http_status": resp.status,
                "content_type": resp.headers.get("Content-Type"),
                "wall_ms": round((time.monotonic() - t0) * 1000, 2),
                "body": payload.decode("utf-8", "replace"),
            })
    except urllib.error.HTTPError as e:
        rec.update({
            "http_status": e.code,
            "content_type": e.headers.get("Content-Type"),
            "wall_ms": round((time.monotonic() - t0) * 1000, 2),
            "body": e.read().decode("utf-8", "replace"),
        })
    except Exception as e:
        rec.update({"http_status": None, "error": repr(e)})
    try:
        parsed = json.loads(rec.get("body", "") or "{}")
        if "error" in parsed:
            rec["rpc_error"] = parsed["error"]
        if "result" in parsed:
            rec["result_keys"] = sorted(parsed["result"].keys())
    except Exception:
        pass
    with open(OUT, "a") as f:
        f.write(json.dumps(rec) + "\n")
        f.flush()
    print(json.dumps({k: rec[k] for k in ("label", "http_status", "wall_ms") if k in rec}))
    if "rpc_error" in rec:
        print("   rpc_error:", json.dumps(rec["rpc_error"]))
    return rec


results = {}
# 1 initialize
init = send("initialize", method="initialize",
            params={"protocolVersion": PROTO, "capabilities": {}, "clientInfo": {"name": "df-probe", "version": "0.0"}}, rid=1)
results["initialize"] = init.get("body", "")[:500]
# 2 notifications/initialized (notification -> no reply expected)
send("notifications/initialized", method="notifications/initialized")
# 3 notifications/cancelled too
send("notifications/cancelled", method="notifications/cancelled", params={"requestId": 1}, rid=None)
# 4 tools/list
tl = send("tools/list", method="tools/list", params={}, rid=2)
results["tools_list"] = tl.get("body", "")[:2000]
# 5 tools/call success on the echo tool
tc = send("tools/call.success", method="tools/call", params={"name": "df-probe-a__getEcho", "arguments": {}}, rid=3)
results["tools_call"] = tc.get("body", "")[:600]
# 6 tools/call unknown tool
send("tools/call.unknown-tool", method="tools/call", params={"name": "no-such-tool-x", "arguments": {}}, rid=4)
# 7 tools/call missing params entirely
send("tools/call.no-params", method="tools/call", rid=5)
# 8 ping
send("ping", method="ping", rid=6)
# 9 unknown method
send("unknown-method", method="resources/list", rid=7)
# 10 batch array (JSON-RPC 2.0 batching)
send("batch-array", body=json.dumps([{"jsonrpc": "2.0", "id": 8, "method": "ping"}]))
# 11 malformed json
send("malformed-json", body="{not json")
# 12 foreign Origin
send("origin-evil", method="tools/list", params={}, rid=9, headers={"Origin": "https://evil.example"})
# 13 Origin evil on REST twin
r = urllib.request.Request(BASE + "/api/apis", headers={"Origin": "https://evil.example"})
t0 = time.monotonic()
try:
    with urllib.request.urlopen(r, timeout=10) as resp:
        rest_rec = {"label": "origin-evil-rest", "http_status": resp.status,
                    "wall_ms": round((time.monotonic() - t0) * 1000, 2),
                    "body": resp.read().decode()[:200]}
except Exception as e:
    rest_rec = {"label": "origin-evil-rest", "error": repr(e)}
with open(OUT, "a") as f:
    f.write(json.dumps(rest_rec) + "\n")
print("origin-evil-rest:", rest_rec.get("http_status", rest_rec.get("error")))
# 14 tools/call secure WITH auth argument (credential path over MCP)
ts = send("tools/call.secure", method="tools/call", params={"name": "df-probe-a__getSecure", "arguments": {"auth": "df-probe-a"}}, rid=10)
results["tools_call_secure"] = ts.get("body", "")[:600]
with open("summary.json", "w") as f:
    json.dump(results, f, indent=1)
print("DONE")
