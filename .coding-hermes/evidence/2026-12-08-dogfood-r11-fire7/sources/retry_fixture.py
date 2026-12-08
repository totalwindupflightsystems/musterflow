#!/usr/bin/env python3
"""Retry-semantics fixture for musterflow dogfood r11 fire7 (tick 20-34-06).

Counts every request per (method, path) and returns scripted statuses:
  GET  /ok           -> 200 always
  GET  /flaky        -> 503 on attempts 1..FAILS_FLUENT, then 200 (fluent recovery)
  GET  /always503    -> 503 always
  POST /items        -> 503 on attempt 1, then 201 (posts duplicate if replayed)
Every request is appended to REQLOG as:  <iso-ts>\t<method>\t<path>\t<attempt#>\t<body-bytes>
"""
import json
import os
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PORT = int(sys.argv[1])
REQLOG = sys.argv[2]
FAILS_FLUENT = int(sys.argv[3]) if len(sys.argv) > 3 else 1

lock = threading.Lock()
counters = {}
bodies = []


def bump(key):
    with lock:
        counters[key] = counters.get(key, 0) + 1
        return counters[key]


class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, fmt, *a):  # silence stderr noise
        pass

    def _record(self, method, path, n, body):
        with open(REQLOG, "a") as f:
            f.write("%s\t%s\t%s\t%d\t%d\t%s\n" % (
                __import__("datetime").datetime.utcnow().isoformat(),
                method, path, n, len(body), body[:200].decode("utf-8", "replace")))

    def _send(self, code, payload):
        data = json.dumps(payload).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _handle(self, method):
        path = self.path.split("?")[0]
        n = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(n) if n else b""
        attempt = bump(method + " " + path)
        self._record(method, path, attempt, body)
        if path == "/__reset":
            with lock:
                counters.clear()
            return self._send(200, {"reset": True})
        if path == "/ok":
            return self._send(200, {"ok": True, "attempt": attempt})
        if path == "/flaky":
            if attempt <= FAILS_FLUENT:
                return self._send(503, {"error": "transient", "attempt": attempt})
            return self._send(200, {"ok": True, "attempt": attempt})
        if path == "/always503":
            return self._send(503, {"error": "always", "attempt": attempt})
        if path == "/always500":
            return self._send(500, {"error": "boom", "attempt": attempt})
        if path == "/ratelimited":
            return self._send(429, {"error": "slow down", "attempt": attempt})
        if path == "/slow":
            import time
            time.sleep(float(self.headers.get("X-Sleep") or 60))
            return self._send(200, {"ok": True, "slow": True})
        if path == "/itemsfail" and method == "POST":
            return self._send(503, {"error": "always", "attempt": attempt})
        if path == "/items" and method == "POST":
            if attempt == 1:
                return self._send(503, {"error": "transient", "attempt": attempt})
            return self._send(201, {"id": "item-%d" % attempt, "attempt": attempt})
        return self._send(404, {"error": "not found", "path": path})

    def do_GET(self):
        self._handle("GET")

    def do_POST(self):
        self._handle("POST")

    def do_HEAD(self):
        self._handle("HEAD")


if __name__ == "__main__":
    open(REQLOG, "a").close()
    srv = ThreadingHTTPServer(("127.0.0.1", PORT), H)
    srv.serve_forever()
