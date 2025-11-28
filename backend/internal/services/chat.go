package services

import (
	"context"
	"fmt"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const (
	ChatModel        = openai.GPT4o
	MaxContextChunks = 5
	SimilarityThreshold = 0.7
)

type ChatService struct {
	client *openai.Client
	rag    *RAGService
}

func NewChatService(apiKey string, rag *RAGService) *ChatService {
	return &ChatService{
		client: openai.NewClient(apiKey),
		rag:    rag,
	}
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages []ChatMessage `json:"messages"`
	UseRAG   bool          `json:"use_rag"`
}

type ChatResponse struct {
	Message  ChatMessage `json:"message"`
	Sources  []Source    `json:"sources,omitempty"`
}

type Source struct {
	DocumentID string  `json:"document_id"`
	Content    string  `json:"content"`
	Similarity float64 `json:"similarity"`
}

// Chat processes a conversation with optional RAG context
func (s *ChatService) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	messages := make([]openai.ChatCompletionMessage, 0, len(req.Messages)+2)

	// Add system message
	systemPrompt := "You are a helpful assistant."
	
	var sources []Source
	
	// If RAG is enabled, retrieve context
	if req.UseRAG && len(req.Messages) > 0 {
		lastMessage := req.Messages[len(req.Messages)-1]
		if lastMessage.Role == "user" {
			results, err := s.rag.Search(ctx, lastMessage.Content, MaxContextChunks, SimilarityThreshold)
			if err == nil && len(results) > 0 {
				// Build context from search results
				var contextParts []string
				for _, r := range results {
					contextParts = append(contextParts, r.Content)
					sources = append(sources, Source{
						DocumentID: r.DocumentID.String(),
						Content:    truncateContent(r.Content, 200),
						Similarity: r.Similarity,
					})
				}
				
				context := strings.Join(contextParts, "\n\n---\n\n")
				systemPrompt = fmt.Sprintf(`You are a helpful assistant. Use the following context to answer questions. If the context doesn't contain relevant information, say so and answer based on your general knowledge.

Context:
%s

Instructions:
- Answer based on the provided context when relevant
- Cite specific parts of the context when applicable
- If the context doesn't help, acknowledge this and provide a general answer`, context)
			}
		}
	}

	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: systemPrompt,
	})

	// Convert chat messages
	for _, m := range req.Messages {
		role := openai.ChatMessageRoleUser
		if m.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    role,
			Content: m.Content,
		})
	}

	// Call OpenAI
	resp, err := s.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:    ChatModel,
		Messages: messages,
	})
	if err != nil {
		return nil, fmt.Errorf("chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from model")
	}

	return &ChatResponse{
		Message: ChatMessage{
			Role:    "assistant",
			Content: resp.Choices[0].Message.Content,
		},
		Sources: sources,
	}, nil
}

func truncateContent(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
