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

// Document represents a stored document with S3 reference
type Document struct {
	ID           uuid.UUID              `json:"id"`
	Title        string                 `json:"title"`
	Content      string                 `json:"content"`
	Metadata     map[string]interface{} `json:"metadata"`
	S3Key        *string                `json:"s3_key,omitempty"`
	S3Bucket     *string                `json:"s3_bucket,omitempty"`
	SourceType   string                 `json:"source_type"`
	SourceURL    *string                `json:"source_url,omitempty"`
	ContentType  *string                `json:"content_type,omitempty"`
	FileSize     *int64                 `json:"file_size,omitempty"`
	CollectionID *uuid.UUID             `json:"collection_id,omitempty"`
	CreatedAt    string                 `json:"created_at"`
}

// Collection represents a group of related documents
type Collection struct {
	ID          uuid.UUID              `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   string                 `json:"created_at"`
}

// DocumentRelation represents a relationship between documents
type DocumentRelation struct {
	ID           uuid.UUID `json:"id"`
	SourceDocID  uuid.UUID `json:"source_doc_id"`
	TargetDocID  uuid.UUID `json:"target_doc_id"`
	RelationType string    `json:"relation_type"`
	Weight       float64   `json:"weight"`
	CreatedAt    string    `json:"created_at"`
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

// ========== Collection Methods ==========

func (p *Postgres) CreateCollection(ctx context.Context, name, description string, metadata map[string]interface{}) (*Collection, error) {
	var col Collection
	err := p.pool.QueryRow(ctx,
		`INSERT INTO collections (name, description, metadata)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, description, metadata, created_at`,
		name, description, metadata,
	).Scan(&col.ID, &col.Name, &col.Description, &col.Metadata, &col.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert collection: %w", err)
	}
	return &col, nil
}

func (p *Postgres) GetCollection(ctx context.Context, id uuid.UUID) (*Collection, error) {
	var col Collection
	err := p.pool.QueryRow(ctx,
		`SELECT id, name, description, metadata, created_at FROM collections WHERE id = $1`,
		id,
	).Scan(&col.ID, &col.Name, &col.Description, &col.Metadata, &col.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get collection: %w", err)
	}
	return &col, nil
}

func (p *Postgres) ListCollections(ctx context.Context) ([]Collection, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, name, description, metadata, created_at FROM collections ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	defer rows.Close()

	var collections []Collection
	for rows.Next() {
		var col Collection
		if err := rows.Scan(&col.ID, &col.Name, &col.Description, &col.Metadata, &col.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan collection: %w", err)
		}
		collections = append(collections, col)
	}
	return collections, nil
}

func (p *Postgres) DeleteCollection(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM collections WHERE id = $1`, id)
	return err
}

// ========== Document Methods ==========

func (p *Postgres) CreateDocumentFull(ctx context.Context, doc *Document) (*Document, error) {
	err := p.pool.QueryRow(ctx,
		`INSERT INTO documents (title, content, metadata, s3_key, s3_bucket, source_type, source_url, content_type, file_size, collection_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id, title, content, metadata, s3_key, s3_bucket, source_type, source_url, content_type, file_size, collection_id, created_at`,
		doc.Title, doc.Content, doc.Metadata, doc.S3Key, doc.S3Bucket, doc.SourceType, doc.SourceURL, doc.ContentType, doc.FileSize, doc.CollectionID,
	).Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.S3Key, &doc.S3Bucket, &doc.SourceType, &doc.SourceURL, &doc.ContentType, &doc.FileSize, &doc.CollectionID, &doc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert document: %w", err)
	}
	return doc, nil
}

func (p *Postgres) CreateDocument(ctx context.Context, title, content string, metadata map[string]interface{}) (*Document, error) {
	doc := &Document{
		Title:      title,
		Content:    content,
		Metadata:   metadata,
		SourceType: "upload",
	}
	return p.CreateDocumentFull(ctx, doc)
}

func (p *Postgres) GetDocument(ctx context.Context, id uuid.UUID) (*Document, error) {
	var doc Document
	err := p.pool.QueryRow(ctx,
		`SELECT id, title, content, metadata, s3_key, s3_bucket, source_type, source_url, content_type, file_size, collection_id, created_at
		 FROM documents WHERE id = $1`,
		id,
	).Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.S3Key, &doc.S3Bucket, &doc.SourceType, &doc.SourceURL, &doc.ContentType, &doc.FileSize, &doc.CollectionID, &doc.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get document: %w", err)
	}
	return &doc, nil
}

func (p *Postgres) ListDocuments(ctx context.Context, limit, offset int) ([]Document, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, title, content, metadata, s3_key, s3_bucket, source_type, source_url, content_type, file_size, collection_id, created_at
		 FROM documents ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.S3Key, &doc.S3Bucket, &doc.SourceType, &doc.SourceURL, &doc.ContentType, &doc.FileSize, &doc.CollectionID, &doc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (p *Postgres) ListDocumentsByCollection(ctx context.Context, collectionID uuid.UUID) ([]Document, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, title, content, metadata, s3_key, s3_bucket, source_type, source_url, content_type, file_size, collection_id, created_at
		 FROM documents WHERE collection_id = $1 ORDER BY created_at DESC`,
		collectionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list documents by collection: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.S3Key, &doc.S3Bucket, &doc.SourceType, &doc.SourceURL, &doc.ContentType, &doc.FileSize, &doc.CollectionID, &doc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (p *Postgres) DeleteDocument(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM documents WHERE id = $1`, id)
	return err
}

// ========== Document Relations ==========

func (p *Postgres) CreateDocumentRelation(ctx context.Context, sourceID, targetID uuid.UUID, relationType string, weight float64) (*DocumentRelation, error) {
	var rel DocumentRelation
	err := p.pool.QueryRow(ctx,
		`INSERT INTO document_relations (source_doc_id, target_doc_id, relation_type, weight)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (source_doc_id, target_doc_id, relation_type) DO UPDATE SET weight = EXCLUDED.weight
		 RETURNING id, source_doc_id, target_doc_id, relation_type, weight, created_at`,
		sourceID, targetID, relationType, weight,
	).Scan(&rel.ID, &rel.SourceDocID, &rel.TargetDocID, &rel.RelationType, &rel.Weight, &rel.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert relation: %w", err)
	}
	return &rel, nil
}

func (p *Postgres) GetRelatedDocuments(ctx context.Context, docID uuid.UUID, relationType string) ([]Document, error) {
	query := `
		SELECT d.id, d.title, d.content, d.metadata, d.s3_key, d.s3_bucket, d.source_type, d.source_url, d.content_type, d.file_size, d.collection_id, d.created_at
		FROM documents d
		JOIN document_relations r ON (r.target_doc_id = d.id OR r.source_doc_id = d.id)
		WHERE (r.source_doc_id = $1 OR r.target_doc_id = $1) AND d.id != $1`
	args := []interface{}{docID}

	if relationType != "" {
		query += ` AND r.relation_type = $2`
		args = append(args, relationType)
	}
	query += ` ORDER BY r.weight DESC`

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get related documents: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Metadata, &doc.S3Key, &doc.S3Bucket, &doc.SourceType, &doc.SourceURL, &doc.ContentType, &doc.FileSize, &doc.CollectionID, &doc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

// ========== Chunk Methods ==========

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

func (p *Postgres) SearchSimilarChunks(ctx context.Context, queryEmbedding []float32, limit int, threshold float64) ([]SearchResult, error) {
	vec := pgvector.NewVector(queryEmbedding)
	rows, err := p.pool.Query(ctx,
		`SELECT id, document_id, content, 1 - (embedding <=> $1) as similarity, metadata
		 FROM chunks WHERE 1 - (embedding <=> $1) > $3
		 ORDER BY embedding <=> $1 LIMIT $2`,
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

func (p *Postgres) SearchSimilarChunksInCollection(ctx context.Context, queryEmbedding []float32, collectionID uuid.UUID, limit int, threshold float64) ([]SearchResult, error) {
	vec := pgvector.NewVector(queryEmbedding)
	rows, err := p.pool.Query(ctx,
		`SELECT c.id, c.document_id, c.content, 1 - (c.embedding <=> $1) as similarity, c.metadata
		 FROM chunks c JOIN documents d ON d.id = c.document_id
		 WHERE d.collection_id = $2 AND 1 - (c.embedding <=> $1) > $4
		 ORDER BY c.embedding <=> $1 LIMIT $3`,
		vec, collectionID, limit, threshold,
	)
	if err != nil {
		return nil, fmt.Errorf("search chunks in collection: %w", err)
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

func (p *Postgres) GetChunksByDocument(ctx context.Context, documentID uuid.UUID) ([]Chunk, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, document_id, content, chunk_index, token_count, metadata
		 FROM chunks WHERE document_id = $1 ORDER BY chunk_index`,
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