# Product Requirements Document (PRD)

**Project Title:** Go Custom Embeddings Client (Local Embeddings Client)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Go Backend Developers, AI Systems Engineers.

## 1. Executive Summary & Objective
While Python dominates the ML space, Go is often used for the high-throughput APIs that serve ML models. The Go Custom Embeddings Client acts as a lightweight HTTP client designed specifically to batch text arrays, send them to a local embedding endpoint (like Ollama or a custom Python service), and parse the resulting vector arrays back into strongly typed Go structs.

## 2. Core Features & Capabilities
- **Batch Processing:** Accepts arrays of strings and formats them into a bulk JSON payload.
- **HTTP Client Setup:** Implements timeouts, retries, and clean connection handling.
- **Strict Typing:** Uses Go structs to safely parse dynamic multi-dimensional float arrays returned by embedding models.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Libraries:** `net/http`, `encoding/json`

### 3.1 Required Directory Structure
```text
Go_Local_Embeddings_Client/
├── Go_Local_Embeddings_Client_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── src/
│   └── embeddings_client.go
└── tests/
    └── embeddings_client_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go API Clients / Backend Services.
- **Commit Strategy (Backdating Script):**
  - **Commit 1:** Message: `Initial setup for Go Embeddings Client`.
  - **Commit 2:** Message: `Add strict struct definitions for vector parsing`.
  - **Commit 3:** Message: `Implement HTTP batching logic`.

## 5. Security & Edge Cases
- **Connection Timeouts:** Embedding generation can be slow. The HTTP client must explicitly define a `Timeout` to prevent hanging goroutines if the local model server crashes.
