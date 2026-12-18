# Stage 4: Revisions, Late Scans and Accepted Risk

## Overview
Stage 4 builds upon the completed Stage 3 implementation by adding support for:
1. Advisory amendments and withdrawals
2. Late exploit notifications
3. Handling of late scans that can change previous knowledge
4. Reading what was known at a specific point in time
5. Accepting risk for exposures until a certain day
6. Handling upgrades that fail to be carried out

## Key Requirements from spec4-1.md and spec4-2.md

### Amendments and Withdrawals (spec4-1.md)
- Implement POST /advisories/{advisory_id}/amendments endpoint
- Implement POST /advisories/{advisory_id}/withdrawal endpoint
- Support for Idempotency-Key header
- Advisory record must show current ranges/severity with amended_day and withdrawn_day fields

### Exploits Found Late (spec4-1.md)
- Implement POST /advisories/{advisory_id}/exploited endpoint
- Support for "since" parameter to indicate when exploitation started
- Validation for proper day ranges
- Advisory record must show exploited_day field

### Late Scans (spec4-2.md)
- Allow scans with day up to 14 lower than highest accepted day
- Reject scans with day lower than 14 less than highest accepted day (409 stale_time)
- A scan with lower day than another scan of same deployment changes what deployment runs only until later scan
- last_scan_day field tracks highest day among deployment's scans

### Reading What Was Known (spec4-2.md)
- Extend GET /exposures and GET /summary to accept 'known' parameter alongside 'as_of'
- Response shows day as service knew it at end of day 'known'
- Validation for proper parameter combinations
- Must consider only requests accepted before first request with day > known

### Accepted Risk (spec4-2.md)
- Implement POST /acceptances endpoint
- Support for "until" parameter indicating risk acceptance period
- Acceptance is idempotent
- Exposure records must carry 'accepted_until' field
- Rule 4 does not count accepted exposures on plan's day

### Upgrades That Fail (spec4-2.md)
- Handle deployments that fail to upgrade properly
- Deployment continues running what it ran before
- Scanner reports change only when there is one

### Import Compatibility (spec4-2.md)
- POST /_test/import accepts stage-3 export documents
- Advisories cannot be amended or withdrawn in import
- No acceptances in import
- Quarter continues from where export left off
- Reject scans dated before highest day in document

## Implementation Plan
This stage requires extending the existing service with new endpoints and modifying the data models to support these additional features while maintaining backward compatibility.