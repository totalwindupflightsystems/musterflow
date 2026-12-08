# Browser daemon page-level probe — tick musterflow-dogfood-2026-12-08-10-38-09

Environment: shared Chrome (pid 1968670, remote debugging on 127.0.0.1:9223).
`ss -tln` at walk start showed the Chrome listening before any musterflow process
existed; the daemon predates this tick and serves the whole fleet.

Target-level census at walk time: 19 targets, including 4 tabs at other projects'
loopback services (59181, 29876, 21311, 20163), 3 tabs parked at
http://127.0.0.1:20221/ (title 🐴, prior-fire residue — dead-server tabs that
re-rendered once this tick's dashboard came up), my created tab, plus two
about:blank parked targets and a chrome://newtab.

Probes, in order:
1. Target.createTarget(http://127.0.0.1:20221/) → OK (tab created at about:blank).
2. Runtime.evaluate on the new tab while about:blank → OK (returns url/title,
   readyState; bodyText empty).
3. Page.navigate http://127.0.0.1:20221/ → **TIMED OUT after 30s** (no error body).
4. Re-census: the tab now REPORTS url=http://127.0.0.1:20221/ (attached:false) —
   the navigation eventually completed browser-side, but the CDP reply never came.
5. Runtime.evaluate on that tab → **TIMED OUT after 30s**.
6. Runtime.evaluate on a 3rd-party parked tab already AT 20221 (attached:true) →
   **TIMED OUT after 30s**.
7. browser_exec (Browser Use CLI harness — same daemon backend): new_tab →
   Page.navigate → `_IPCResponseTimeout: Page.navigate timed out after 5s waiting
   for the daemon` (full traceback captured in the session transcript).
8. Control: Runtime.evaluate `1+1` on an about:blank parked target → OK (2).
9. Target.closeTarget(my tab) → OK (tab removed).

Conclusion: page-level CDP sessions hang on LOADED pages while target-level verbs
and about:blank targets answer. The same blockage hits two independent clients
(the Hermes CDP tool and the browser-use harness), so the wedge is in the
daemon/browser, not one client. Fire 1 recorded the same shape twice this morning
("browser daemon down twice, Page.navigate IPC timeout"). The failure is
independent of the product being rendered (other projects' pages at 21311/59181
are equally unevaluable; this tick did not probe their DOMs — no sibling state
was touched).

Remediation direction (for the daemon owner): restart or drain the wedged page
agents; note the browser carries other lanes' tabs, so a restart must be
coordinated, not imposed by a dogfood lane.
