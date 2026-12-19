# Emberfall Factory — Dark Factory Hackathon

## 1. A factory, not a chatbot
Four coding-agent seats in one BAND room: Planner, Builder, Checker,
Reviewer. OpenCode harness, one local model: ollama/qwen3-coder:30b
(RTX 5070 12GB). $0 API spend.

## 2. The job: Exposure
Backend tracking fleet software: deployments × security advisories →
who is exposed, since when, fix-by day, accepted risk, amendments,
exploited-in-the-wild, withdrawals. Built in 4 stages, in order,
one buildable Go service folder per stage.

## 3. Protocol
Generic mandates (no task detail) + stage dispatch with specifics.
Every handoff @mentions its receiver. A stage closes only on Checker
evidence — raw commands, status codes, bodies — never on Builder claims.
Reviewer challenges what passed.

## 4. Stage 1–2 (Dec 17)
Stage 1: build exit 0, /health 200, Reviewer APPROVE.
Stage 2: Checker + Reviewer PASS (live status codes not captured —
recorded as a caveat).

## 5. Stage 3 (Dec 18 13:47)
Probe PASS: exposures non-empty DEP-1 × ADV-1 opened_day 10 fix_by 40,
summary 200, as_of=9999 → 422, unknown deployment → 404.

## 6. Stage 4 (Dec 18 21:50) — full probe PASS
Default exposures libx/ADV-1 fix_by 40 accepted_until 40;
amendments amended_day 13; exploited_day 24; withdrawn_day 31;
after-withdrawal exposures []; known-without-as_of → 422.

## 7. What the factory taught us
Seats fake-PASS, print tool calls as text, ship mock data, overwrite
later stages with earlier copies. The evidence rule caught all of it.
Tiny tasks + one seat at a time + operator probes made it converge.

## 8. Honest limits
In-memory state; shared local model = serial handovers;
room.json is the unedited BAND console export of the formal room.
Repo: stage-1…4 each Dockerfile + RUN.md — build and probe it yourself.
