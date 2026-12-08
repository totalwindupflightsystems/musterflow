#!/usr/bin/env python3
"""MusterFlow dogfood round-10 fire 3 — MCP surface walk (tick 2026-12-08-01-06-48).

Owns both child process groups (probe backend + dashboard), runs the documented
MCP happy path + negative arms + dynamic add/remove, tears everything down, and
asserts the ports are quiet. Writes raw/ outputs + a JSON summary.

Arms:
  A. connect cold/warm/cold2 (pristine dirs dd1, dd1 again, dd2) — Step 2b pair
  B. dashboard boot on :19971 (loopback, tokenless scratch)
  C. MCP handshake: initialize -> tools/list (naming per DF-039 fix)
  D. tools/call find-pets (ARRAY response, DF-016 fix verification)
  E. tools/call get-pet object + negatives (unknown tool, missing required arg)
  F. GET /api/mcp/info — tool count parity with tools/list
  G. dynamic ADD: connect same spec again while running (DF-015) -> bare name
     withdrawn, two namespaced names (DF-039 fix verification)
  H. removal: disconnect the duplicate -> tools update without restart (DF-029)
  I. full disconnect -> zero tools
"""
import json
import os
import shutil
import signal
import subprocess
import time
import urllib.request
import urllib.error

ROOT = "/home/kara/.hermes/cache/scratch/mf-df-20261208-fire3"
SRC = os.path.join(ROOT, "srcroot")
BIN = os.path.join(ROOT, "musterflow")
RAW = os.path.join(ROOT, "raw")
HOME = os.path.join(ROOT, "home")
DD1 = os.path.join(ROOT, "dd1")
DD2 = os.path.join(ROOT, "dd2")
BACKEND_PORT = 20081
DASH_PORT = 19971
SPEC_URL = "http://127.0.0.1:%d/openapi.json" % BACKEND_PORT
MCP_URL = "http://127.0.0.1:%d/mcp" % DASH_PORT
DASH = "http://127.0.0.1:%d" % DASH_PORT

results = {"steps": []}


def step(name, ok, detail, artifact=None):
    results["steps"].append({"step": name, "ok": bool(ok), "detail": detail})
    print(("[%s] %s" % ("PASS" if ok else "FAIL", detail)), flush=True)
    if artifact:
        with open(os.path.join(RAW, artifact), "w") as fh:
            fh.write(detail if isinstance(detail, str) else json.dumps(detail, indent=2))


def mf_env(dd):
    env = dict(os.environ)
    env["HOME"] = HOME
    return env


def run_mf(args, dd, timeout=60):
    cmd = [BIN, "--data-dir", dd] + args
    t0 = time.monotonic()
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout,
                       env=mf_env(dd), cwd=ROOT)
    ms = int((time.monotonic() - t0) * 1000)
    return p, ms


def http(method, url, body=None, timeout=15, headers=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method,
                                 headers=headers or {"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read().decode())
        except Exception:
            return e.code, {}


def wait_health(deadline_s=20):
    t0 = time.monotonic()
    while time.monotonic() - t0 < deadline_s:
        try:
            code, body = http("GET", DASH + "/api/health", timeout=2)
            if code == 200:
                return int((time.monotonic() - t0) * 1000), body
        except Exception:
            pass
        time.sleep(0.05)
    return -1, {}


def main():
    # -- start probe backend -------------------------------------------------
    probe = subprocess.Popen(["python3", os.path.join(ROOT, "probe_api.py")],
                             stdout=open(os.path.join(RAW, "probe.log"), "w"),
                             stderr=subprocess.STDOUT, cwd=ROOT,
                             start_new_session=True)
    try:
        time.sleep(0.6)
        code, body = http("GET", SPEC_URL, timeout=5)
        step("backend_up", code == 200 and body.get("info", {}).get("title") == "probe-pets",
             "probe backend rc=%s title=%s" % (code, body.get("info", {}).get("title")))

        # -- A. connect cold / warm / cold2 ---------------------------------
        p, ms = run_mf(["connect", SPEC_URL], DD1)          # COLD (pristine dd1)
        step("connect_cold", p.returncode == 0,
             "rc=%d %dms out=%s err=%s" % (p.returncode, ms, p.stdout.strip()[:200], p.stderr.strip()[:200]),
             "connect_cold.txt")
        results["timings_ms"] = {"connect_cold": ms}
        p, ms = run_mf(["connect", SPEC_URL], DD1)          # WARM (same dir)
        results["timings_ms"]["connect_warm"] = ms
        step("connect_warm", p.returncode == 0, "rc=%d %dms" % (p.returncode, ms),
             "connect_warm.txt")
        p, ms = run_mf(["connect", SPEC_URL], DD2)          # COLD2 (pristine dd2)
        results["timings_ms"]["connect_cold2"] = ms
        step("connect_cold2", p.returncode == 0, "rc=%d %dms" % (p.returncode, ms),
             "connect_cold2.txt")

        # -- B. dashboard boot ----------------------------------------------
        pc, pms = run_mf(["config", "set", "port", str(DASH_PORT)], DD1)
        step("config_port", pc.returncode == 0, "config set port rc=%d (%dms)" % (pc.returncode, pms))
        dash = subprocess.Popen([BIN, "--data-dir", DD1, "start",
                                 "--dashboard-addr", ":%d" % DASH_PORT],
                                stdout=open(os.path.join(RAW, "dash.log"), "w"),
                                stderr=subprocess.STDOUT, cwd=ROOT, env=mf_env(DD1),
                                start_new_session=True)
        boot_ms, health = wait_health()
        step("dashboard_boot", boot_ms >= 0,
             "boot %dms health=%s" % (boot_ms, json.dumps(health)), "boot.txt")
        results["timings_ms"]["dashboard_boot"] = boot_ms

        # -- C. MCP handshake ------------------------------------------------
        code, init = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 0, "method": "initialize",
                                            "params": {"protocolVersion": "2024-11-05",
                                                       "capabilities": {}, "clientInfo": {"name": "dogfood-r10f3", "version": "1.0"}}})
        proto = (init.get("result") or {}).get("protocolVersion", "")
        step("mcp_initialize", code == 200 and proto == "2024-11-05",
             "http=%d protocolVersion=%s" % (code, proto), "mcp_initialize.json")
        http("POST", MCP_URL, {"jsonrpc": "2.0", "method": "notifications/initialized"})

        t0 = time.monotonic()
        code, tl = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}})
        list_ms = int((time.monotonic() - t0) * 1000)
        tools = [t["name"] for t in (tl.get("result") or {}).get("tools", [])]
        step("tools_list", code == 200 and len(tools) > 0,
             "http=%d %dms tools=%s" % (code, list_ms, tools), "tools_list_1.json")
        results["timings_ms"]["tools_list"] = list_ms

        # naming per DF-039 fix: namespaced + bare-while-unique
        has_ns = any("__" in t for t in tools)
        has_bare = any("__" not in t for t in tools)
        step("naming_v2", has_ns and has_bare,
             "namespaced=%s bare=%s tools=%s" % (has_ns, has_bare, tools), "naming_1.txt")

        # -- D. array response via tools/call (DF-016) ------------------------
        t0 = time.monotonic()
        code, call = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 2, "method": "tools/call",
                                            "params": {"name": "probe-pets__find-pets", "arguments": {}}})
        call_ms = int((time.monotonic() - t0) * 1000)
        content = (call.get("result") or {}).get("content") or []
        text0 = content[0].get("text", "") if content else ""
        parsed = None
        try:
            parsed = json.loads(text0)
        except Exception:
            pass
        is_array = isinstance(parsed, list) and len(parsed) == 2
        step("tools_call_array", code == 200 and is_array,
             "http=%d %dms content_type=%s parsed=%s" % (code, call_ms,
             content[0].get("type") if content else None, type(parsed).__name__),
             "mcp_call_array.json")
        results["timings_ms"]["tools_call_first"] = call_ms
        for i in range(3):
            t0 = time.monotonic()
            http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 10 + i, "method": "tools/call",
                                   "params": {"name": "probe-pets__find-pets", "arguments": {}}})
            results["timings_ms"].setdefault("tools_call_steady_ms", []).append(int((time.monotonic() - t0) * 1000))

        # -- E. object call + negatives --------------------------------------
        code, call2 = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 3, "method": "tools/call",
                                             "params": {"name": "probe-pets__get-pet", "arguments": {"id": "1"}}})
        obj = None
        try:
            obj = json.loads(((call2.get("result") or {}).get("content") or [{}])[0].get("text", ""))
        except Exception:
            pass
        step("tools_call_object", code == 200 and isinstance(obj, dict) and obj.get("id") == 1,
             "http=%d obj=%s" % (code, json.dumps(obj)), "mcp_call_object.json")
        code, unk = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 4, "method": "tools/call",
                                           "params": {"name": "no-such-tool", "arguments": {}}})
        has_err = "error" in unk
        step("tools_call_unknown", code in (200, 400, 404) and has_err,
             "http=%d error=%s" % (code, json.dumps(unk.get("error"))), "mcp_call_unknown.json")
        code, neg = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 5, "method": "tools/call",
                                           "params": {"name": "probe-pets__get-pet", "arguments": {}}})
        step("tools_call_missing_arg", code in (200, 400, 422) and ("error" in neg or "isError" in json.dumps(neg)),
             "http=%d body=%s" % (code, json.dumps(neg)[:300]), "mcp_call_missing_arg.json")

        # -- F. /api/mcp/info parity -----------------------------------------
        code, info = http("GET", DASH + "/api/mcp/info")
        n_info = info.get("tool_count", info.get("toolCount", -1))
        step("mcp_info", code == 200 and n_info == len(tools),
             "http=%d tool_count=%s tools_list_n=%d keys=%s" % (code, n_info, len(tools), sorted(info.keys())),
             "mcp_info_1.json")

        # -- G. dynamic ADD (DF-015) + bare withdrawal (DF-039) ---------------
        p, ms = run_mf(["connect", SPEC_URL], DD1)          # routes through dashboard
        step("dynamic_add_connect", p.returncode == 0,
             "rc=%d %dms out=%s" % (p.returncode, ms, p.stdout.strip()[:200]), "dynamic_add.txt")
        code, tl2 = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 6, "method": "tools/list", "params": {}})
        tools2 = sorted(t["name"] for t in (tl2.get("result") or {}).get("tools", []))
        bare_gone = not any(t == "find-pets" for t in tools2)
        ns_count = sum(1 for t in tools2 if t.endswith("__find-pets"))
        step("dynamic_add_tools", code == 200 and ns_count == 2 and bare_gone,
             "http=%d bare_withdrawn=%s namespaced_find_pets=%d tools=%s" % (code, bare_gone, ns_count, tools2),
             "tools_list_2.json")

        # -- H. removal (DF-029) ----------------------------------------------
        code, apis = http("GET", DASH + "/api/apis")
        ids = [a.get("id") or a.get("name") for a in (apis.get("apis") or apis if isinstance(apis, list) else [])]
        # disconnect via CLI (routes through dashboard HTTP)
        p, ms = run_mf(["disconnect", "probe-pets-2"], DD1)
        if p.returncode != 0:
            p, ms = run_mf(["disconnect", "probe-pets"], DD1)
        code, tl3 = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 7, "method": "tools/list", "params": {}})
        tools3 = sorted(t["name"] for t in (tl3.get("result") or {}).get("tools", []))
        ns_after = sum(1 for t in tools3 if t.endswith("__find-pets"))
        step("removal_updates", code == 200 and ns_after == 1,
             "http=%d namespaced_find_pets_after_disconnect=%d tools=%s" % (code, ns_after, tools3),
             "tools_list_3.json")

        # -- I. full disconnect -> zero tools ---------------------------------
        code, apis2 = http("GET", DASH + "/api/apis")
        listing = apis2 if isinstance(apis2, list) else (apis2.get("apis") or [])
        for a in listing:
            aid = a.get("id") if isinstance(a, dict) else a
            run_mf(["disconnect", str(aid)], DD1)
        code, tl4 = http("POST", MCP_URL, {"jsonrpc": "2.0", "id": 8, "method": "tools/list", "params": {}})
        tools4 = [t["name"] for t in (tl4.get("result") or {}).get("tools", [])]
        step("full_disconnect_zero", code == 200 and len(tools4) == 0,
             "http=%d tools_after=%s" % (code, tools4), "tools_list_4.json")

    finally:
        # -- teardown: kill both process groups, assert ports quiet ---------
        for proc in [dash if "dash" in dir() else None, probe]:
            if proc and proc.poll() is None:
                try:
                    os.killpg(os.getpgid(proc.pid), signal.SIGTERM)
                except ProcessLookupError:
                    pass
        time.sleep(0.8)
        for proc in [dash if "dash" in dir() else None, probe]:
            if proc and proc.poll() is None:
                try:
                    os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
                except ProcessLookupError:
                    pass
        ss = subprocess.run(["ss", "-tln"], capture_output=True, text=True).stdout
        quiet = (":%d " % BACKEND_PORT) not in ss and (":%d " % DASH_PORT) not in ss
        step("ports_quiet_after_teardown", quiet, "ss -tln shows no 20081/19971 LISTEN" if quiet else ss)

    with open(os.path.join(RAW, "summary.json"), "w") as fh:
        json.dump(results, fh, indent=2)
    print(json.dumps(results["timings_ms"]))
    print("SUMMARY ok=%d/%d" % (sum(1 for s in results["steps"] if s["ok"]), len(results["steps"])))


if __name__ == "__main__":
    main()
