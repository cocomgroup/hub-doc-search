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
	"hub-doc-search/backend/internal/services"
)

func main() {
	// Load configuration from environment
	cfg := loadConfig()

	log.Printf("Starting backend server...")
	log.Printf("Database URL: %s", maskPassword(cfg.DatabaseURL))

	// Initialize database connection with retries
	var database *db.Postgres
	var err error

	maxRetries := 30
	for i := 0; i < maxRetries; i++ {
		database, err = db.NewPostgres(cfg.DatabaseURL)
		if err == nil {
			log.Printf("Successfully connected to database")
			break
		}
		log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
		if i < maxRetries-1 {
			time.Sleep(5 * time.Second)
		}
	}

	if err != nil {
		log.Fatalf("Failed to connect to database after %d attempts: %v", maxRetries, err)
	}
	defer database.Close()

	// Run migrations
	log.Printf("Running database migrations...")
	if err := runMigrations(database); err != nil {
		log.Printf("WARNING: Migration failed: %v", err)
		// Don't exit - tables might already exist
	} else {
		log.Printf("Migrations completed successfully")
	}

	// Check if OpenAI key is set
	if cfg.OpenAIKey == "" {
		log.Printf("WARNING: OPENAI_API_KEY is not set - embedding and chat features will fail")
	}

	// Initialize services
	embeddingService := services.NewEmbeddingService(cfg.OpenAIKey)
	ragService := services.NewRAGService(database, embeddingService)
	chatService := services.NewChatService(cfg.OpenAIKey, ragService)

	// Initialize and start API server
	server := api.NewServer(ragService, chatService)
	log.Printf("Starting server on %s", cfg.ServerAddr)
	if err := server.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func runMigrations(database *db.Postgres) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	migrations := []string{
		// Enable pgvector extension
		`CREATE EXTENSION IF NOT EXISTS vector`,

		// Documents table
		`CREATE TABLE IF NOT EXISTS documents (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(500) NOT NULL,
			content TEXT NOT NULL,
			metadata JSONB DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,

		// Chunks table with vector embedding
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

		// Index for document lookups
		`CREATE INDEX IF NOT EXISTS chunks_document_id_idx ON chunks(document_id)`,

		// Update timestamp function
		`CREATE OR REPLACE FUNCTION update_updated_at()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = NOW();
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,

		// Drop and recreate trigger (safe way to ensure it exists)
		`DROP TRIGGER IF EXISTS documents_updated_at ON documents`,
		`CREATE TRIGGER documents_updated_at
			BEFORE UPDATE ON documents
			FOR EACH ROW
			EXECUTE FUNCTION update_updated_at()`,
	}

	for i, migration := range migrations {
		log.Printf("Running migration %d/%d...", i+1, len(migrations))
		if err := database.Exec(ctx, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	// Create vector index separately (might fail if not enough data, that's ok)
	vectorIndex := `CREATE INDEX IF NOT EXISTS chunks_embedding_idx ON chunks USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100)`
	if err := database.Exec(ctx, vectorIndex); err != nil {
		log.Printf("Note: Vector index creation deferred (needs data): %v", err)
	}

	return nil
}

type Config struct {
	DatabaseURL string
	OpenAIKey   string
	ServerAddr  string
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
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		OpenAIKey:  getEnv("OPENAI_API_KEY", ""),
	}

	dbURL := getEnv("DATABASE_URL", "")
	if dbURL != "" && dbURL[0] == '{' {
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
		cfg.DatabaseURL = "postgres://raguser:ragpassword@localhost:5432/ragdb?sslmode=disable"
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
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

func indexOf(s string, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}