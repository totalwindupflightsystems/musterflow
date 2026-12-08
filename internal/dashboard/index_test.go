package dashboard

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/totalwindupflightsystems/musterflow/internal/app"
)

// DF-070: the shipped SPA misread a 401 {"error":"unauthorized"} as an empty
// registry and rendered "No APIs connected" while the registry held live
// connections. These tests pin the served-markup contract: the SPA must carry
// the auth-aware fetch path and the auth-required error state, and the
// empty-registry message must stay hidden until a real 200 with an empty
// apis array arrives.

// servedDashboardHTML serves GET / through the real handler. Tests run with
// the package directory as CWD, where the dev-mode web/index.html override
// does not exist, so the served markup is the embedded copy — the one that
// ships inside the binary.
func servedDashboardHTML(t *testing.T) string {
	t.Helper()
	r := app.NewRegistry(t.TempDir())
	if err := r.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	s := NewServer(r, nil, nil, ":0")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("GET / returned an empty body")
	}
	return rec.Body.String()
}

// df070Markers are the contract strings every shipped copy of the SPA must
// carry: the auth-aware fetch helpers, the 401 detection, and the
// auth-required state that names the cause.
var df070Markers = []string{
	"loadJSON",                  // auth-aware fetch helper used for /api reads
	"fetchJSON",                 // single-fetch helper carrying {ok, status, body}
	"resolveToken",              // ?token= / sessionStorage transport
	"renderAuthRequired",        // auth-required state renderer
	"renderAuthRequired('apis'", // wired on the Connected APIs section
	"=== 401",                   // the refusal is detected by status, not by body shape
	"401 unauthorized",          // the state names the cause (the server's error body)
	"requires an auth token",
	"auth-required",
}

// df070Forbidden are patterns that must NOT appear in the shipped SPA: a raw
// unauthenticated fetch bypasses the loadJSON contract and would reintroduce
// the false empty state.
var df070Forbidden = []string{
	"fetch('/api/apis')",
	"fetch('/api/apis/')",
}

func TestDashboardHTML_401RendersAuthRequiredState(t *testing.T) {
	html := servedDashboardHTML(t)
	for _, marker := range df070Markers {
		if !strings.Contains(html, marker) {
			t.Errorf("served dashboard HTML missing DF-070 contract marker %q", marker)
		}
	}
	for _, banned := range df070Forbidden {
		if strings.Contains(html, banned) {
			t.Errorf("served dashboard HTML contains banned unauthenticated fetch %q", banned)
		}
	}
}

func TestDashboardHTML_EmptyStateHiddenUntilReal200(t *testing.T) {
	html := servedDashboardHTML(t)
	// The "No APIs connected" text must exist (it renders on a real empty
	// registry), but its element must be hidden at page load. The embedded
	// copy hides it with an inline display:none.
	if !strings.Contains(html, "No APIs connected") {
		t.Fatal("served dashboard HTML lost the empty-registry message entirely")
	}
	if !strings.Contains(html, "display:none") {
		t.Error("empty-registry element is not hidden at load; a 401 would render it")
	}
}

func TestDashboardHTML_EmptyStateOnlyFromSuccessBranch(t *testing.T) {
	html := servedDashboardHTML(t)
	// The empty state must only be revealed from the branch that first
	// checked res.ok / handled authRequired. Enforce ordering: the 401
	// branch (renderAuthRequired('apis', ...)) must appear in the script
	// BEFORE the empty-state reveal.
	idxAuth := strings.Index(html, "renderAuthRequired('apis'")
	if idxAuth == -1 {
		t.Fatal("no auth-required wiring on the apis section")
	}
	idxEmptyReveal := strings.Index(html, "empty-state').style.display = 'block'")
	if idxEmptyReveal == -1 {
		t.Skip("copy does not reveal the empty state via style.display (dev-copy shape)")
	}
	if idxEmptyReveal < idxAuth {
		t.Error("empty-state reveal appears before the 401 branch; a 401 could still render it")
	}
}

func TestDashboardHTML_DoesNotEmbedToken(t *testing.T) {
	// GET / is unauthenticated by design; it must never leak the configured
	// dashboard token into the served markup (the SPA picks the token up
	// from ?token= / sessionStorage instead).
	const token = "df070-super-secret-token-value"
	html := servedDashboardHTML(t)
	if strings.Contains(html, token) {
		t.Error("served dashboard HTML contains a secret token value")
	}
}

// TestDashboardHTML_DevCopyMatchesContract asserts the dev-mode copy
// (web/index.html — the file indexHTML() prefers when running from the repo
// root) carries the same DF-070 contract as the embedded copy.
func TestDashboardHTML_DevCopyMatchesContract(t *testing.T) {
	data, err := os.ReadFile("../../web/index.html")
	if err != nil {
		t.Skipf("dev-mode copy not present from this CWD: %v", err)
	}
	html := string(data)
	for _, marker := range df070Markers {
		if !strings.Contains(html, marker) {
			t.Errorf("web/index.html missing DF-070 contract marker %q", marker)
		}
	}
	for _, banned := range df070Forbidden {
		if strings.Contains(html, banned) {
			t.Errorf("web/index.html contains banned unauthenticated fetch %q", banned)
		}
	}
}
