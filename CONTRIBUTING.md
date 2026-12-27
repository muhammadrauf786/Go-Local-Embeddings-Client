# Contributing

Thanks for your interest in Go Local Embeddings Client.

## Setup

- Go 1.20 or newer
- A local embeddings server that speaks the OpenAI style data array shape, or adapt the structs for your server dialect first

## Process

- Open an issue first for API shape, validation, or error handling changes.
- A stopped server must produce an error, never mock vectors.
- Add fake HTTP server tests for success, rejection, timeout, and malformed responses.
