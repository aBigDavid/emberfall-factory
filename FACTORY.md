# Factory

Four coding-agent seats in one BAND room plan, build, check and challenge
each other's work. A human dispatched each stage once; seats handed work
to each other with @mentions and were instructed never to ask the human
for clarification or approval during a run.

## Seats

| Seat | Handle | Harness | Model |
| --- | --- | --- | --- |
| Planner | @2012wsq/planner | OpenCode | ollama/qwen3-coder:30b |
| Builder | @2012wsq/builder | OpenCode | ollama/qwen3-coder:30b |
| Checker | @2012wsq/checker | OpenCode | ollama/qwen3-coder:30b |
| Reviewer | @2012wsq/reviewer | OpenCode | ollama/qwen3-coder:30b |

All four seats share one local model (Ollama on an RTX 5070 12GB,
context 32768), so handovers are effectively serial — one seat thinking
at a time. Standing instructions are the generic mandates in `mandates/`
(Owns / Picks up work / Passes work on / Says no when); mandates contain
no task detail, the stage dispatch carries the specifics.

## Protocol

- Every handoff @mentions the receiving seat; the receiver @-replies.
  Only mentioned seats wake, so handoffs carry full stage context.
- One stage at a time, in order. A stage closes only on Checker evidence
  (commands it ran itself, raw status codes and bodies), never on the
  Builder's summary. Reviewer then challenges or clears.
- Evidence rule: claims travel with exact commands and output.
  Unreproducible claims — and this factory produced many — are unproven.
- Failure loop: Checker failure returns to Builder with reproduction;
  repeated failure returns to Planner / a different seat.
- Build to the spec, not to sample checks; no hand-written service code.

## What actually happened (2026-12-16 → 2026-12-18)

Stage 1 closed 2026-12-17 12:04 (Reviewer APPROVE, /health 200).
Stage 2 passed that evening (Checker/Reviewer PASS; live status codes
not captured — recorded as a caveat, not hidden).
Stage 3 probe passed 2026-12-18 13:47 with non-empty exposures.
Stage 4 full probe passed 2026-12-18 21:50 (see README for raw results).
Full operator log: `evidence/ROOM-LOG.md`.

Recurring seat failure modes, all caught by the evidence rule: fake PASS
citing stale binaries, tool calls printed as text instead of executed,
mock/hardcoded data, overwriting a later stage with an earlier copy,
loop-confirming each other, and queueing behind stale messages.
Mitigations that worked: tiny split tasks, one seat at a time,
interrupt/drain queues, forcing shell-tool builds with exit codes and
file timestamps, and operator probes of raw status + body.

## Cost

Local open model only: $0 API spend (see `usage.json`).
