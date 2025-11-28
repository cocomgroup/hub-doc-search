package services

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	openai "github.com/sashabaranov/go-openai"
)

const (
	EmbeddingModel     = openai.SmallEmbedding3
	EmbeddingDimension = 1536
	MaxTokensPerChunk  = 500
	ChunkOverlap       = 50
)

type EmbeddingService struct {
	client *openai.Client
}

func NewEmbeddingService(apiKey string) *EmbeddingService {
	return &EmbeddingService{
		client: openai.NewClient(apiKey),
	}
}

// CreateEmbedding generates an embedding for the given text
func (s *EmbeddingService) CreateEmbedding(ctx context.Context, text string) ([]float32, error) {
	resp, err := s.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: EmbeddingModel,
		Input: []string{text},
	})
	if err != nil {
		return nil, fmt.Errorf("create embedding: %w", err)
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return resp.Data[0].Embedding, nil
}

// CreateEmbeddings generates embeddings for multiple texts
func (s *EmbeddingService) CreateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	resp, err := s.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: EmbeddingModel,
		Input: texts,
	})
	if err != nil {
		return nil, fmt.Errorf("create embeddings: %w", err)
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, data := range resp.Data {
		embeddings[i] = data.Embedding
	}
	return embeddings, nil
}

// ChunkText splits text into overlapping chunks
func (s *EmbeddingService) ChunkText(text string) []TextChunk {
	// Simple word-based chunking with overlap
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var chunks []TextChunk
	chunkSize := MaxTokensPerChunk // Approximate: 1 word ≈ 1.3 tokens
	overlap := ChunkOverlap

	for i := 0; i < len(words); {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}

		chunkWords := words[i:end]
		content := strings.Join(chunkWords, " ")
		tokenCount := estimateTokens(content)

		chunks = append(chunks, TextChunk{
			Content:    content,
			TokenCount: tokenCount,
			Index:      len(chunks),
		})

		// Move forward, accounting for overlap
		i += chunkSize - overlap
		if i >= len(words) {
			break
		}
	}

	return chunks
}

type TextChunk struct {
	Content    string
	TokenCount int
	Index      int
}

// estimateTokens provides a rough token count estimate
func estimateTokens(text string) int {
	// Rough estimate: ~4 characters per token for English
	return utf8.RuneCountInString(text) / 4
}
