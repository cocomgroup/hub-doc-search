<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Collection, type Document } from '$lib/api';

  let collections: Collection[] = [];
  let loading = false;
  let error = '';

  // New collection form
  let showForm = false;
  let name = '';
  let description = '';
  let creating = false;

  // Selected collection
  let selectedCollection: Collection | null = null;
  let collectionDocuments: Document[] = [];
  let loadingDocs = false;

  onMount(() => {
    loadCollections();
  });

  async function loadCollections() {
    loading = true;
    error = '';
    try {
      collections = await api.listCollections();
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to load collections';
      collections = [];
    } finally {
      loading = false;
    }
  }

  async function createCollection() {
    if (!name.trim() || creating) return;

    creating = true;
    error = '';

    try {
      const col = await api.createCollection(name.trim(), description.trim());
      collections = [col, ...collections];
      name = '';
      description = '';
      showForm = false;
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to create collection';
    } finally {
      creating = false;
    }
  }

  async function selectCollection(col: Collection) {
    if (selectedCollection?.id === col.id) {
      selectedCollection = null;
      collectionDocuments = [];
      return;
    }

    selectedCollection = col;
    loadingDocs = true;
    try {
      collectionDocuments = await api.getCollectionDocuments(col.id);
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to load documents';
    } finally {
      loadingDocs = false;
    }
  }

  async function deleteCollection(id: string) {
    if (!confirm('Are you sure? Documents in this collection will be orphaned.')) return;

    try {
      await api.deleteCollection(id);
      collections = collections.filter(c => c.id !== id);
      if (selectedCollection?.id === id) {
        selectedCollection = null;
        collectionDocuments = [];
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to delete collection';
    }
  }

  function formatDate(dateStr: string) {
    return new Date(dateStr).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  }
</script>

<svelte:head>
  <title>Collections - RAG</title>
</svelte:head>

<div class="collections-page">
  <div class="header-row">
    <h2>Collections</h2>
    <button class="primary" on:click={() => showForm = !showForm}>
      {showForm ? 'Cancel' : '+ New Collection'}
    </button>
  </div>

  {#if showForm}
    <div class="card form-card">
      <h3>Create New Collection</h3>
      <div class="form">
        <input
          type="text"
          bind:value={name}
          placeholder="Collection name"
          disabled={creating}
        />
        <textarea
          bind:value={description}
          placeholder="Description (optional)"
          disabled={creating}
          rows="3"
        ></textarea>
        <button
          class="primary"
          on:click={createCollection}
          disabled={creating || !name.trim()}
        >
          {creating ? 'Creating...' : 'Create Collection'}
        </button>
      </div>
    </div>
  {/if}

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading}
    <p class="loading-text">Loading collections...</p>
  {:else if collections.length === 0}
    <p class="empty-text">No collections yet. Create one to organize your documents.</p>
  {:else}
    <div class="collections-grid">
      {#each collections as col}
        <div
          class="collection-card card"
          class:selected={selectedCollection?.id === col.id}
          on:click={() => selectCollection(col)}
          on:keydown={(e) => e.key === 'Enter' && selectCollection(col)}
          role="button"
          tabindex="0"
        >
          <div class="col-header">
            <h3>{col.name}</h3>
            <button
              class="delete-btn"
              on:click|stopPropagation={() => deleteCollection(col.id)}
              title="Delete collection"
            >
              ×
            </button>
          </div>
          {#if col.description}
            <p class="col-description">{col.description}</p>
          {/if}
          <div class="col-meta">
            Created {formatDate(col.created_at)}
          </div>
        </div>
      {/each}
    </div>
  {/if}

  {#if selectedCollection}
    <div class="documents-section card">
      <h3>Documents in "{selectedCollection.name}"</h3>

      {#if loadingDocs}
        <p class="loading-text">Loading documents...</p>
      {:else if collectionDocuments.length === 0}
        <p class="empty-text">No documents in this collection yet.</p>
      {:else}
        <div class="doc-list">
          {#each collectionDocuments as doc}
            <div class="doc-item">
              <span class="doc-title">{doc.title}</span>
              <span class="doc-date">{formatDate(doc.created_at)}</span>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .collections-page {
    display: grid;
    gap: 1.5rem;
  }

  .header-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .header-row h2 {
    margin: 0;
  }

  .form-card h3 {
    margin: 0 0 1rem;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .collections-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 1rem;
  }

  .collection-card {
    cursor: pointer;
    transition: all 0.2s;
  }

  .collection-card:hover {
    border-color: var(--accent);
  }

  .collection-card.selected {
    border-color: var(--accent);
    background: rgba(99, 102, 241, 0.1);
  }

  .col-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }

  .col-header h3 {
    margin: 0;
    font-size: 1.1rem;
  }

  .delete-btn {
    background: transparent;
    color: var(--text-secondary);
    padding: 0;
    width: 24px;
    height: 24px;
    font-size: 1.25rem;
    line-height: 1;
    border-radius: 4px;
    flex-shrink: 0;
  }

  .delete-btn:hover {
    background: var(--error);
    color: white;
  }

  .col-description {
    color: var(--text-secondary);
    font-size: 0.875rem;
    margin: 0.5rem 0;
  }

  .col-meta {
    font-size: 0.75rem;
    color: var(--text-secondary);
    margin-top: 0.5rem;
  }

  .documents-section {
    margin-top: 1rem;
  }

  .documents-section h3 {
    margin: 0 0 1rem;
  }

  .doc-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .doc-item {
    display: flex;
    justify-content: space-between;
    padding: 0.75rem;
    background: rgba(255, 255, 255, 0.02);
    border-radius: 4px;
  }

  .doc-title {
    font-weight: 500;
  }

  .doc-date {
    color: var(--text-secondary);
    font-size: 0.875rem;
  }

  .loading-text,
  .empty-text {
    color: var(--text-secondary);
    text-align: center;
    padding: 2rem;
  }
</style>
