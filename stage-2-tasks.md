# Stage 2 Builder Tasks

## Task 1: Implement Ecosystem Support
- Add support for multiple ecosystems (plain, wren, heron, crane) in all API endpoints
- Update package handling to include ecosystem information
- Implement ecosystem validation with appropriate error responses

## Task 2: Implement Version Handling by Ecosystem
- Add version parsing and comparison logic for each ecosystem type
- Implement validation rules specific to each ecosystem (plain, wren, heron, crane)
- Ensure version consistency throughout the service

## Task 3: Update Plan Slot Counting Logic
- Modify plan upgrade slot counting to handle different ecosystems properly
- Implement logic where upgrades of same package/version across multiple deployments take one slot for wren/heron/crane packages
- Ensure plain packages still take individual slots

## Task 4: Implement Yank Functionality
- Add POST /yanks endpoint for feed to yank releases
- Implement validation for yanked releases (unknown_release, already_yanked)
- Ensure yanked releases cannot be upgraded to in plans

## Task 5: Implement Freeze Functionality
- Add POST /freezes endpoint for teams/ops to freeze deployments
- Implement freeze validation and enforcement
- Ensure frozen deployments have no upgrades in plans

## Task 6: Update Dashboard Endpoint
- Add GET /dashboard endpoint for operations team
- Implement server-side rendering of dashboard page
- Add required data-testid attributes as specified
- Implement token validation for ops team access
- Implement exposure filtering by ecosystem

## Task 7: Update Test Import Functionality
- Modify POST /_test/import to handle stage-1 exports
- Ensure packages are treated as 'plain' in imports
- Maintain quarter continuation from export

## Task 8: Implement Starting Policy Logic
- Apply the starting policy for plan generation
- Handle version selection based on ecosystem ordering
- Ensure no frozen deployments or yanked releases in plans
- Implement proper upgrade selection logic for exposures