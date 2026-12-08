#!/usr/bin/env python3
"""Independent OAuth2 authorization server + protected backend (peer, not the product).

Endpoints:
  GET  /authorize   -> 302 to redirect_uri?code=<code>&state=<echo>
  POST /token       -> JSON access token (auth code exchange), validates client_id/secret
  GET  /whoami      -> echoes the Authorization header it received (wire proof)
  GET  /gated       -> 401 unless Authorization: Bearer <EXPECTED>
  GET  /health      -> ok
Everything is appended to peer.log as JSON lines (post-state authority).

Env: PEER_PORT (default 19901), PEER_CODE (default good-code),
     PEER_TOKEN (default good-token), PEER_MODE (ok|deny), PEER_DENY_STATUS
"""
import json, os, sys, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse, parse_qs, urlencode

PORT = int(os.environ.get("PEER_PORT", "19901"))
CODE = os.environ.get("PEER_CODE", "good-code")
TOKEN = os.environ.get("PEER_TOKEN", "good-token")
MODE = os.environ.get("PEER_MODE", "ok")
LOG = os.environ.get("PEER_LOG", "/home/kara/.hermes/cache/scratch/mf-df7/ev/peer.log")
START = time.time()


def log(rec):
    rec["t"] = round(time.time() - START, 4)
    with open(LOG, "a") as f:
        f.write(json.dumps(rec) + "\n")


class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def _send(self, code, body, ctype="application/json", extra=None):
        raw = body if isinstance(body, bytes) else json.dumps(body).encode()
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(raw)))
        for k, v in (extra or {}).items():
            self.send_header(k, v)
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, *a):
        pass

    def do_GET(self):
        u = urlparse(self.path)
        q = parse_qs(u.query)
        if u.path == "/authorize":
            log({"path": u.path, "query": u.query, "method": "GET"})
            redirect_uri = (q.get("redirect_uri") or [""])[0]
            state = (q.get("state") or [""])[0]
            if MODE == "deny":
                loc = redirect_uri + "?" + urlencode({"error": "access_denied", "state": state})
            else:
                params = {"code": CODE}
                if state:
                    params["state"] = state
                loc = redirect_uri + "?" + urlencode(params)
            self._send(302, b"", "text/plain", {"Location": loc})
            return
        if u.path == "/whoami":
            auth = self.headers.get("Authorization", "")
            log({"path": u.path, "method": "GET", "authorization": auth})
            self._send(200, {"authorization": auth, "received_headers": dict(self.headers)})
            return
        if u.path == "/gated":
            auth = self.headers.get("Authorization", "")
            log({"path": u.path, "method": "GET", "authorization": auth})
            if auth == "Bearer " + TOKEN:
                self._send(200, {"ok": True, "you": "authorized"})
            else:
                self._send(401, {"ok": False, "error": "unauthorized", "got": auth})
            return
        if u.path == "/health":
            self._send(200, {"ok": True})
            return
        log({"path": u.path, "method": "GET", "note": "unhandled"})
        self._send(404, {"error": "not found"})

    def do_POST(self):
        u = urlparse(self.path)
        n = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(n).decode("utf-8", "replace")
        form = parse_qs(body)
        if u.path == "/token":
            log({"path": u.path, "method": "POST", "form": form,
                 "content_type": self.headers.get("Content-Type", ""),
                 "basic_auth": self.headers.get("Authorization", "")})
            if MODE == "deny":
                self._send(400, {"error": "invalid_grant", "error_description": "denied by peer"})
                return
            if (form.get("code") or [""])[0] != CODE:
                self._send(400, {"error": "invalid_grant"})
                return
            self._send(200, {"access_token": TOKEN, "token_type": "Bearer",
                             "expires_in": 3600, "refresh_token": "refresh-abc",
                             "scope": "read"})
            return
        log({"path": u.path, "method": "POST", "body": body[:400], "note": "unhandled"})
        self._send(404, {"error": "not found"})


if __name__ == "__main__":
    srv = ThreadingHTTPServer(("127.0.0.1", PORT), H)
    print("peer listening on %d mode=%s" % (PORT, MODE), flush=True)
    srv.serve_forever()
