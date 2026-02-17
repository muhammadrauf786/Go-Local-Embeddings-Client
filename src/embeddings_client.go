package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type EmbeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type EmbeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

func getEmbeddings(endpoint, model string, texts []string) (*EmbeddingResponse, error) {
	reqBody := EmbeddingRequest{
		Model: model,
		Input: texts,
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: 10 * time.Second, // Protect against hanging local servers
	}

	resp, err := client.Post(endpoint, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		// Mock a response if server is not actually running for demonstration
		fmt.Printf("[!] Connection failed (%v). Returning MOCK data...\n", err)
		return generateMockResponse(texts), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var embResp EmbeddingResponse
	if err := json.Unmarshal(bodyBytes, &embResp); err != nil {
		return nil, err
	}

	return &embResp, nil
}

func generateMockResponse(texts []string) *EmbeddingResponse {
	resp := &EmbeddingResponse{}
	for i := range texts {
		resp.Data = append(resp.Data, struct {
			Embedding []float64 `json:"embedding"`
			Index     int       `json:"index"`
		}{
			Embedding: []float64{0.1, 0.2, 0.3}, // mock vector
			Index:     i,
		})
	}
	return resp
}

func main() {
	endpoint := "http://localhost:11434/api/embeddings" // Example Ollama endpoint
	model := "nomic-embed-text"
	
	docs := []string{
		"Batching requests in Go is very efficient.",
		"Embeddings capture the semantic meaning of text.",
	}
	
	fmt.Printf("[*] Requesting embeddings from %s\n", endpoint)
	fmt.Printf("[*] Batch size: %d documents\n\n", len(docs))
	
	result, err := getEmbeddings(endpoint, model, docs)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	for _, data := range result.Data {
		fmt.Printf("Doc %d Embedding Length: %d\n", data.Index, len(data.Embedding))
		fmt.Printf("Sample Values: %v...\n\n", data.Embedding[:3])
	}
}
