# Go Custom Embeddings Client (Local Embeddings Client)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

## Description
A lightweight HTTP client built in Go, designed to interface with local embedding servers (e.g., Ollama or custom Python inference endpoints). It focuses on batching string arrays and safely parsing high-dimensional floating-point vectors back into strict Go data structures.

## Features
- **Batch Text Processing:** Sends multiple text chunks in a single payload.
- **Strict Typing:** Safely parses dynamic `[][]float64` responses.
- **Resilient HTTP:** Uses explicit timeouts to prevent hanging Goroutines when local servers stall.

## Setup
1. Install Go 1.20+
2. Run tests to verify the client logic:
```bash
cd tests
go test
```

## Usage
Run the script to see the client in action (simulating an API call):
```bash
go run src/embeddings_client.go
```
