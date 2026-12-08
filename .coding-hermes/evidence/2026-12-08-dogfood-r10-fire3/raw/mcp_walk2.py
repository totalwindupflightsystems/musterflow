#!/usr/bin/env python3
"""MCP walk follow-up (fire 3): capture the unknown-tool tools/call BODY, and
run the corrected two-API collision arm (distinct spec, same operationIds)
to verify bare-name withdrawal (DF-039 contract) and per-connection removal
(DF-029 contract). Same process-group ownership as mcp_walk.py."""
import json
import os
import signal
import subprocess
import time
import urllib.request
import urllib.error

ROOT = "/home/kara/.hermes/cache/scratch/mf-df-20261208-fire3"
BIN = os.path.join(ROOT, "musterflow")
RAW = os.path.join(ROOT, "raw")
HOME = os.path.join(ROOT, "home")
DD1 = os.path.join(ROOT, "dd1")
BACKEND_PORT = 20081
DASH_PORT = 19971
MCP_URL = "http://127.0.0.1:%d/mcp" % DASH_PORT
DASH = "http://127.0.0.1:%d" % DASH_PORT

SPEC2 = {
    "openapi": "3.0.0",
    "info": {"title": "probe-pets-two", "version": "1.0.0"},
    "servers": [{"url": "http://127.0.0.1:20081"}],
    "paths": {
        "/pets": {"get": {"summary": "list pets", "operationId": "find-pets",
                          "responses": {"200": {"description": "ok"}}}},
    },
}
results = {"steps": []}


def step(name, ok, detail):
    results["steps"].append({"step": name, "ok": bool(ok), "detail": detail})
    print(("[%s] %s" % ("PASS" if ok else "FAIL", detail)), flush=True)


def http(method, url, body=None, timeout=10):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method,
                                 headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read().decode())
        except Exception:
            return e.code, {}


def mf(args):
    cmd = [BIN, "--data-dir", DD1] + args
    return subprocess.run(cmd, capture_output=True, text=True, timeout=60,
                          env={**os.environ, "HOME": HOME}, cwd=ROOT)


def main():
    # reset dd1 to a fresh one-connection state
    with open(os.path.join(RAW, "spec2.json"), "w") as fh:
        json.dump(SPEC2, fh)
    probe = subprocess.Popen(["python3", os.path.join(ROOT, "probe_api.py")],
                             stdout=open(os.path.join(RAW, "probe2.log"), "w"),
                             stderr=subprocess.STDOUT, cwd=ROOT, start_new_session=True)
    dash = None
    try:
        time.sleep(0.6)
        p = mf(["connect", "http://127.0.0.1:%d/openapi.json" % BACKEND_PORT])
        step("reconnect_probe_pets", p.returncode == 0, "rc=%d out=%s" % (p.returncode, p.stdout.strip()[:80]))
        mf(["config", "set", "port", str(DASH_PORT)])
        dash = subprocess.Popen([BIN, "--data-dir", DD1, "start", "--dashboard-addr", ":%d" % DASH_PORT],
                                stdout=open(os.path.join(RAW, "dash2.log"), "w"),
                                stderr=subprocess.STDOUT, cwd=ROOT,
                                env={**os.environ, "HOME": HOME}, start_new_session=True)
        t0 = time.monotonic()
        while time.monotonic() - t0 < 20:
            try:
                if http("GET", DASH + "/api/health", timeout=2)[0] == 200:
                    break
            except Exception:
                pass
            time.sleep(0.05)
        http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 0, "method": "initialize",
                               "params": {"protocolVersion": "2024-11-05", "capabilities": {},
                                          "clientInfo": {"name": "dogfood-r10f3b", "version": "1.0"}}})

        # 1. unknown tool: capture the FULL body
        code, unk = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 1, "method": "tools/call",
                                           "params": {"name": "no-such-tool", "arguments": {}}})
        body_s = json.dumps(unk)
        with open(os.path.join(RAW, "mcp_call_unknown_full.json"), "w") as fh:
            fh.write(body_s)
        is_rpc_error = "error" in unk
        has_iserror = "isError" in body_s
        step("unknown_tool_body", True,
             "http=%d rpc_error=%s isError=%s body=%s" % (code, is_rpc_error, has_iserror, body_s[:400]))

        # 2. collision arm: connect second DISTINCT spec (same operationId)
        p = mf(["connect", os.path.join(RAW, "spec2.json")])
        step("connect_second", p.returncode == 0, "rc=%d out:%s err:%s" % (p.returncode, p.stdout.strip()[:160], p.stderr.strip()[:160]))
        code, tl = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}})
        tools = sorted(t["name"] for t in (tl.get("result") or {}).get("tools", []))
        bare = [t for t in tools if "__" not in t]
        ns2 = [t for t in tools if t.startswith("probe-pets-two__")]
        ns1 = [t for t in tools if t.startswith("probe-pets__")]
        with open(os.path.join(RAW, "tools_list_collision.json"), "w") as fh:
            fh.write(json.dumps(tools, indent=2))
        step("collision_bare_withdrawn", code == 200 and len(ns2) > 0 and len(bare) == 0,
             "bare=%d ns_probe_pets=%d ns_probe_pets_two=%d total=%d" % (len(bare), len(ns1), len(ns2), len(tools)))

        # collision routing: each namespaced tool hits ITS OWN base URL? both
        # connections share one backend here, so content equality is expected;
        # the withdrawal + naming contract is the arm, routing was DF-039's subject.
        code, c2 = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 3, "method": "tools/call",
                                          "params": {"name": "probe-pets-two__find-pets", "arguments": {}}})
        txt = ((c2.get("result") or {}).get("content") or [{}])[0].get("text", "")
        step("collision_call", code == 200 and "probe-cat" in txt, "http=%d text=%s" % (code, txt[:120]))

        # 3. per-connection removal (DF-029): disconnect ONLY the second
        code, apis = http("GET", DASH + "/api/apis")
        listing = apis if isinstance(apis, list) else (apis.get("apis") or [])
        names = [a.get("name") for a in listing if isinstance(a, dict)]
        with open(os.path.join(RAW, "apis_before_disconnect.json"), "w") as fh:
            fh.write(json.dumps(apis, indent=2)[:4000])
        target = "probe-pets-two"
        if target not in names:
            step("find_second_name", False, "names=%s" % names)
            target = None
        if target:
            p = mf(["disconnect", target])
            step("disconnect_second", p.returncode == 0, "rc=%d out=%s" % (p.returncode, p.stdout.strip()[:120]))
            code, tl = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 4, "method": "tools/list", "params": {}})
            tools_after = sorted(t["name"] for t in (tl.get("result") or {}).get("tools", []))
            still_ns2 = [t for t in tools_after if t.startswith("probe-pets-two__")]
            bare_back = [t for t in tools_after if "__" not in t]
            with open(os.path.join(RAW, "tools_list_after_disconnect2.json"), "w") as fh:
                fh.write(json.dumps(tools_after, indent=2))
            step("removal_precise", code == 200 and len(still_ns2) == 0 and len(tools_after) == 6,
                 "second_gone=%s remaining=%d bare_returned=%d tools=%s" % (not still_ns2, len(tools_after), len(bare_back), tools_after))
    finally:
        for proc in [dash, probe]:
            if proc and proc.poll() is None:
                try:
                    os.killpg(os.getpgid(proc.pid), signal.SIGTERM)
                except ProcessLookupError:
                    pass
        time.sleep(0.8)
        for proc in [dash, probe]:
            if proc and proc.poll() is None:
                try:
                    os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
                except ProcessLookupError:
                    pass
        ss = subprocess.run(["ss", "-tln"], capture_output=True, text=True).stdout
        step("ports_quiet", (":20081 " not in ss and ":19971 " not in ss), "teardown verified")

    with open(os.path.join(RAW, "summary2.json"), "w") as fh:
        json.dump(results, fh, indent=2)
    print("SUMMARY ok=%d/%d" % (sum(1 for s in results["steps"] if s["ok"]), len(results["steps"])))


if __name__ == "__main__":
    main()
