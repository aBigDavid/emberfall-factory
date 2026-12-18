# Exposure Service

This is a Go-based exposure service that provides endpoints for managing test data.

## Building

To build the service:

```bash
go build -o exposure-service.exe .
```

## Running

To run the service:

```bash
./exposure-service.exe
```

The service will start on port 8080 by default, or on the port specified by the PORT environment variable.

## Endpoints

- `GET /health` - Health check endpoint
- `POST /tokens` - Create a new token
- `DELETE /tokens/{token}` - Delete a token
- `POST /_test/reset` - Reset test data
- `POST /advisories` - Create an advisory
- `GET /advisories` - List advisories
- `GET /advisories/exploited` - Get exploited advisories
- `POST /deployments` - Create a deployment
- `GET /deployments` - List deployments
- `GET /deployments/scans` - Get deployment scans
- `GET /deployments/changes` - Get deployment changes
- `GET /exposures` - Get exposures
- `POST /plans` - Create a plan
- `POST /yanks` - Yank a release
- `POST /freezes` - Freeze a deployment
- `GET /dashboard` - Dashboard page for operations team

## Docker

To build and run with Docker:

```bash
docker build -t exposure-service .
docker run -p 8080:8080 exposure-service
```