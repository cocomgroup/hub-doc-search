<script lang="ts">
  import { api, type SearchResult } from '$lib/api';

  let query = '';
  let results: SearchResult[] = [];
  let loading = false;
  let error = '';
  let searched = false;

  // Search options
  let limit = 5;
  let threshold = 0.7;

  async function search() {
    if (!query.trim() || loading) return;

    loading = true;
    error = '';
    searched = true;

    try {
      results = await api.search(query.trim(), limit, threshold);
    } catch (e) {
      error = e instanceof Error ? e.message : 'Search failed';
      results = [];
    } finally {
      loading = false;
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      search();
    }
  }
</script>

<svelte:head>
  <title>Search - RAG</title>
</svelte:head>

<div class="search-page">
  <div class="search-section card">
    <h2>Semantic Search</h2>
    <p class="description">
      Search across your documents using natural language. 
      Results are ranked by semantic similarity.
    </p>

    <div class="search-form">
      <div class="search-input">
        <input
          type="text"
          bind:value={query}
          on:keydown={handleKeydown}
          placeholder="Enter your search query..."
          disabled={loading}
        />
        <button class="primary" on:click={search} disabled={loading || !query.trim()}>
          {loading ? 'Searching...' : 'Search'}
        </button>
      </div>

      <div class="options">
        <label>
          <span>Results:</span>
          <input type="number" bind:value={limit} min="1" max="20" />
        </label>
        <label>
          <span>Min similarity:</span>
          <input
            type="number"
            bind:value={threshold}
            min="0"
            max="1"
            step="0.05"
          />
        </label>
      </div>
    </div>
  </div>

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if searched}
    <div class="results-section">
      <h3>Results {#if results.length > 0}({results.length}){/if}</h3>

      {#if results.length === 0}
        <p class="no-results">
          No results found. Try adjusting your query or lowering the similarity threshold.
        </p>
      {:else}
        <div class="results">
          {#each results as result, i}
            <div class="result card">
              <div class="result-header">
                <span class="rank">#{i + 1}</span>
                <div class="similarity-bar">
                  <div
                    class="similarity-fill"
                    style="width: {result.similarity * 100}%"
                  ></div>
                  <span class="similarity-value">
                    {(result.similarity * 100).toFixed(1)}%
                  </span>
                </div>
              </div>
              <p class="result-content">{result.content}</p>
              <div class="result-meta">
                <span>Document: {result.document_id.slice(0, 8)}...</span>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .search-page {
    display: flex;
    flex-direction: column;
    gap: 2rem;
  }

  .search-section h2 {
    margin: 0 0 0.5rem;
  }

  .description {
    color: var(--text-secondary);
    margin: 0 0 1.5rem;
  }

  .search-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .search-input {
    display: flex;
    gap: 1rem;
  }

  .search-input input {
    flex: 1;
  }

  .options {
    display: flex;
    gap: 2rem;
  }

  .options label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    color: var(--text-secondary);
  }

  .options input {
    width: 80px;
  }

  .results-section h3 {
    margin: 0 0 1rem;
  }

  .no-results {
    color: var(--text-secondary);
    text-align: center;
    padding: 2rem;
  }

  .results {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .result-header {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-bottom: 0.75rem;
  }

  .rank {
    font-weight: 600;
    color: var(--accent);
    font-size: 0.875rem;
  }

  .similarity-bar {
    flex: 1;
    height: 20px;
    background: var(--bg-tertiary);
    border-radius: 10px;
    position: relative;
    overflow: hidden;
  }

  .similarity-fill {
    height: 100%;
    background: linear-gradient(90deg, var(--accent), var(--accent-hover));
    border-radius: 10px;
    transition: width 0.3s ease;
  }

  .similarity-value {
    position: absolute;
    right: 8px;
    top: 50%;
    transform: translateY(-50%);
    font-size: 0.75rem;
    font-weight: 600;
  }

  .result-content {
    margin: 0;
    white-space: pre-wrap;
    font-size: 0.9rem;
  }

  .result-meta {
    margin-top: 0.75rem;
    font-size: 0.75rem;
    color: var(--text-secondary);
  }
</style>
