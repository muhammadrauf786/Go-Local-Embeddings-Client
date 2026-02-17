package main

import (
	"testing"
)

func TestMockResponse(t *testing.T) {
	texts := []string{"test1", "test2"}
	resp := generateMockResponse(texts)
	
	if len(resp.Data) != 2 {
		t.Errorf("Expected 2 embeddings, got %d", len(resp.Data))
	}
	
	if len(resp.Data[0].Embedding) != 3 {
		t.Error("Expected mock embedding to have length 3")
	}
}
