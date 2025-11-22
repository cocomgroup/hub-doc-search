
export interface Document {
  id: string;
  title: string;
  content: string;
  category: string;
  relevance: number;
  s3_path: string;
  created_at: string;
  connections?: string[];
}

export interface SearchRequest {
  query: string;
  filters?: string[];
  max_results?: number;
}

export interface SearchResponse {
  results: Document[];
  total_results: number;
  query_time_ms: number;
  graph_data?: GraphData;
}

export interface GraphData {
  nodes: GraphNode[];
  edges: GraphEdge[];
}

export interface GraphNode {
  id: string;
  label: string;
  type: string;
  color: string;
  size: number;
  x?: number;
  y?: number;
}

export interface GraphEdge {
  from: string;
  to: string;
  label?: string;
  weight: number;
}

export interface AWSServiceNode {
  id: string;
  label: string;
  type: string;
  x: number;
  y: number;
  color: string;
}

export interface AWSServiceEdge {
  from: string;
  to: string;
  label: string;
}