# Security and UI source evidence

Commit: 40429fc1b4f39fe49663b745c87d0e6107472826.

## Browser bearer bootstrap

internal/dashboard/index.html and web/index.html read the dashboard bearer from the URL query parameter token, then persist it in sessionStorage. The served disk page is 13549 bytes; the embedded page served from a non-repo cwd is 6496 bytes. Both contain the query-token bootstrap.

```
var q = new URLSearchParams(window.location.search).get('token');
if (q) {
  authToken = q;
  sessionStorage.setItem('musterflow_dashboard_token', q);
}
```

A bearer in the query string is retained in browser history and copied URLs, and can be captured by URL-logging intermediaries. sessionStorage reduces persistence but does not remove the initial exposure.

## Published-container transport

docker-compose.yml publishes 9876:9876 and starts the daemon on 0.0.0.0:9876 with a bearer token. cmd/musterflow/main.go uses http.Server.ListenAndServe, not TLS. docs/operations.md:152 says to front the listener with TLS, but that file has no inbound README link (DOC-031) and the README/compose deployment path does not state the requirement. The live fail-closed control without a token returned exit 1 and named both remedies; this is a positive auth gate, not a defect.
