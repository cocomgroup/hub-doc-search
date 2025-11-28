package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(connString string) (*Postgres, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

// Exec executes a SQL statement (for migrations)
func (p *Postgres) Exec(ctx context.Context, sql string) error {
	_, err := p.pool.Exec(ctx, sql)
	return err
}

// Document represents a stored document
type Document struct {
	ID        uuid.UUID              `json:"id"`
	Title     string                 `json:"title"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt string                 `json:"created_at"`
}

// Chunk represents a document chunk with embedding
type Chunk struct {
	ID         uuid.UUID              `json:"id"`
	DocumentID uuid.UUID              `json:"document_id"`
	Content    string                 `json:"content"`
	ChunkIndex int                    `json:"chunk_index"`
	TokenCount int                    `json:"token_count"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// SearchResult represents a similarity search result
type SearchResult struct {
	ID         uuid.UUID              `json:"id"`
	DocumentID uuid.UUID              `json:"document_id"`
	Content    string                 `json:"content"`
	Similarity float64                `json:"similarity"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// CreateDocument inserts a new document
func (p *Postgres) CreateDocument(ctx context.Context, title, content string, metadata map[string]interface{}) (*Document, error) {
	var doc Document
	err := p.pool.QueryRow(ctx,
		`INSERT INTO documents (title, content, metadata) 
		 VALUES ($1, $2, $3) 
		 RETURNING id, title, content, metadata, created_at`,
		title, content, metadata,
	).Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert document: %w", err)
	}
	return &doc, nil
}

// GetDocument retrieves a document by ID
func (p *Postgres) GetDocument(ctx context.Context, id uuid.UUID) (*Document, error) {
	var doc Document
	err := p.pool.QueryRow(ctx,
		`SELECT id, title, content, metadata, created_at FROM documents WHERE id = $1`,
		id,
	).Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get document: %w", err)
	}
	return &doc, nil
}

// ListDocuments returns all documents
func (p *Postgres) ListDocuments(ctx context.Context, limit, offset int) ([]Document, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, title, content, metadata, created_at 
		 FROM documents 
		 ORDER BY created_at DESC 
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

// DeleteDocument removes a document and its chunks
func (p *Postgres) DeleteDocument(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM documents WHERE id = $1`, id)
	return err
}

// CreateChunk inserts a chunk with its embedding
func (p *Postgres) CreateChunk(ctx context.Context, documentID uuid.UUID, content string, embedding []float32, chunkIndex, tokenCount int) (*Chunk, error) {
	var chunk Chunk
	vec := pgvector.NewVector(embedding)
	err := p.pool.QueryRow(ctx,
		`INSERT INTO chunks (document_id, content, embedding, chunk_index, token_count) 
		 VALUES ($1, $2, $3, $4, $5) 
		 RETURNING id, document_id, content, chunk_index, token_count, metadata`,
		documentID, content, vec, chunkIndex, tokenCount,
	).Scan(&chunk.ID, &chunk.DocumentID, &chunk.Content, &chunk.ChunkIndex, &chunk.TokenCount, &chunk.Metadata)
	if err != nil {
		return nil, fmt.Errorf("insert chunk: %w", err)
	}
	return &chunk, nil
}

// CreateChunksBatch inserts multiple chunks efficiently
func (p *Postgres) CreateChunksBatch(ctx context.Context, documentID uuid.UUID, chunks []ChunkInput) error {
	batch := &pgx.Batch{}
	for _, c := range chunks {
		vec := pgvector.NewVector(c.Embedding)
		batch.Queue(
			`INSERT INTO chunks (document_id, content, embedding, chunk_index, token_count) VALUES ($1, $2, $3, $4, $5)`,
			documentID, c.Content, vec, c.ChunkIndex, c.TokenCount,
		)
	}

	results := p.pool.SendBatch(ctx, batch)
	defer results.Close()

	for range chunks {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("batch insert chunk: %w", err)
		}
	}
	return nil
}

type ChunkInput struct {
	Content    string
	Embedding  []float32
	ChunkIndex int
	TokenCount int
}

// SearchSimilarChunks finds chunks similar to the query embedding
func (p *Postgres) SearchSimilarChunks(ctx context.Context, queryEmbedding []float32, limit int, threshold float64) ([]SearchResult, error) {
	vec := pgvector.NewVector(queryEmbedding)
	rows, err := p.pool.Query(ctx,
		`SELECT id, document_id, content, 1 - (embedding <=> $1) as similarity, metadata
		 FROM chunks
		 WHERE 1 - (embedding <=> $1) > $3
		 ORDER BY embedding <=> $1
		 LIMIT $2`,
		vec, limit, threshold,
	)
	if err != nil {
		return nil, fmt.Errorf("search chunks: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ID, &r.DocumentID, &r.Content, &r.Similarity, &r.Metadata); err != nil {
			return nil, fmt.Errorf("scan result: %w", err)
		}
		results = append(results, r)
	}
	return results, nil
}

// GetChunksByDocument returns all chunks for a document
func (p *Postgres) GetChunksByDocument(ctx context.Context, documentID uuid.UUID) ([]Chunk, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, document_id, content, chunk_index, token_count, metadata 
		 FROM chunks 
		 WHERE document_id = $1 
		 ORDER BY chunk_index`,
		documentID,
	)
	if err != nil {
		return nil, fmt.Errorf("get chunks: %w", err)
	}
	defer rows.Close()

	var chunks []Chunk
	for rows.Next() {
		var c Chunk
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.Content, &c.ChunkIndex, &c.TokenCount, &c.Metadata); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}
		chunks = append(chunks, c)
	}
	return chunks, nil
}