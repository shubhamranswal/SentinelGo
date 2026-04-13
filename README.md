# SentinelGo

**SentinelGo** is a lightweight **policy enforcement and audit engine** written in Go. It evaluates whether an action is **allowed or denied** based on predefined policies and records every decision in a **tamper-evident, hash-chained audit log**.

![Go Version](https://img.shields.io/badge/Go-1.22-blue) ![License](https://img.shields.io/badge/License-MIT-green) ![Security](https://img.shields.io/badge/Audit-Tamper--Evident-orange) <img src="https://komarev.com/ghpvc/?username=shubhamranswal&color=00000000&label=" width="1" height="1" />

Designed with a **security-first mindset**, SentinelGo emphasizes clarity, correctness, and defensibility while keeping the scope intentionally minimal.

---

## Features

* **Role-Based Access Control (RBAC)** using JSON-defined policies
* **Policy Evaluation API**: `role + action → ALLOW / DENY`
* **Tamper-Evident Audit Logs** with SHA-256 hash chaining
* **Restricted Audit Access** for `admin` and `auditor` roles
* **Concurrency-Safe** using Go primitives
* **Seed Roles** for quick experimentation
* **Standard Library Only** – no external dependencies
* **Audit Integrity Verification Endpoint**

---

## Architecture

```
HTTP Request
      │
      ▼
Policy Engine (RBAC)
      │
      ▼
Decision (ALLOW / DENY)
      │
      ▼
Tamper-Evident Audit Logger
```

### Components

| Component         | Description                               |
| ----------------- | ----------------------------------------- |
| **Policy Store**  | Loads and manages RBAC policies from JSON |
| **Policy Engine** | Evaluates role-action permissions         |
| **Audit Logger**  | Records append-only, hash-chained logs    |
| **HTTP API**      | Exposes evaluation and audit endpoints    |

---

## Project Structure

```
SentinelGo/
├── cmd/
│   └── sentinelgo/
│       └── main.go
├── internal/
│   ├── api/        # HTTP handlers
│   ├── audit/      # Hash-chained audit logger
│   ├── engine/     # RBAC evaluation logic
│   └── policy/     # Policy loading and storage
├── policy.json     # Seed policy with example roles
├── go.mod
├── LICENSE
└── README.md
```

---

## Policy Format

Policies are defined using a simple JSON structure.

```json
{
  "roles": {
    "admin": {
      "actions": ["read", "write", "delete", "audit"]
    },
    "auditor": {
      "actions": ["audit"]
    },
    "user": {
      "actions": ["read"],
      "rate_limit": {
        "requests": 5,
        "per_seconds": 60
      }
    },
    "guest": {
      "actions": []
    }
  }
}
```

### Seed Roles

| Role        | Permissions                | Description                            |
| ----------- | -------------------------- | -------------------------------------- |
| **admin**   | read, write, delete, audit | Full system access                     |
| **auditor** | audit                      | Read-only access to audit logs         |
| **user**    | read                       | Standard user with optional rate limit |
| **guest**   | none                       | Demonstrates denied access             |

---

## API Endpoints

### 1. Evaluate Policy

**POST** `/evaluate`

Evaluates whether a role is allowed to perform an action.

#### Request

```json
{
  "role": "user",
  "action": "read"
}
```

#### Response (Allowed)

```json
{
  "decision": "ALLOW"
}
```

#### Response (Denied)

```json
{
  "decision": "DENY",
  "reason": "action not permitted"
}
```

---

### 2. Retrieve Audit Logs

**GET** `/audit`

Access is restricted to roles with the `audit` permission.

**Header**

```
X-Role: auditor
```

#### Example Response

```json
[
  {
    "timestamp": "2026-04-13T16:20:00Z",
    "role": "user",
    "action": "read",
    "decision": "ALLOW",
    "prev_hash": "abc123...",
    "hash": "def456..."
  }
]
```

---

### 3. Verify Audit Log Integrity

**GET** `/audit/verify`

Ensures the integrity of the hash chain.

**Header**

```
X-Role: admin
```

#### Response

```json
{
  "valid": true
}
```

---

## Getting Started

### Prerequisites

* Go **1.20+**

### Installation

```bash
git clone https://github.com/shubhamranswal/SentinelGo.git
cd SentinelGo
go mod tidy
```

### Run the Server

```bash
go run ./cmd/sentinelgo
```

The server will start on:

```
http://localhost:8080
```

---

## Example Usage

### Windows (CMD)

```bash
curl.exe -X POST http://localhost:8080/evaluate ^
  -H "Content-Type: application/json" ^
  -d "{\"role\":\"user\",\"action\":\"read\"}"
```

### PowerShell

```powershell
Invoke-RestMethod -Method POST `
  -Uri "http://localhost:8080/evaluate" `
  -ContentType "application/json" `
  -Body '{"role":"user","action":"read"}'
```

### Retrieve Audit Logs

```bash
curl.exe http://localhost:8080/audit -H "X-Role: auditor"
```

### Verify Audit Integrity

```bash
curl.exe http://localhost:8080/audit/verify -H "X-Role: admin"
```

---

## Tamper-Evident Audit Logging

Each audit entry is cryptographically linked to the previous entry:

```
hash = SHA256(prev_hash + role + action + decision + timestamp)
```

Any modification to a past entry invalidates the entire chain, enabling **tamper detection**.

---

## Concurrency Model

SentinelGo is safe for concurrent use:

| Resource      | Synchronization            |
| ------------- | -------------------------- |
| Policies      | `sync.RWMutex`             |
| Audit Log     | `sync.Mutex`               |
| HTTP Requests | Managed by Go's `net/http` |

---

## Security Trade-offs

SentinelGo is intentionally minimal and focuses on **demonstrating core security principles** rather than being production-ready.

| Area                  | Decision                | Implication                            |
| --------------------- | ----------------------- | -------------------------------------- |
| Authentication        | Not implemented         | `X-Role` header can be spoofed         |
| Persistence           | In-memory logs          | Logs are lost on restart               |
| Tamper Protection     | Hash chaining           | Detects but does not prevent tampering |
| Cryptographic Signing | Not included            | No non-repudiation                     |
| Distributed Support   | Not supported           | Single-node deployment                 |
| Rate Limiting         | Optional and role-based | Simplified implementation              |

---

## Design Principles

* **Clarity over complexity**
* **Security-first mindset**
* **Deterministic behavior**
* **Minimal and defensible scope**
* **Standard library only**

---

## Docker Support (Optional)

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o SentinelGo ./cmd/sentinelgo

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/sentinelgo .
COPY policy.json .
EXPOSE 8080
CMD ["./SentinelGo"]
```

### Build & Run

```bash
docker build -t sentinelgo .
docker run -p 8080:8080 sentinelgo
```

---

## Contributing

Contributions, suggestions, and improvements are welcome!
Feel free to open issues or submit pull requests to enhance SentinelGo.

---

## License

This project is licensed under the **MIT License**. See the `LICENSE` file for details.

---

