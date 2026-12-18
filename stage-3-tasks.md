# Stage 3 Tasks

## Task 1: Copy stage-2 to stage-3, build verify
Copy the stage-2 implementation to stage-3 directory and ensure it builds successfully.

## Task 2: Add requires field on releases
Implement support for the "requires" field on release records as specified in spec3-1.md.

## Task 3: Update plan rules 3/4
Modify the planning algorithm to implement the updated rule 3 and replaced rule 4 from spec3-2.md.

## Task 4: Add as_of on exposures/summary/deployment
Implement the "as_of" query parameter support for GET /exposures, GET /summary, and GET /deployments/{deployment_id} endpoints as specified in spec3-3.md.

## Task 5: Stage-2 import compatibility
Ensure that the POST /_test/import endpoint can handle stage-2 export documents and maintain compatibility.

## Task 6: Policy change implementation
Implement the updated policy from spec3-4.md, which changes how upgrades are added to plans.

## Task 7: Dockerfile+RUN.md update
Update the Dockerfile and RUN.md documentation to reflect the new functionality and requirements.

## Task 8: Test and verify all features
Thoroughly test all new features and ensure backward compatibility with stage-2 functionality.