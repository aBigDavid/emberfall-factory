# Emberfall Factory — Dark Factory Hackathon

A four-seat coding-agent factory (Planner / Builder / Checker / Reviewer)
running in BAND Desktop on OpenCode with a local `ollama/qwen3-coder:30b`
model, which built **Exposure** — a Go backend tracking fleet software
deployments, security advisories and daily patch exposure — in four stages.

Team: Emberfall Factory (solo, david wen / @aBigDavid).
**Watch the factory run (20s, real BAND screenshots): https://youtu.be/BsHGPNLj-vA**

## Where the evidence is (scoring map)

| Criterion | Evidence in this repo |
|---|---|
| Factory design | `FACTORY.md` + `mandates/` (4 seats, harness/model declared) |
| Exposure service | `stage-1/` … `stage-4/`, each buildable, Dockerfile + RUN.md |
| Agent teamwork | `room.json` (unedited full transcript) + `evidence/ROOM-LOG.md` |
| App quality | Stage-4 probe below: raw status codes + bodies, reproduced by operator |
Event: Starfield Labs × BAND Dark Factory Hackathon, deadline
2026-12-22 01:00 Beijing.

## Layout

- `FACTORY.md` — factory design, seats, protocol, evidence rules
- `mandates/` — four generic seat mandates (Harness + Model declared)
- `room.json` — unedited BAND console export of the full formal room
  transcript (downloaded by the account holder)
- `usage.json` — model usage / cost record
- `stage-1/` … `stage-4/` — one complete buildable service folder per stage,
  each with `Dockerfile` + `RUN.md`
- `stage-*-notes.md`, `stage-*-tasks.md` — Planner notes/tasks per stage
- `evidence/ROOM-LOG.md` — operator log of the formal run
- `presentation/` — slide deck (Markdown + HTML)
- `video/` — factory-run video (see `video/README.md`)

## Run a stage

```bash
cd stage-4
docker build -t exposure-service .
docker run -p 8080:8080 exposure-service
curl localhost:8080/health
```

Or without Docker: `go build -o exposure-service . && ./exposure-service`
(PORT env overrides 8080). See each stage's `RUN.md`.

## Stage evidence (operator-verified probes, raw status codes)

- **Stage 1** (2026-12-17): build exit 0, `GET /health` 200
  `{"status":"healthy"}`, Reviewer APPROVE.
- **Stage 2** (2026-12-17): Checker + Reviewer PASS, exe rebuilt;
  caveat: live endpoint status codes were not captured that evening.
- **Stage 3** (2026-12-18 13:47): health/dashboard/exposures/summary 200,
  exposures non-empty (DEP-1 × ADV-1, opened_day 10, fix_by 40),
  `as_of=9999` 422, unknown deployment 404.
- **Stage 4** (2026-12-18 21:50): full probe PASS — health 200,
  advisory/deployment 201, default exposures 200 non-empty
  (libx 1.5.0 / ADV-1 / opened_day 10 / fix_by 40 / accepted_until 40 /
  via DEP-1), acceptances 201, amendments 200 `amended_day:13`
  severity 85, exploited 200 `exploited_day:24`, withdrawal 200
  `withdrawn_day:31`, after-withdrawal exposures 200 `[]`,
  `?as_of=12&known=12` 200, `?known=12` 422, summary 200,
  unknown deployment 404, dashboard 200.

Assembly note: stage folders were cleaned for submission (binaries, backup
copies and duplicate test scripts removed — one stray `test_service.go`
with a second `main()` would have broken a clean stage-3 build).
Service code itself is the factory's, unedited.

## Honest limitations

- Seats frequently claimed PASS without evidence; every stage above was
  credited only on operator-reproduced build/probe output. The room log
  records the failures as well as the passes.
- `room.json` is the unedited BAND console export of the formal room,
  downloaded by the account holder; `evidence/ROOM-LOG.md` is the
  operator's contemporaneous log.
- In-memory state only; no persistence across restarts.
