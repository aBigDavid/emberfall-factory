# Stage 4 Tasks

## Task 1: Copy stage-3 to stage-4, build verify
Copy the stage-3 implementation to stage-4 directory and ensure it builds successfully.

## Task 2: Add advisory amendment and withdrawal endpoints
Implement POST /advisories/{advisory_id}/amendments endpoint that supports:
- Day and ranges/severity updates
- Idempotency-Key header support
- Proper error handling for withdrawn advisories

## Task 3: Add exploit notification endpoint
Implement POST /advisories/{advisory_id}/exploited endpoint that supports:
- "since" parameter indicating when exploitation started
- Validation for proper day ranges
- Setting advisory's exploited_day field

## Task 4: Support late scans
Implement support for late scans (up to 14 days older than highest accepted day):
- Reject scans with day lower than 14 less than highest accepted day
- Update deployment state based on scan order
- Track last_scan_day for each deployment

## Task 5: Add "known" parameter support
Extend GET /exposures and GET /summary endpoints to accept 'known' parameter:
- Validate proper parameter combinations
- Return exposures as service knew them at end of specified day
- Consider only requests accepted before first request with day > known

## Task 6: Implement acceptance endpoint
Implement POST /acceptances endpoint that supports:
- "until" parameter indicating risk acceptance period
- Idempotent behavior
- Proper validation for deployments and advisories
- Update exposure records with 'accepted_until' field

## Task 7: Handle upgrade failures
Implement logic to handle deployments that fail to upgrade properly:
- Deployment continues running what it ran before
- Scanner reports change only when there is one

## Task 8: Import compatibility with stage-3 exports
Ensure POST /_test/import can handle stage-3 export documents:
- No amendments or withdrawals in import
- No acceptances in import
- Quarter continues from where export left off
- Reject scans dated before highest day in document

## Task 9: Update documentation
Update Dockerfile and RUN.md documentation to reflect the new functionality and requirements.

## Task 10: Test and verify all features
Thoroughly test all new features and ensure backward compatibility with stage-3 functionality.