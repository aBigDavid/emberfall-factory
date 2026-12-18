# Stage 2 Notes - Exposure Service

## Overview
Stage 2 builds upon stage 1 by adding support for multiple ecosystems. Packages now belong to ecosystems (plain, wren, heron, or crane) and all API endpoints must handle ecosystem information properly.

## Key Requirements from Stage 1 (Continued)
- All existing API endpoints must continue to work
- HTTP service with Dockerfile and RUN.md
- Service should be built and started with: `docker build -t exposure . && docker run -p 8080:8080 exposure`
- State persistence across container restarts
- Resource limits (2 vCPU, 3 GiB memory, 60s startup time)

## Stage 2 Specific Requirements

### Ecosystem Support
- Every package belongs to an ecosystem: `plain`, `wren`, `heron` or `crane`
- A package is its ecosystem and name together (e.g., `libz` in `wren` and `libz` in `crane` are two packages)
- All records that name a package carry their ecosystem beside it
- A release, advisory, or scan's `packages` may carry `"ecosystem"` field
- Without ecosystem field, the package is in `plain`
- Any other ecosystem value results in `422 validation_failed`

### API Endpoint Changes
- `GET /exposures` takes one more optional query parameter, `ecosystem`: only the exposures of packages in that ecosystem
- Any other ecosystem value results in `422 validation_failed`
- Deployment's `packages` are ordered by ecosystem name, then package name (string comparison)

### Data Structure Changes
- All API endpoints must properly handle ecosystem information in requests and responses
- Package references now include ecosystem information
- State management must track packages across multiple ecosystems

### Version Handling by Ecosystem
- Each ecosystem has its own version text and order (plain, wren, heron, crane)
- Version validation depends on ecosystem:
  - plain: MAJOR.MINOR.PATCH format
  - wren: MAJOR.MINOR.PATCH with optional pre-release and build metadata
  - heron: optional epoch with release and suffix 
  - crane: optional epoch with upstream part and optional revision
- Text that is not a version of the package's ecosystem, or longer than 64 characters, is `422 validation_failed`
- Two versions are "the same version" when neither is older than the other
- Records keep a version as the request that gave it wrote it

### Plan Handling by Ecosystem
- In a plan, upgrades of one `wren`, `heron` or `crane` package to the same version take one slot together, on however many deployments
- Each upgrade of a `plain` package takes a slot of its own
- Rules 3 and 4 of §1 count slots, not upgrades

### Yanked Releases
- Feed can yank a release using POST /yanks endpoint
- Yank format: {"ecosystem": "heron", "package": "libz", "version": "2.0.0", "day": 9}
- ecosystem is optional, as for a release
- Version must be a released version, and the answer names that release as it was released
- A version that has not been released is `409 unknown_release`
- A release already yanked is `409 already_yanked`
- From the yank on, no plan upgrades to the yanked release (rule 3 of §1 allows only released versions that are not yanked)
- A scan may still report a yanked release

### Freezes
- Team or ops can freeze deployments using POST /freezes endpoint
- Freeze format: {"deployment_id": "d1", "from": 12, "until": 15, "day": 10}
- from is a day, at least day; until is a day, at least from
- An unknown deployment, or another team's to a team, is `404 not_found`
- A deployment is frozen on every day from `from` to `until` of each of its freezes
- On a day it is frozen, a plan has no upgrade of it, whatever its windows (rule 3 of §1)

### Implementation Requirements
- Build with: `D:\gotools2\go\bin\go.exe build -o exposure-service.exe .`
- Service must serve `/health` with 200 status
- All existing functionality from stage 1 must be preserved
- New ecosystem functionality must be implemented according to spec