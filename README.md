# Proofs - Bank Transfer Validation System (Go)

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

### Build

```bash
cd proofs-go
go mod download
go build -o proofs
```

### Cross-Compilation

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
./proofs <pdf_file_path>
```

**Example:**

```bash
./proofs comprovativo_2025_02_21.pdf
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
./proofs --server

# Start on custom port
./proofs --server --port 3000
```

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
proofs-go/
├── main.go              # Entry point and CLI
├── server.go            # HTTP microservice
├── go.mod               # Go module definition
├── go.sum               # Dependencies checksums
├── Dockerfile           # Docker configuration
├── README.md            # This file
├── models/
│   └── validation.go    # Data structures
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
2. **BCGA**: Validates Banco Caixa Geral Angola proofs by checking mPDF metadata, encryption, SWIFT code BCGAAOLU, and date matching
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

- `github.com/ledongthuc/pdf` – PDF text extraction (text, metadata, encryption checks)
- `go.opentelemetry.io/otel` (SDK + stdout exporters) – tracing and metrics
- `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` – HTTP server/client instrumentation

## Observability

OpenTelemetry is configured on startup for both CLI and HTTP modes:

- **Exporters**: stdout trace & metric exporters (pretty-printed JSON). No collector required; forward logs if you want centralized storage later.
- **Tracing coverage**: every HTTP handler is wrapped with `otelhttp`, the validation pipeline emits spans per validator, and outbound BAI API calls use an instrumented HTTP client for dependency spans.
- **Metrics** (emitted every 10s):
  - `proofs.http.requests` counter – total requests, tagged with method/route/status/success.
  - `proofs.validation.latency.seconds` histogram – end-to-end request latency.
  - `proofs.validation.duration.seconds` histogram – time spent inside the validation pipeline (CLI and HTTP).

When running under Docker/systemd, these telemetry logs appear in the service stdout stream automatically.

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

Create a `Dockerfile`:

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o proofs

FROM alpine:latest
RUN apk --no-cache add ca-certificates
RUN addgroup -S proofs && adduser -S -G proofs proofs
WORKDIR /home/proofs
COPY --from=builder /app/proofs ./proofs
RUN chown proofs:proofs ./proofs
USER proofs
EXPOSE 8080
CMD ["./proofs", "--server", "--port", "8080"]
```

Build and run:

```bash
docker build -t proofs-validator .
docker run -p 8080:8080 proofs-validator
```

### Production Deployment

**Using systemd (Linux):**

Create `/etc/systemd/system/proofs-validator.service`:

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
sudo systemctl enable proofs-validator
sudo systemctl start proofs-validator
sudo systemctl status proofs-validator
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

## Known Limitations

### SBA (Standard Bank Angola) PDFs
The current Go implementation has a limitation with SBA PDFs created by Lasernet PDF Engine. The `github.com/ledongthuc/pdf` library cannot extract text from these specific PDFs (returns empty text).

**Workaround options:**
1. Use the Python version for SBA PDFs
2. Pre-process SBA PDFs with a tool like `pdftotext`
3. Future: Add pdfcpu or another library for text extraction fallback

This affects only SBA validator. All other validators (BAI, BCI, BCGA, BIC, MCX) work correctly.
