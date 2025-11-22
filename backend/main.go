package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// Document represents a search result document
type Document struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`
	Relevance   float64   `json:"relevance"`
	S3Path      string    `json:"s3_path"`
	CreatedAt   time.Time `json:"created_at"`
	Connections []string  `json:"connections,omitempty"`
}

// SearchRequest represents the incoming search query
type SearchRequest struct {
	Query      string   `json:"query"`
	Filters    []string `json:"filters,omitempty"`
	MaxResults int      `json:"max_results,omitempty"`
}

// SearchResponse contains the search results and metadata
type SearchResponse struct {
	Results      []Document      `json:"results"`
	TotalResults int             `json:"total_results"`
	QueryTime    float64         `json:"query_time_ms"`
	GraphData    *GraphData      `json:"graph_data,omitempty"`
}

// GraphData represents the graph visualization data
type GraphData struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

// GraphNode represents a node in the graph
type GraphNode struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Type     string  `json:"type"`
	Color    string  `json:"color"`
	Size     float64 `json:"size"`
}

// GraphEdge represents an edge in the graph
type GraphEdge struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Label  string  `json:"label,omitempty"`
	Weight float64 `json:"weight"`
}

// AWSDocumentSearchService handles the search logic
type AWSDocumentSearchService struct {
	// In production, these would be actual AWS SDK clients
	// opensearchClient *opensearch.Client
	// neptuneClient    *neptune.Client
	// bedrockClient    *bedrock.Client
	// s3Client         *s3.Client
}

// NewAWSDocumentSearchService creates a new search service
func NewAWSDocumentSearchService() *AWSDocumentSearchService {
	return &AWSDocumentSearchService{}
}

// Search performs the document search across AWS services
func (s *AWSDocumentSearchService) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	startTime := time.Now()

	// Step 1: Generate embeddings using AWS Bedrock
	embeddings := s.generateEmbeddings(ctx, req.Query)
	log.Printf("Generated embeddings for query: %s", req.Query)

	// Step 2: Vector similarity search in OpenSearch
	vectorResults := s.searchOpenSearch(ctx, embeddings, req.MaxResults)
	log.Printf("Found %d results from OpenSearch", len(vectorResults))

	// Step 3: Query Neptune for related documents
	graphResults := s.queryNeptuneGraph(ctx, vectorResults)
	log.Printf("Enriched with graph relationships")

	// Step 4: Fetch document content from S3
	enrichedResults := s.fetchDocumentContent(ctx, graphResults)

	// Step 5: Build graph visualization data
	graphData := s.buildGraphData(ctx, enrichedResults)

	queryTime := float64(time.Since(startTime).Milliseconds())

	return &SearchResponse{
		Results:      enrichedResults,
		TotalResults: len(enrichedResults),
		QueryTime:    queryTime,
		GraphData:    graphData,
	}, nil
}

// generateEmbeddings simulates AWS Bedrock embedding generation
func (s *AWSDocumentSearchService) generateEmbeddings(ctx context.Context, query string) []float64 {
	// In production: Use AWS Bedrock Titan or Cohere embeddings
	// For demo, return mock embeddings
	embeddings := make([]float64, 1536) // Standard embedding dimension
	for i := range embeddings {
		embeddings[i] = float64(i) * 0.001
	}
	return embeddings
}

// searchOpenSearch simulates OpenSearch k-NN vector search
func (s *AWSDocumentSearchService) searchOpenSearch(ctx context.Context, embeddings []float64, maxResults int) []Document {
	// Mock documents - in production, this would query OpenSearch
	mockDocs := []Document{
		{
			ID:        "doc-001",
			Title:     "AWS Lambda Best Practices Guide",
			Content:   "Comprehensive guide to serverless computing with AWS Lambda...",
			Category:  "Serverless",
			Relevance: 0.95,
			S3Path:    "s3://docs-bucket/lambda-best-practices.pdf",
			CreatedAt: time.Now().AddDate(0, -2, 0),
		},
		{
			ID:        "doc-002",
			Title:     "Amazon Neptune Graph Database Tutorial",
			Content:   "Learn how to build graph applications with Neptune...",
			Category:  "Database",
			Relevance: 0.89,
			S3Path:    "s3://docs-bucket/neptune-tutorial.pdf",
			CreatedAt: time.Now().AddDate(0, -1, -15),
		},
		{
			ID:        "doc-003",
			Title:     "OpenSearch Vector Search Implementation",
			Content:   "Implementing semantic search with OpenSearch k-NN...",
			Category:  "Search",
			Relevance: 0.92,
			S3Path:    "s3://docs-bucket/opensearch-vector.pdf",
			CreatedAt: time.Now().AddDate(0, -1, 0),
		},
		{
			ID:        "doc-004",
			Title:     "AWS Bedrock AI Integration Patterns",
			Content:   "Enterprise patterns for integrating Bedrock AI services...",
			Category:  "AI/ML",
			Relevance: 0.87,
			S3Path:    "s3://docs-bucket/bedrock-patterns.pdf",
			CreatedAt: time.Now().AddDate(0, 0, -20),
		},
		{
			ID:        "doc-005",
			Title:     "S3 Storage Optimization Strategies",
			Content:   "Cost-effective strategies for optimizing S3 storage...",
			Category:  "Storage",
			Relevance: 0.78,
			S3Path:    "s3://docs-bucket/s3-optimization.pdf",
			CreatedAt: time.Now().AddDate(0, -3, 0),
		},
	}

	if maxResults == 0 || maxResults > len(mockDocs) {
		maxResults = len(mockDocs)
	}

	return mockDocs[:maxResults]
}

// queryNeptuneGraph simulates Neptune graph queries for related documents
func (s *AWSDocumentSearchService) queryNeptuneGraph(ctx context.Context, docs []Document) []Document {
	// In production: Use Gremlin queries to Neptune
	// Add connections based on graph relationships
	for i := range docs {
		docs[i].Connections = []string{}
		for j := range docs {
			if i != j {
				docs[i].Connections = append(docs[i].Connections, docs[j].ID)
			}
		}
	}
	return docs
}

// fetchDocumentContent simulates fetching full document content from S3
func (s *AWSDocumentSearchService) fetchDocumentContent(ctx context.Context, docs []Document) []Document {
	// In production: Use AWS SDK to fetch from S3
	// For demo, documents already have content
	return docs
}

// buildGraphData creates graph visualization data
func (s *AWSDocumentSearchService) buildGraphData(ctx context.Context, docs []Document) *GraphData {
	nodes := []GraphNode{}
	edges := []GraphEdge{}

	// Create nodes for documents
	colors := map[string]string{
		"Serverless": "#95E1D3",
		"Database":   "#AA96DA",
		"Search":     "#F38181",
		"AI/ML":      "#A8D8EA",
		"Storage":    "#FCBAD3",
	}

	for i, doc := range docs {
		nodes = append(nodes, GraphNode{
			ID:    doc.ID,
			Label: doc.Title,
			Type:  doc.Category,
			Color: colors[doc.Category],
			Size:  doc.Relevance * 100,
		})

		// Create edges based on relationships
		if i < len(docs)-1 {
			edges = append(edges, GraphEdge{
				From:   doc.ID,
				To:     docs[i+1].ID,
				Label:  "relates_to",
				Weight: 0.7,
			})
		}
	}

	return &GraphData{
		Nodes: nodes,
		Edges: edges,
	}
}

// Health check handler
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "aws-document-search",
		"version": "1.0.0",
	})
}

// Search handler
func (s *AWSDocumentSearchService) searchHandler(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.MaxResults == 0 {
		req.MaxResults = 10
	}

	ctx := r.Context()
	results, err := s.Search(ctx, req)
	if err != nil {
		log.Printf("Search error: %v", err)
		http.Error(w, "Search failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func main() {
	// Initialize the search service
	searchService := NewAWSDocumentSearchService()

	// Create router
	r := mux.NewRouter()

	// Register routes
	r.HandleFunc("/health", healthCheckHandler).Methods("GET")
	r.HandleFunc("/api/search", searchService.searchHandler).Methods("POST")

	// CORS middleware
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	// Wrap router with CORS
	handler := corsHandler.Handler(r)

	// Start server
	port := "8085"
	log.Printf("Starting AWS Document Search API on port %s", port)
	log.Printf("Health check: http://localhost:%s/health", port)
	log.Printf("Search endpoint: http://localhost:%s/api/search", port)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}