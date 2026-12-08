== Fleet browser-daemon CDP probe, r11 fire 3 (2026-12-08 ~06:40Z) ==
Target-level verbs: Target.getTargets OK (19 targets), Target.createTarget OK (new targetId DC3E806F), Target.closeTarget OK.
Page.navigate (new target, url http://127.0.0.1:20310/?token=***): TIMEOUT after 20s.
Runtime.evaluate (same NEW target): TIMEOUT after 10s (2 attempts).
Runtime.evaluate (EXISTING about:blank tab BE944DD5): OK (1+1 -> 2).
Contrast vs fire 2 (today 10:38): fire 2's controls evaluated on NEW blank tabs; this fire the NEW-target evaluate times out while a PRE-EXISTING blank tab evaluates — wedge widened (trigger boundary changed). Loaded-page evaluate (foreign tab) also times out (10s).
Disposition: not a musterflow defect; fleet browser-daemon page-level CDP wedge, block count fire1 x2 / fire2 x3 / fire3 x3. Row-ready infra finding; recorded in entry + DuckBrain.
