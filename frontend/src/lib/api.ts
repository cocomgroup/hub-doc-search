// In production, API calls go through the same origin (ALB routes /api to backend)
// In development, Vite proxies /api to localhost:8080
const API_BASE = '/api';

export interface Document {
  id: string;
  title: string;
  content: string;
  metadata: Record<string, unknown>;
  s3_key?: string;
  s3_bucket?: string;
  source_type?: string;
  source_url?: string;
  content_type?: string;
  file_size?: number;
  collection_id?: string;
  created_at: string;
}

export interface Collection {
  id: string;
  name: string;
  description: string;
  metadata: Record<string, unknown>;
  created_at: string;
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
  message: string;
  sources?: SearchResult[];
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Request failed' }));
    throw new Error(error.error || `HTTP ${response.status}`);
  }

  return response.json();
}

export const api = {
  // Documents
  async listDocuments(limit = 20, offset = 0): Promise<Document[]> {
    return request(`/documents?limit=${limit}&offset=${offset}`);
  },

  async getDocument(id: string): Promise<Document> {
    return request(`/documents/${id}`);
  },

  async ingestDocument(title: string, content: string, metadata?: Record<string, unknown>): Promise<Document> {
    return request('/documents', {
      method: 'POST',
      body: JSON.stringify({ title, content, metadata }),
    });
  },

  async ingestFromUrl(url: string, collectionId?: string): Promise<Document> {
    return request('/documents/url', {
      method: 'POST',
      body: JSON.stringify({ url, collection_id: collectionId }),
    });
  },

  async uploadFile(file: File, collectionId?: string): Promise<Document> {
    const formData = new FormData();
    formData.append('file', file);
    if (collectionId) {
      formData.append('collection_id', collectionId);
    }

    const response = await fetch(`${API_BASE}/documents/upload`, {
      method: 'POST',
      body: formData,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Upload failed' }));
      throw new Error(error.error || `HTTP ${response.status}`);
    }

    return response.json();
  },

  async deleteDocument(id: string): Promise<void> {
    await fetch(`${API_BASE}/documents/${id}`, { method: 'DELETE' });
  },

  async getDocumentChunks(id: string): Promise<unknown[]> {
    return request(`/documents/${id}/chunks`);
  },

  async getRelatedDocuments(id: string, type?: string): Promise<Document[]> {
    const params = type ? `?type=${type}` : '';
    return request(`/documents/${id}/related${params}`);
  },

  // Collections
  async listCollections(): Promise<Collection[]> {
    return request('/collections');
  },

  async getCollection(id: string): Promise<Collection> {
    return request(`/collections/${id}`);
  },

  async createCollection(name: string, description?: string, metadata?: Record<string, unknown>): Promise<Collection> {
    return request('/collections', {
      method: 'POST',
      body: JSON.stringify({ name, description, metadata }),
    });
  },

  async deleteCollection(id: string): Promise<void> {
    await fetch(`${API_BASE}/collections/${id}`, { method: 'DELETE' });
  },

  async getCollectionDocuments(id: string): Promise<Document[]> {
    return request(`/collections/${id}/documents`);
  },

  // Search
  async search(query: string, limit = 5, threshold = 0.7, collectionId?: string): Promise<SearchResult[]> {
    return request('/search', {
      method: 'POST',
      body: JSON.stringify({ query, limit, threshold, collection_id: collectionId }),
    });
  },

  // Chat
  async chat(messages: ChatMessage[], useRAG = true, collectionId?: string): Promise<ChatResponse> {
    return request('/chat', {
      method: 'POST',
      body: JSON.stringify({ messages, use_rag: useRAG, collection_id: collectionId }),
    });
  },
};
