package services

import (
	"context"
	"fmt"

	"hub-doc-search/backend/internal/db"
	"github.com/google/uuid"
)

type RAGService struct {
	database  *db.Postgres
	embedding *EmbeddingService
}

func NewRAGService(database *db.Postgres, embedding *EmbeddingService) *RAGService {
	return &RAGService{
		database:  database,
		embedding: embedding,
	}
}

// IngestDocument processes and stores a document with its embeddings
func (s *RAGService) IngestDocument(ctx context.Context, title, content string, metadata map[string]interface{}) (*db.Document, error) {
	// Create the document record
	doc, err := s.database.CreateDocument(ctx, title, content, metadata)
	if err != nil {
		return nil, fmt.Errorf("create document: %w", err)
	}

	// Chunk the content
	chunks := s.embedding.ChunkText(content)
	if len(chunks) == 0 {
		return doc, nil
	}

	// Extract text for batch embedding
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	// Generate embeddings for all chunks
	embeddings, err := s.embedding.CreateEmbeddings(ctx, texts)
	if err != nil {
		// Rollback document on embedding failure
		_ = s.database.DeleteDocument(ctx, doc.ID)
		return nil, fmt.Errorf("create embeddings: %w", err)
	}

	// Prepare chunk inputs for batch insert
	chunkInputs := make([]db.ChunkInput, len(chunks))
	for i, c := range chunks {
		chunkInputs[i] = db.ChunkInput{
			Content:    c.Content,
			Embedding:  embeddings[i],
			ChunkIndex: c.Index,
			TokenCount: c.TokenCount,
		}
	}

	// Store chunks with embeddings
	if err := s.database.CreateChunksBatch(ctx, doc.ID, chunkInputs); err != nil {
		_ = s.database.DeleteDocument(ctx, doc.ID)
		return nil, fmt.Errorf("store chunks: %w", err)
	}

	return doc, nil
}

// Search finds relevant chunks for a query
func (s *RAGService) Search(ctx context.Context, query string, limit int, threshold float64) ([]db.SearchResult, error) {
	// Generate query embedding
	queryEmbedding, err := s.embedding.CreateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("create query embedding: %w", err)
	}

	// Search for similar chunks
	results, err := s.database.SearchSimilarChunks(ctx, queryEmbedding, limit, threshold)
	if err != nil {
		return nil, fmt.Errorf("search chunks: %w", err)
	}

	return results, nil
}

// GetDocument retrieves a document by ID
func (s *RAGService) GetDocument(ctx context.Context, id uuid.UUID) (*db.Document, error) {
	return s.database.GetDocument(ctx, id)
}

// ListDocuments returns all documents with pagination
func (s *RAGService) ListDocuments(ctx context.Context, limit, offset int) ([]db.Document, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.database.ListDocuments(ctx, limit, offset)
}

// DeleteDocument removes a document and its chunks
func (s *RAGService) DeleteDocument(ctx context.Context, id uuid.UUID) error {
	return s.database.DeleteDocument(ctx, id)
}

// GetDocumentChunks returns all chunks for a document
func (s *RAGService) GetDocumentChunks(ctx context.Context, id uuid.UUID) ([]db.Chunk, error) {
	return s.database.GetChunksByDocument(ctx, id)
}
