# Stage 3 Notes

## Requirements

1. A release may carry "requires": a list of up to 10 requirements, each naming another package of the same ecosystem and a range of its versions:
   ```json
   {"ecosystem": "wren", "package": "app", "version": "2.1.0", "day": 3,
    "requires": [{"package": "libz", "range": {"introduced": "1.2.0", "fixed": "2.0.0"}}]}
   ```

2. A release without `requires` requires nothing. Ranges are as in §3, in the ecosystem's order ("Versions"). A requirement names a package other than the release's own, at most once per release. The package it names need not have a release yet. The release record always shows `requires`, `[]` when there is none.

3. A package **requires** another on a deployment when the release of the version the deployment runs lists it. The requirement **holds** when the deployment runs the required package at a version inside the requirement's range.

## Top-level packages

1. A package a deployment runs is **top-level** when no other package the deployment runs requires it.
2. Every exposure gains `via`: the top-level packages from which the exposure's package can be reached by following requirements between packages the deployment runs, including the package itself when it is top-level.
3. Example:
   ```json
   {"deployment_id": "d1", "advisory_id": "A1", "ecosystem": "wren", "package": "libz",
    "version": "1.4.0", "via": ["api", "worker"], ...}
   ```

## Plans

1. Rule 3 of §1 gains a third sentence, and rule 4 is replaced:
   - 3. … After a deployment's upgrades in a plan are carried out together, every requirement of an upgraded package holds, and so does every requirement on an upgraded package.
   - 4. A plan's upgrades take fewer than `slots` slots only when no set of upgrades of one deployment, which rule 3 allows to be added to the plan together, would close an open exposure.

2. A deployment's upgrades on one day are carried out at the same time.

3. Example scenario with deployments running `libz`, `api` and `worker` at `1.0.0`:
   - Both clients require `libz` below `1.1.0`, and an advisory covers `libz` below `1.1.0`
   - The released `api 2.0.0` requires `libz` at `1.1.0` or newer
   - The released `worker 2.0.0` requires `libz` from `1.1.0` up to, but excluding, `2.0.0`
   - When the deployment has a window and three slots are available, moving both clients to `2.0.0` and `libz` to `1.1.0` together closes the exposure
   - So rule 4 requires a plan that takes fewer than three slots to close it

## Reading the past

1. `GET /exposures` and `GET /summary` accept an `as_of` query parameter: a day, an integer from 0 to the highest accepted `day`. Anything else is `422 validation_failed`, checked after `limit` and `after`.

2. With `as_of`, the response shows the fleet as it stood at the end of that day, after every request whose `day` was at most `as_of`, and nothing later:
   - The exposures are those open at the end of that day, with the `version` and `via` they had then. `exploited` is whether the advisory's `exploited_day` is at most `as_of`, and `overdue` whether `as_of` is greater than `fix_by`.
   - The summary's `day` is `as_of`, and its counts and `risk` are worked out from those exposures with weights on that day (§11).

3. Every other query parameter of `GET /exposures` applies as without `as_of`.

4. `GET /deployments/{deployment_id}` accepts `as_of` too, with the same rule, and shows the deployment as it stood at the end of that day: the criticality and windows it had then, what its latest scan up to that day reported, and that scan's `day` as `last_scan_day` (`null` when there was none).

## Upgrades

1. `POST /_test/import` also accepts a document exported by the stage-2 service. Its releases require nothing, every package keeps its ecosystem, and the quarter continues from where the export left it.

2. A response completed before the export is repeated exactly as it was.

3. After such an import, `as_of` must also be at least the highest `day` the document records; earlier is `422 validation_failed`.

## A starting policy

1. The policy of §14 applies, with one change: an upgrade is added only when rule 3 allows it to be added to the plan; the version it moves to is the oldest that closes the exposure and that rule 3 allows.

2. An exposure that no such version closes is passed over.

3. When a walk adds an upgrade, walk the list again.

4. When a walk adds nothing, take the first exposure on the list that a set of upgrades of its deployment, which rule 3 allows to be added to the plan together, would close; add such a set with the fewest upgrades and walk again.

5. Stop when there is none.