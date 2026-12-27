# Go Local Embeddings Client: Batch Text Into Vectors Locally

A small Go program that batches text strings, posts them as JSON to a local embeddings endpoint, and parses float vectors from an OpenAI style data array response.

Full write-up: https://muhammadrauf.com/go-local-embeddings-client-ollama/

## Scope, read first

This is a readable sketch, not an indexing client as shipped. If the endpoint cannot be reached, the code returns mock data: the identical vector 0.1, 0.2, 0.3 for every text, with a nil error. A stopped server therefore looks like success and can poison a search index with identical vectors. The demo names an Ollama endpoint, but the request and response shapes are OpenAI style, not the Ollama single prompt shape and not the newer Ollama embeddings array shape. Point it at a server that speaks the data array dialect, or adapt the structs first.

## Features

- Batch request: model plus input array in one JSON payload
- Typed response parsing into embedding and index pairs
- Explicit ten second HTTP timeout
- Go 1.20+, standard library only

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Local-Embeddings-Client.git
cd Go-Local-Embeddings-Client
go run src/embeddings_client.go
```

Expect the mock warning unless a compatible local server is listening. Treat the first run as a contract test.

## Testing

The single test lives in the tests folder in a separate package main and calls a function defined under src, so as shipped it cannot compile against the client code. Go was unavailable in the checking environment on 2026-12-27, so tests were read, not run. Moving the client into an importable package with tests beside it, plus a fake HTTP server, is the cleanest first fix.

## Limitations

- Connection failure returns identical mock vectors with nil error: fail open, dangerous for indexing
- Ollama shape mismatch: demo endpoint named, OpenAI style dialect spoken
- No count, index, dimension, finite value, or model identity validation
- No context, no configurable timeout or HTTP client, new client per call
- No retries despite the requirements document, no batch size limit or chunking
- HTTP error body discarded, response body read unbounded
- Demo printing slices first three values and panics on shorter embeddings
- Unexported function in package main, local module name, not importable as a library

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Removing the mock fallback from the real path and validating vectors are the highest value contributions.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM and AI automation work: https://muhammadrauf.com/ai-solutions/
