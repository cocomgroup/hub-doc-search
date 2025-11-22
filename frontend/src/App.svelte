
<script lang="ts">
  import { onMount } from 'svelte';
  import type { SearchResponse, Document } from './types';
  import { apiClient } from './api';
  import GraphVisualization from './GraphVisualization.svelte';
  import ArchitectureVisualization from './ArchitectureVisualization.svelte';

  let searchQuery = '';
  let searchResults: SearchResponse | null = null;
  let loading = false;
  let error: string | null = null;
  let backendStatus: 'connected' | 'disconnected' | 'checking' = 'checking';
  let animateFlow = false;
  let activeTab: 'architecture' | 'results' = 'architecture';

  onMount(async () => {
    try {
      await apiClient.healthCheck();
      backendStatus = 'connected';
    } catch (err) {
      backendStatus = 'disconnected';
      console.error('Backend connection failed:', err);
    }
  });

  async function handleSearch() {
    if (!searchQuery.trim()) return;

    loading = true;
    error = null;
    animateFlow = true;

    try {
      const response = await apiClient.search({
        query: searchQuery,
        max_results: 10,
      });
      
      searchResults = response;
      activeTab = 'results';
    } catch (err) {
      error = 'Failed to perform search. Please check if the backend is running.';
      console.error('Search error:', err);
    } finally {
      loading = false;
      setTimeout(() => { animateFlow = false; }, 4000);
    }
  }

  function handleKeyPress(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      handleSearch();
    }
  }

  function getCategoryColor(category: string): string {
    const colors: Record<string, string> = {
      'Serverless': '#95E1D3',
      'Database': '#AA96DA',
      'Search': '#F38181',
      'AI/ML': '#A8D8EA',
      'Storage': '#FCBAD3',
    };
    return colors[category] || '#999';
  }

  function formatDate(dateString: string): string {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric'
    });
  }
</script>

<main>
  <header>
    <div class="header-content">
      <div class="title-section">
        <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="12" x2="16" y2="12"></line>
          <line x1="12" y1="12" x2="8" y2="16"></line>
        </svg>
        <h1>AWS Document Search</h1>
      </div>
      <div class="status-badge {backendStatus}">
        <span class="status-dot"></span>
        {backendStatus === 'connected' ? 'Backend Connected' : 
         backendStatus === 'disconnected' ? 'Backend Offline' : 
         'Checking...'}
      </div>
    </div>
    <p class="subtitle">
      Graph-based document search powered by OpenSearch, Neptune, and Bedrock
    </p>
  </header>

  <section class="search-section">
    <div class="search-container">
      <input
        type="text"
        bind:value={searchQuery}
        on:keypress={handleKeyPress}
        placeholder="Search for AWS documentation, guides, tutorials..."
        class="search-input"
        disabled={loading}
      />
      <button 
        on:click={handleSearch} 
        class="search-button"
        disabled={loading || !searchQuery.trim()}
      >
        {#if loading}
          <span class="spinner"></span>
          Searching...
        {:else}
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8"></circle>
            <path d="m21 21-4.35-4.35"></path>
          </svg>
          Search
        {/if}
      </button>
    </div>
    {#if error}
      <div class="error-message">{error}</div>
    {/if}
  </section>

  <section class="tabs">
    <button 
      class="tab {activeTab === 'architecture' ? 'active' : ''}"
      on:click={() => activeTab = 'architecture'}
    >
      Architecture
    </button>
    <button 
      class="tab {activeTab === 'results' ? 'active' : ''}"
      on:click={() => activeTab = 'results'}
      disabled={!searchResults}
    >
      Results {searchResults ? `(${searchResults.total_results})` : ''}
    </button>
  </section>

  {#if activeTab === 'architecture'}
    <section class="visualization-section">
      <ArchitectureVisualization animateFlow={animateFlow} />
      
      <div class="service-cards">
        <div class="service-card">
          <div class="service-icon" style="background: #4ECDC4;">⚡</div>
          <h3>API Gateway</h3>
          <p>REST API endpoint for search requests with rate limiting and authentication</p>
        </div>
        <div class="service-card">
          <div class="service-icon" style="background: #F38181;">🔍</div>
          <h3>OpenSearch</h3>
          <p>Vector similarity search with k-NN algorithms for semantic matching</p>
        </div>
        <div class="service-card">
          <div class="service-icon" style="background: #AA96DA;">🕸️</div>
          <h3>Neptune</h3>
          <p>Graph database storing document relationships and metadata connections</p>
        </div>
        <div class="service-card">
          <div class="service-icon" style="background: #A8D8EA;">🤖</div>
          <h3>Bedrock</h3>
          <p>AI-powered embeddings generation using foundation models</p>
        </div>
      </div>
    </section>
  {/if}

  {#if activeTab === 'results' && searchResults}
    <section class="results-section">
      <div class="results-header">
        <h2>Search Results</h2>
        <div class="results-meta">
          Found {searchResults.total_results} documents in {searchResults.query_time_ms.toFixed(2)}ms
        </div>
      </div>

      <div class="results-grid">
        <div class="results-list">
          {#each searchResults.results as doc}
            <article class="document-card">
              <div class="document-header">
                <div>
                  <h3>{doc.title}</h3>
                  <div class="document-meta">
                    <span class="category" style="background: {getCategoryColor(doc.category)};">
                      {doc.category}
                    </span>
                    <span class="date">{formatDate(doc.created_at)}</span>
                  </div>
                </div>
                <div class="relevance-score">
                  <div class="score-label">Relevance</div>
                  <div class="score-value">{(doc.relevance * 100).toFixed(0)}%</div>
                </div>
              </div>
              <p class="document-content">{doc.content}</p>
              <div class="document-footer">
                <span class="s3-path">📄 {doc.s3_path}</span>
              </div>
            </article>
          {/each}
        </div>

        {#if searchResults.graph_data}
          <div class="graph-panel">
            <GraphVisualization 
              nodes={searchResults.graph_data.nodes} 
              edges={searchResults.graph_data.edges}
              title="Document Relationships"
            />
          </div>
        {/if}
      </div>
    </section>
  {/if}

  <footer>
    <div class="footer-content">
      <p>Built with TypeScript, Svelte, and Go • AWS Services: OpenSearch, Neptune, Bedrock, S3</p>
      <p class="tech-stack">Backend: Go 1.21+ • Frontend: Svelte + TypeScript • API: REST</p>
    </div>
  </footer>
</main>

<style>
  :global(*) {
    box-sizing: border-box;
  }

  main {
    max-width: 1400px;
    margin: 0 auto;
    padding: 20px;
  }

  header {
    background: white;
    padding: 30px;
    border-radius: 12px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    margin-bottom: 20px;
  }

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }

  .title-section {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .title-section svg {
    color: #4ECDC4;
  }

  h1 {
    margin: 0;
    color: #333;
    font-size: 28px;
  }

  .subtitle {
    color: #666;
    margin: 0;
    font-size: 16px;
  }

  .status-badge {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 500;
  }

  .status-badge.connected {
    background: #d4edda;
    color: #155724;
  }

  .status-badge.disconnected {
    background: #f8d7da;
    color: #721c24;
  }

  .status-badge.checking {
    background: #fff3cd;
    color: #856404;
  }

  .status-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentColor;
  }

  .search-section {
    background: white;
    padding: 20px;
    border-radius: 12px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    margin-bottom: 20px;
  }

  .search-container {
    display: flex;
    gap: 12px;
  }

  .search-input {
    flex: 1;
    padding: 14px 18px;
    border: 2px solid #e0e0e0;
    border-radius: 8px;
    font-size: 16px;
    transition: border-color 0.2s;
  }

  .search-input:focus {
    outline: none;
    border-color: #4ECDC4;
  }

  .search-input:disabled {
    background: #f5f5f5;
    cursor: not-allowed;
  }

  .search-button {
    padding: 14px 28px;
    background: #4ECDC4;
    color: white;
    border: none;
    border-radius: 8px;
    font-size: 16px;
    font-weight: 600;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 8px;
    transition: background 0.2s;
  }

  .search-button:hover:not(:disabled) {
    background: #3db9ad;
  }

  .search-button:disabled {
    background: #ccc;
    cursor: not-allowed;
  }

  .spinner {
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: white;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .error-message {
    margin-top: 12px;
    padding: 12px;
    background: #f8d7da;
    color: #721c24;
    border-radius: 6px;
    border: 1px solid #f5c6cb;
  }

  .tabs {
    display: flex;
    gap: 8px;
    margin-bottom: 20px;
  }

  .tab {
    padding: 12px 24px;
    background: white;
    border: 2px solid #e0e0e0;
    border-radius: 8px;
    font-size: 16px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s;
  }

  .tab:hover:not(:disabled) {
    border-color: #4ECDC4;
  }

  .tab.active {
    background: #4ECDC4;
    color: white;
    border-color: #4ECDC4;
  }

  .tab:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .visualization-section {
    margin-bottom: 20px;
  }

  .service-cards {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 16px;
    margin-top: 20px;
  }

  .service-card {
    background: white;
    padding: 20px;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .service-icon {
    width: 48px;
    height: 48px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 24px;
    margin-bottom: 12px;
  }

  .service-card h3 {
    margin: 0 0 8px 0;
    color: #333;
    font-size: 18px;
  }

  .service-card p {
    margin: 0;
    color: #666;
    font-size: 14px;
    line-height: 1.5;
  }

  .results-section {
    background: white;
    padding: 24px;
    border-radius: 12px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  .results-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
    padding-bottom: 16px;
    border-bottom: 2px solid #e0e0e0;
  }

  .results-header h2 {
    margin: 0;
    color: #333;
    font-size: 24px;
  }

  .results-meta {
    color: #666;
    font-size: 14px;
  }

  .results-grid {
    display: grid;
    grid-template-columns: 1fr 400px;
    gap: 20px;
  }

  .results-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .document-card {
    padding: 20px;
    border: 1px solid #e0e0e0;
    border-radius: 8px;
    background: #fafafa;
    transition: box-shadow 0.2s;
  }

  .document-card:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .document-header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 12px;
  }

  .document-card h3 {
    margin: 0 0 8px 0;
    color: #333;
    font-size: 18px;
  }

  .document-meta {
    display: flex;
    gap: 12px;
    align-items: center;
  }

  .category {
    padding: 4px 12px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 500;
    color: white;
  }

  .date {
    color: #666;
    font-size: 13px;
  }

  .relevance-score {
    text-align: right;
  }

  .score-label {
    font-size: 12px;
    color: #666;
    margin-bottom: 4px;
  }

  .score-value {
    font-size: 24px;
    font-weight: bold;
    color: #4ECDC4;
  }

  .document-content {
    color: #555;
    line-height: 1.6;
    margin: 0 0 12px 0;
  }

  .document-footer {
    padding-top: 12px;
    border-top: 1px solid #e0e0e0;
  }

  .s3-path {
    font-size: 12px;
    color: #888;
    font-family: monospace;
  }

  .graph-panel {
    position: sticky;
    top: 20px;
    height: fit-content;
  }

  footer {
    margin-top: 40px;
    padding: 24px;
    background: white;
    border-radius: 12px;
    text-align: center;
  }

  .footer-content p {
    margin: 8px 0;
    color: #666;
    font-size: 14px;
  }

  .tech-stack {
    font-size: 12px;
    color: #999;
  }

  @media (max-width: 1200px) {
    .results-grid {
      grid-template-columns: 1fr;
    }

    .graph-panel {
      position: static;
    }
  }

  @media (max-width: 768px) {
    main {
      padding: 12px;
    }

    .search-container {
      flex-direction: column;
    }

    .service-cards {
      grid-template-columns: 1fr;
    }
  }
</style>