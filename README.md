# Fidus - Bank Transfer Validation System (Go)

A Go-based PDF validation system for Angolan bank transfer proof documents.

## Features

- **6 Bank Validators**: BAI, BCI, BCGA, Banco BIC, Standard Bank Angola, MULTICAIXA Express
- **Single Binary**: No runtime dependencies
- **Cross-Platform**: Compile for Windows, macOS, Linux
- **Type-Safe**: Compile-time error checking
- **Fast**: Compiled performance
- **Observable**: Built-in OpenTelemetry traces and metrics logged to stdout

## Supported Banks

1. **BAI** - Banco BAI (API validation with CHAVE/PIN)
2. **BCI** - Banco de Comércio e Indústria (mPDF + encryption check)
3. **BCGA** - Banco Caixa Geral Angola (SWIFT BCGAAOLU + date matching)
4. **BIC** - Banco BIC (JasperReports/iText metadata validation)
5. **SBA** - Standard Bank de Angola (Lasernet metadata validation)
6. **MCX** - MULTICAIXA Express (digital signature validation)

## Installation

### Prerequisites

- Go 1.23 or higher
- `pdftotext` (from poppler-utils) - Optional but required for SBA validator
  - **macOS**: `brew install poppler`
  - **Ubuntu/Debian**: `sudo apt-get install poppler-utils`
  - **Alpine Linux**: `apk add poppler-utils`

### Quick Start with Makefile

The project includes a Makefile for easy building and testing:

```bash
# Build the binary
make build

# Run tests
make test

# Run CLI with a PDF
make run PDF=document.pdf

# Start HTTP server on port 8080
make server

# Start HTTP server on custom port
make server PORT=3000

# Build for all platforms (Linux, Windows, macOS)
make build-all

# Check system dependencies
make check-deps

# See all available commands
make help
```

### Manual Build

```bash
cd fidus
go mod download
go build -o proofs
```

### Cross-Compilation

Using Makefile:
```bash
make build-linux      # Linux (amd64)
make build-windows    # Windows (amd64)
make build-macos      # macOS (Intel + Apple Silicon)
make build-all        # All platforms
```

Using Go directly:
```bash
# For Windows
GOOS=windows GOARCH=amd64 go build -o proofs.exe

# For Linux
GOOS=linux GOARCH=amd64 go build -o proofs

# For macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o proofs

# For macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o proofs
```

## Usage

### CLI Mode

```bash
./fidus <pdf_file_path>
```

**Example:**

```bash
./fidus comprovativo_2025_02_21.pdf
```

**Output:**

```
--- Starting Validation for comprovativo_2025_02_21.pdf ---

Attempting BCI validation...
✗ BCI validation failed: Document does not appear to be from BCI

Attempting BCGA validation...
✓ BCGA validation successful!

======================================================================
VALIDATION SUCCESSFUL
======================================================================
Method: BCGA
IBAN: AO06005100006870184210177
Amount: 169311.09 Kz
Date: 2025-02-21
Operation Number: 109936246
======================================================================
```

### HTTP Microservice Mode

Start the HTTP server:

```bash
# Start on default port 8080
./fidus --server

# Start on custom port
./fidus --server --port 3000
```

#### Access Logging

The server logs all HTTP requests to stdout in the following format:

```
[timestamp] method path status_code duration response_size
```

Example output:
```
2025/11/09 22:26:09 🚀 Starting PDF Validation Microservice on http://0.0.0.0:8888
2025/11/09 22:26:09 📋 Endpoints:
2025/11/09 22:26:09    GET  /health     - Health check
2025/11/09 22:26:09    POST /validate   - Validate PDF (multipart/form-data)
2025/11/09 22:26:09    GET  /           - API documentation
[2025-11-09 22:26:15] GET /health 200 0ms 74b
[2025-11-09 22:26:27] POST /validate 200 0ms 170b
[2025-11-09 22:26:33] POST /validate 400 0ms 107b
```

This access log is **separate from OpenTelemetry telemetry data**, which is written to `telemetry.log`. The access log provides a quick overview of all requests, while telemetry provides detailed traces and metrics.

## HTTP API Documentation

### Base URL
```
http://localhost:8080
```

### Endpoints

#### 1. Health Check
```
GET /health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "PDF Validation Service",
  "version": "1.0.0"
}
```

#### 2. Validate PDF
```
POST /validate
Content-Type: multipart/form-data
```

**Request:**
- Field name: `file`
- File type: PDF
- Max size: 32 MB

**Success Response:**
```json
{
  "success": true,
  "result": {
    "validated": true,
    "method": "bic",
    "data": {
      "iban": "AO06000400000852463410109",
      "amount": 778691,
      "date": "2025-10-14",
      "operation_number": "671403381"
    }
  }
}
```

**Failure Response:**
```json
{
  "success": false,
  "result": {
    "validated": false,
    "method": "none",
    "error": "All validation methods failed"
  }
}
```

**Error Response:**
```json
{
  "success": false,
  "error": "File must be a PDF (got: .txt)"
}
```

#### 3. API Documentation
```
GET /
```

Returns complete API documentation in JSON format.

### API Examples

**Using cURL:**

```bash
# Health check
curl http://localhost:8080/health

# Validate a PDF
curl -F "file=@document.pdf" http://localhost:8080/validate

# Pretty print JSON response
curl -F "file=@document.pdf" http://localhost:8080/validate | jq
```

**Using Python:**

```python
import requests

# Validate PDF
with open('document.pdf', 'rb') as f:
    response = requests.post(
        'http://localhost:8080/validate',
        files={'file': f}
    )

result = response.json()
if result['success']:
    data = result['result']['data']
    print(f"IBAN: {data['iban']}")
    print(f"Amount: {data['amount']}")
    print(f"Date: {data['date']}")
else:
    print(f"Validation failed: {result.get('error')}")
```

**Using JavaScript/Node.js:**

```javascript
const FormData = require('form-data');
const fs = require('fs');
const axios = require('axios');

const form = new FormData();
form.append('file', fs.createReadStream('document.pdf'));

axios.post('http://localhost:8080/validate', form, {
  headers: form.getHeaders()
})
.then(response => {
  if (response.data.success) {
    const data = response.data.result.data;
    console.log(`IBAN: ${data.iban}`);
    console.log(`Amount: ${data.amount}`);
    console.log(`Date: ${data.date}`);
  } else {
    console.log(`Validation failed: ${response.data.error}`);
  }
})
.catch(error => console.error(error));
```

## Project Structure

```
fidus/
├── main.go              # Entry point and CLI
├── server.go            # HTTP microservice
├── go.mod               # Go module definition
├── go.sum               # Dependencies checksums
├── Makefile             # Build automation
├── Dockerfile           # Docker configuration
├── README.md            # This file
├── models/
│   └── validation.go    # Data structures
├── telemetry/
│   └── telemetry.go    # OpenTelemetry setup (traces & metrics)
├── utils/
│   ├── pdf.go          # PDF utilities
│   ├── dates.go        # Date parsing
│   └── amounts.go      # Amount parsing
└── validators/
    ├── validator.go     # Validator interface
    ├── bai.go          # BAI validator
    ├── bci.go          # BCI validator
    ├── bcga.go         # BCGA validator
    ├── bic.go          # Banco BIC validator
    ├── sba.go          # Standard Bank validator
    └── mcx.go          # MULTICAIXA validator
```

## Validation Flow

1. **BCI**: Validates mPDF producer, encryption, and "BCI" text
2. **BCGA**: Validates Banco Caixa Geral Angola fidus by checking mPDF metadata, encryption, SWIFT code BCGAAOLU, and date matching
3. **BIC**: Validates JasperReports/iText metadata
4. **SBA**: Validates Lasernet metadata
5. **MCX**: Validates MULTICAIXA Express documents
6. **BAI**: Checks for CHAVE/PIN and validates via API (last due to network call)

The system tries each validator in order and returns on the first successful match. BAI is tried last because it requires a network request to the bank's API.

## Return Format

All validators return the same JSON structure:

```json
{
  "validated": true,
  "method": "bcga",
  "data": {
    "iban": "AO06005100006870184210177",
    "amount": 169311.09,
    "date": "2025-02-21",
    "operation_number": "109936246"
  }
}
```

## Dependencies

### Go Libraries
- `github.com/ledongthuc/pdf` – Primary PDF text extraction (fast, works with most PDFs)
- `go.opentelemetry.io/otel` (SDK + stdout exporters) – Distributed tracing and metrics
- `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` – HTTP server/client instrumentation

### System Dependencies (Optional)
- `pdftotext` (from poppler-utils) – Fallback PDF text extraction for Lasernet PDFs (SBA validator)
  - **macOS**: `brew install poppler`
  - **Ubuntu/Debian**: `sudo apt-get install poppler-utils`
  - **Alpine Linux**: `apk add poppler-utils`

**Note**: The application will work without `pdftotext`, but SBA (Standard Bank Angola) PDFs will fail validation. All other validators (BAI, BCI, BCGA, BIC, MCX) work without it.

## Observability

OpenTelemetry is configured on startup for both CLI and HTTP modes:

- **Exporters**: JSON trace & metric exporters with **3-space indentation** for readability. No collector required; forward logs if you want centralized storage later.
- **Tracing coverage**: every HTTP handler is wrapped with `otelhttp`, the validation pipeline emits spans per validator, and outbound BAI API calls use an instrumented HTTP client for dependency spans.
- **Metrics** (emitted every 10s):
  - `proofs.http.requests` counter – total requests, tagged with method/route/status/success.
  - `proofs.validation.latency.seconds` histogram – end-to-end request latency.
  - `proofs.validation.duration.seconds` histogram – time spent inside the validation pipeline (CLI and HTTP).
- **Log destination**: traces/metrics are appended as JSON to `telemetry.log` in the working directory. Override via `FIDUS_TELEMETRY_LOG=/path/to/file ./fidus …`.

Inside Docker/systemd, make sure the chosen log path is writable and either bind-mount or tail the file (e.g., `/home/proofs/telemetry.log`) so your log shipper can pick it up.

## Performance

Compiled Go binaries are significantly faster than Python:
- **Startup**: Instant (no interpreter loading)
- **Execution**: 5-10x faster for PDF processing
- **Memory**: Lower memory footprint

## Distribution

Simply distribute the single binary file. No need for:
- Python interpreter
- pip packages
- Virtual environments
- Dependency management

Users can just download and run the executable.

## Deployment

### Docker Deployment

#### Local Development

Build and run locally:

```bash
# Build for local testing
make docker-build

# Run container
make docker-run
# or
docker run -p 8080:8080 fidus:latest
```

#### Production Docker Registry

The project is configured to push to Docker Hub at `zafircoao/fidus`.

**Prerequisites:**
- Docker Hub account
- Login to Docker Hub: `docker login` (required for pushing images)

**Versioning:**

The Docker image version is automatically determined from git tags:
```bash
# Check current version
git describe --tags --abbrev=0

# Create a new release version
git tag v1.0.0
git push origin v1.0.0
```

If no git tag exists, the version defaults to `latest`.

**Build and push to registry:**

```bash
# Login to Docker Hub first
docker login

# Complete release (build + push)
make docker-release

# Or step by step:
make docker-build-prod     # Build with version tags
make docker-push          # Push to registry
```

**Note:** The `docker-push` and `docker-release` commands will fail if you are not logged in to Docker Hub.

This creates two tags:
- `zafircoao/fidus:<git-tag>` (e.g., `v1.0.0` - version from git tag)
- `zafircoao/fidus:latest` (latest tag)

**Pull and run from registry:**

```bash
docker pull zafircoao/fidus:v1.0.0
docker run -p 8080:8080 zafircoao/fidus:v1.0.0
```

**Note**: The Docker image includes all runtime dependencies (ca-certificates for BAI, poppler-utils for SBA).

### Production Deployment

**Using systemd (Linux):**

Create `/etc/systemd/system/fidus-validator.service`:

```ini
[Unit]
Description=PDF Validation Microservice
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/proofs
ExecStart=/opt/proofs/proofs --server --port 8080
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl enable fidus-validator
sudo systemctl start fidus-validator
sudo systemctl status fidus-validator
```

**Behind Nginx (reverse proxy):**

```nginx
server {
    listen 80;
    server_name api.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Increase timeout for BAI API calls
        proxy_read_timeout 30s;

        # Increase max upload size for PDFs
        client_max_body_size 32M;
    }
}
```

### Kubernetes Deployment

Kubernetes manifests are provided in the `k8s/` directory for **internal cluster use only** (ClusterIP service).

The deployment is configured for the `vetify` namespace.

**Quick deployment:**

```bash
# Create namespace (if not exists)
kubectl create namespace vetify

# Deploy application (deployment + service)
kubectl apply -f k8s/deployment.yaml

# Verify deployment
kubectl get pods -n vetify -l app=fidus
kubectl get svc -n vetify fidus

# Access within cluster at:
# http://fidus.vetify.svc.cluster.local:8080

# Port-forward for local testing
kubectl port-forward -n vetify service/fidus 8080:8080

# Test
curl http://localhost:8080/health
```

**Configuration:**

The deployment includes:
- **Namespace**: `vetify`
- **3 replicas** for high availability
- **Image**: `zafircoao/fidus:latest` (port 8080)
- **Health checks** (liveness & readiness probes)
- **Resource limits**: 128Mi-512Mi memory, 100m-500m CPU
- **Telemetry logs**: Mounted to `/var/log/fidus/`

**Scaling:**

```bash
# Scale to 5 replicas
kubectl scale deployment fidus -n vetify --replicas=5

# Check status
kubectl get pods -n vetify -l app=fidus
```

For detailed Kubernetes deployment instructions, see [`k8s/README.md`](k8s/README.md).

## License

Same as the Python version of this project.

## Comparison with Python Version

### Advantages
- ✅ Single binary distribution
- ✅ Faster execution
- ✅ Type safety
- ✅ Cross-platform compilation
- ✅ No runtime dependencies

### Trade-offs
- ⚠️ PDF libraries less mature than Python's
- ⚠️ More verbose error handling
- ⚠️ Requires compilation step

## PDF Text Extraction

The application uses a **two-tier extraction strategy**:

1. **Primary**: `github.com/ledongthuc/pdf` - Fast, pure Go library (works with most PDFs)
2. **Fallback**: `pdftotext` command - Handles complex PDFs like Lasernet (SBA validator)

If the primary library returns empty text, the system automatically falls back to `pdftotext`. This ensures compatibility with all supported banks:

| Bank | Primary Works | Needs Fallback |
|------|---------------|----------------|
| BAI  | ✅ | No |
| BCI  | ✅ | No |
| BCGA | ✅ | No |
| BIC  | ✅ | No |
| MCX  | ✅ | No |
| SBA  | ❌ | **Yes** (Lasernet PDFs) |
