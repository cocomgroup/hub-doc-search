import { browser } from '$app/environment';

// In browser, use relative path (goes through ALB)
// On server, use API_URL env var for SSR
const API_BASE = browser ? '/api' : (process.env.API_URL || '/api');

export interface Document {
  id: string;
  title: string;
  content: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface Chunk {
  id: string;
  document_id: string;
  content: string;
  chunk_index: number;
  token_count: number;
  metadata: Record<string, unknown>;
}

export interface SearchResult {
  id: string;
  document_id: string;
  content: string;
  similarity: number;
  metadata: Record<string, unknown>;
}

export interface ChatMessage {
  role: 'user' | 'assistant';
  content: string;
}

export interface ChatResponse {
  message: ChatMessage;
  sources?: Source[];
}

export interface Source {
  document_id: string;
  content: string;
  similarity: number;
}

class APIClient {
  private async request<T>(
    method: string,
    path: string,
    body?: unknown
  ): Promise<T> {
    const response = await fetch(`${API_BASE}${path}`, {
      method,
      headers: {
        'Content-Type': 'application/json',
      },
      body: body ? JSON.stringify(body) : undefined,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Request failed' }));
      throw new Error(error.error || `HTTP ${response.status}`);
    }

    if (response.status === 204) {
      return undefined as T;
    }

    return response.json();
  }

  // Document operations
  async ingestDocument(
    title: string,
    content: string,
    metadata?: Record<string, unknown>
  ): Promise<Document> {
    return this.request<Document>('POST', '/documents', {
      title,
      content,
      metadata: metadata || {},
    });
  }

  async listDocuments(limit = 20, offset = 0): Promise<Document[]> {
    return this.request<Document[]>(
      'GET',
      `/documents?limit=${limit}&offset=${offset}`
    );
  }

  async getDocument(id: string): Promise<Document> {
    return this.request<Document>('GET', `/documents/${id}`);
  }

  async deleteDocument(id: string): Promise<void> {
    return this.request<void>('DELETE', `/documents/${id}`);
  }

  async getDocumentChunks(id: string): Promise<Chunk[]> {
    return this.request<Chunk[]>('GET', `/documents/${id}/chunks`);
  }

  // Search
  async search(
    query: string,
    limit = 5,
    threshold = 0.7
  ): Promise<SearchResult[]> {
    return this.request<SearchResult[]>('POST', '/search', {
      query,
      limit,
      threshold,
    });
  }

  // Chat
  async chat(
    messages: ChatMessage[],
    useRAG = true
  ): Promise<ChatResponse> {
    return this.request<ChatResponse>('POST', '/chat', {
      messages,
      use_rag: useRAG,
    });
  }

  // Health check
  async health(): Promise<{ status: string }> {
    return this.request<{ status: string }>('GET', '/health');
  }
}

export const api = new APIClient();
