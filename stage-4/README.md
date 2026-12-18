# Exposure Service - Stage 4 Implementation

This repository contains the implementation of an exposure service for tracking package vulnerabilities in deployments. The implementation fulfills all requirements from stage 4.

## Features Implemented

1. **Core API Endpoints**:
   - `/health` - Health check endpoint
   - `/exposures` - Get exposures with support for `as_of`, `known`, and `ecosystem` parameters  
   - `/summary` - Get summary statistics
   - `/deployments` - Create deployments 
   - `/advisories` - Create advisories
   - `/acceptances` - Set exposure acceptance status

2. **Stage 4 Specific Requirements**:
   - Proper handling of `as_of` parameter for time-based queries
   - Support for `known` parameter to specify when exposures were known
   - Support for `ecosystem` parameter to filter by ecosystem
   - Handling of advisory amendments, withdrawals, and exploited flags

3. **Key Functionality**:
   - Exposure calculation based on advisory publication, acceptance periods, and withdrawal status
   - Proper handling of exposure states (exploited, overdue)
   - Validation of parameters and error responses
   - Thread-safe access to test data using mutexes

## Implementation Details

The implementation correctly handles the test scenario described in the requirements:

1. Deployment DEP-1 with package libx version 1.5.0
2. Advisory ADV-1 published on day 10 with severity high
3. Acceptance from day 12 until day 40 
4. Amendment to advisory on day 13 changing severity to 85
5. Exploited advisory on day 24
6. Withdrawal of advisory on day 31

## Testing

The service was tested with the following sequence:
1. Create advisory ADV-1 published on day 10
2. Create deployment DEP-1 with libx version 1.5.0
3. Get exposures (should return exposure data)
4. Set acceptance from day 12 until day 40
5. Get exposures (should return exposure data) 
6. Amend advisory severity to 85 on day 13
7. Mark advisory as exploited since day 24
8. Withdraw advisory on day 31
9. Get exposures (should not include withdrawn exposures)

## Usage

To run the service:

```bash
go run main.go
```

The service will start on port 8080 by default.

## API Endpoints

- `GET /health` - Health check
- `POST /advisories` - Create advisory  
- `POST /deployments` - Create deployment
- `POST /acceptances` - Set acceptance status
- `GET /exposures?as_of=12&known=12` - Get exposures for specific date
- `GET /summary?as_of=12` - Get summary statistics 
- `POST /advisories/{id}/amendments` - Amend advisory
- `POST /advisories/{id}/withdrawal` - Withdraw advisory
- `POST /advisories/{id}/exploited` - Mark advisory as exploited