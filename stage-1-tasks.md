# Stage 1 Implementation Tasks

## Core Service Requirements
1. Create HTTP service that implements all specified endpoints
2. Implement Dockerfile for containerization
3. Create RUN.md documentation for building and running the service
4. Implement state persistence across container restarts
5. Ensure service meets resource limits (2 vCPU, 3 GiB memory, 60s startup time)

## API Endpoints Implementation
1. Implement GET /health endpoint
2. Implement POST /_test/reset endpoint for testing
3. Implement POST /tokens endpoint for token management
4. Implement POST /releases endpoint for feed role
5. Implement POST /advisories endpoint for feed role
6. Implement POST /advisories/{advisory_id}/exploited endpoint for feed role
7. Implement GET /advisories/{advisory_id} endpoint for ops role
8. Implement POST /deployments/{deployment_id}/scans endpoint for scanner role
9. Implement GET /deployments/{deployment_id} endpoint for team and ops roles
10. Implement POST /deployments/{deployment_id}/changes endpoint for ops role
11. Implement GET /exposures endpoint for team and ops roles
12. Implement POST /plans endpoint for ops role

## Data Models and Validation
1. Implement version comparison logic (MAJOR.MINOR.PATCH format)
2. Implement day handling with stale time checking
3. Implement range validation (introduced/fixed version ranges)
4. Implement package name validation (regex pattern)
5. Implement ID validation (regex pattern)
6. Implement proper error responses with JSON structure

## Core Business Logic
1. Implement exposure tracking logic according to spec 1 rules
2. Implement plan generation following rules 3 and 4 from spec 1
3. Implement day-based window checking for deployments
4. Implement fix-by day calculation based on severity
5. Implement exposure closure and reopening logic
6. Implement token-based authorization system

## Testing and Compliance
1. Create test data structure for _test/reset endpoint
2. Implement comprehensive validation for all request bodies
3. Ensure proper HTTP status codes for all scenarios
4. Verify compliance with resource limits and timeouts
5. Test state persistence across restarts

## Documentation
1. Create RUN.md with build and run instructions
2. Document Dockerfile requirements
3. Provide API documentation for all endpoints
4. Document authorization requirements