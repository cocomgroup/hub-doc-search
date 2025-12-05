package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"hub-doc-search/backend/internal/api"
	"hub-doc-search/backend/internal/db"
	"hub-doc-search/backend/internal/external"
	"hub-doc-search/backend/internal/services"
	"hub-doc-search/backend/internal/storage"
)

func main() {
	cfg := loadConfig()

	log.Printf("Starting backend server...")
	log.Printf("Database URL: %s", maskPassword(cfg.DatabaseURL))

	// Connect to database with retries
	var database *db.Postgres
	var err error

	for i := 0; i < 30; i++ {
		database, err = db.NewPostgres(cfg.DatabaseURL)
		if err == nil {
			log.Printf("Connected to database")
			break
		}
		log.Printf("Database connection attempt %d/30: %v", i+1, err)
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	log.Printf("Running database migrations...")
	if err := runMigrations(database); err != nil {
		log.Printf("WARNING: Migration error: %v", err)
	} else {
		log.Printf("Migrations completed")
	}

	// Initialize optional S3 storage
	var s3Storage *storage.S3Storage
	if cfg.S3Bucket != "" {
		s3Storage, err = storage.NewS3Storage(cfg.S3Bucket, "documents")
		if err != nil {
			log.Printf("WARNING: S3 not available: %v", err)
		} else {
			log.Printf("S3 storage enabled: %s", cfg.S3Bucket)
		}
	}

	// Initialize optional Microsoft Graph client
	var msGraph *external.MSGraphClient
	if cfg.MSClientID != "" && cfg.MSClientSecret != "" && cfg.MSTenantID != "" {
		msGraph = external.NewMSGraphClient(cfg.MSClientID, cfg.MSClientSecret, cfg.MSTenantID)
		log.Printf("Microsoft Graph integration enabled")
	}

	// Initialize services
	embeddingService := services.NewEmbeddingService(cfg.OpenAIKey)
	ragService := services.NewRAGService(database, embeddingService)
	chatService := services.NewChatService(cfg.OpenAIKey, ragService)
	parser := services.NewFileParser()

	// Create server with full configuration
	server := api.NewServerFull(&api.ServerConfig{
		RAG:      ragService,
		Chat:     chatService,
		Parser:   parser,
		S3:       s3Storage,
		MSGraph:  msGraph,
		Database: database,
	})

	log.Printf("Starting server on %s", cfg.ServerAddr)
	if err := server.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func runMigrations(database *db.Postgres) error {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS vector`,

		// Collections table
		`CREATE TABLE IF NOT EXISTS collections (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			description TEXT DEFAULT '',
			metadata JSONB DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,

		// Documents table with S3 and source info
		`CREATE TABLE IF NOT EXISTS documents (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(500) NOT NULL,
			content TEXT NOT NULL,
			metadata JSONB DEFAULT '{}',
			s3_key VARCHAR(500),
			s3_bucket VARCHAR(255),
			source_type VARCHAR(50) DEFAULT 'upload',
			source_url TEXT,
			content_type VARCHAR(100),
			file_size BIGINT,
			collection_id UUID REFERENCES collections(id) ON DELETE SET NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,

		// Document relations for graph queries
		`CREATE TABLE IF NOT EXISTS document_relations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			source_doc_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			target_doc_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			relation_type VARCHAR(50) NOT NULL,
			weight FLOAT DEFAULT 1.0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(source_doc_id, target_doc_id, relation_type)
		)`,

		// Chunks table with embeddings
		`CREATE TABLE IF NOT EXISTS chunks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			document_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
			content TEXT NOT NULL,
			embedding vector(1536),
			chunk_index INTEGER NOT NULL,
			token_count INTEGER,
			metadata JSONB DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,

		// Indexes
		`CREATE INDEX IF NOT EXISTS chunks_document_id_idx ON chunks(document_id)`,
		`CREATE INDEX IF NOT EXISTS documents_collection_id_idx ON documents(collection_id)`,
		`CREATE INDEX IF NOT EXISTS document_relations_source_idx ON document_relations(source_doc_id)`,
		`CREATE INDEX IF NOT EXISTS document_relations_target_idx ON document_relations(target_doc_id)`,

		// Update timestamp function
		`CREATE OR REPLACE FUNCTION update_updated_at()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = NOW();
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,

		`DROP TRIGGER IF EXISTS documents_updated_at ON documents`,
		`CREATE TRIGGER documents_updated_at
			BEFORE UPDATE ON documents
			FOR EACH ROW
			EXECUTE FUNCTION update_updated_at()`,
	}

	for i, sql := range migrations {
		log.Printf("Migration %d/%d...", i+1, len(migrations))
		if err := database.Exec(ctx, sql); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	// Vector index (may fail if no data)
	vectorIdx := `CREATE INDEX IF NOT EXISTS chunks_embedding_idx ON chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100)`
	if err := database.Exec(ctx, vectorIdx); err != nil {
		log.Printf("Vector index deferred: %v", err)
	}

	return nil
}

type Config struct {
	DatabaseURL    string
	OpenAIKey      string
	ServerAddr     string
	S3Bucket       string
	MSClientID     string
	MSClientSecret string
	MSTenantID     string
}

type DatabaseSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	DBName   string `json:"dbname"`
}

func loadConfig() Config {
	cfg := Config{
		ServerAddr:     getEnv("SERVER_ADDR", ":8080"),
		OpenAIKey:      getEnv("OPENAI_API_KEY", ""),
		S3Bucket:       getEnv("S3_BUCKET", ""),
		MSClientID:     getEnv("MS_CLIENT_ID", ""),
		MSClientSecret: getEnv("MS_CLIENT_SECRET", ""),
		MSTenantID:     getEnv("MS_TENANT_ID", ""),
	}

	dbURL := getEnv("DATABASE_URL", "")
	if dbURL != "" && len(dbURL) > 0 && dbURL[0] == '{' {
		var secret DatabaseSecret
		if err := json.Unmarshal([]byte(dbURL), &secret); err == nil {
			cfg.DatabaseURL = fmt.Sprintf(
				"postgres://%s:%s@%s:%s/%s?sslmode=require",
				secret.Username, secret.Password, secret.Host, secret.Port, secret.DBName,
			)
		} else {
			cfg.DatabaseURL = dbURL
		}
	} else if dbURL != "" {
		cfg.DatabaseURL = dbURL
	} else {
		cfg.DatabaseURL = "postgres://raguser:postgresql123!@localhost:5432/ragdb?sslmode=disable"
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func maskPassword(connStr string) string {
	result := connStr
	if idx := len("postgres://"); idx < len(connStr) {
		afterUser := connStr[idx:]
		if colonIdx := indexOf(afterUser, ":"); colonIdx > 0 {
			if atIdx := indexOf(afterUser, "@"); atIdx > colonIdx {
				result = connStr[:idx+colonIdx+1] + "****" + connStr[idx+atIdx:]
			}
		}
	}
	return result
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
