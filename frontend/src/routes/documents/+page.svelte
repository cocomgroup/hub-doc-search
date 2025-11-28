<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Document } from '$lib/api';

  let documents: Document[] = [];
  let loading = true;
  let error = '';

  // New document form
  let title = '';
  let content = '';
  let uploading = false;
  let uploadError = '';

  // Selected document
  let selectedDoc: Document | null = null;

  onMount(async () => {
    await loadDocuments();
  });

  async function loadDocuments() {
    loading = true;
    error = '';
    try {
      documents = await api.listDocuments();
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to load documents';
    } finally {
      loading = false;
    }
  }

  async function uploadDocument() {
    if (!title.trim() || !content.trim() || uploading) return;

    uploading = true;
    uploadError = '';

    try {
      const doc = await api.ingestDocument(title.trim(), content.trim());
      documents = [doc, ...documents];
      title = '';
      content = '';
    } catch (e) {
      uploadError = e instanceof Error ? e.message : 'Failed to upload document';
    } finally {
      uploading = false;
    }
  }

  async function deleteDocument(id: string) {
    if (!confirm('Are you sure you want to delete this document?')) return;

    try {
      await api.deleteDocument(id);
      documents = documents.filter(d => d.id !== id);
      if (selectedDoc?.id === id) {
        selectedDoc = null;
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to delete document';
    }
  }

  function selectDocument(doc: Document) {
    selectedDoc = selectedDoc?.id === doc.id ? null : doc;
  }

  function formatDate(dateStr: string) {
    return new Date(dateStr).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }

  function truncate(text: string, length: number) {
    return text.length > length ? text.slice(0, length) + '...' : text;
  }
</script>

<svelte:head>
  <title>Documents - RAG</title>
</svelte:head>

<div class="documents-page">
  <div class="upload-section card">
    <h2>Upload Document</h2>
    <div class="form">
      <input
        type="text"
        bind:value={title}
        placeholder="Document title"
        disabled={uploading}
      />
      <textarea
        bind:value={content}
        placeholder="Paste your document content here..."
        disabled={uploading}
        rows="6"
      />
      {#if uploadError}
        <div class="error">{uploadError}</div>
      {/if}
      <button
        class="primary"
        on:click={uploadDocument}
        disabled={uploading || !title.trim() || !content.trim()}
      >
        {uploading ? 'Uploading...' : 'Upload & Index'}
      </button>
    </div>
  </div>

  <div class="documents-section">
    <h2>Your Documents</h2>

    {#if loading}
      <p class="loading-text">Loading documents...</p>
    {:else if error}
      <div class="error">{error}</div>
    {:else if documents.length === 0}
      <p class="empty-text">No documents yet. Upload your first document above.</p>
    {:else}
      <div class="documents-grid">
        {#each documents as doc}
          <div
            class="document-card card"
            class:selected={selectedDoc?.id === doc.id}
            on:click={() => selectDocument(doc)}
            on:keydown={(e) => e.key === 'Enter' && selectDocument(doc)}
            role="button"
            tabindex="0"
          >
            <div class="doc-header">
              <h3>{doc.title}</h3>
              <button
                class="delete-btn"
                on:click|stopPropagation={() => deleteDocument(doc.id)}
                title="Delete document"
              >
                ×
              </button>
            </div>
            <p class="preview">{truncate(doc.content, 150)}</p>
            <div class="doc-meta">
              <span>{formatDate(doc.created_at)}</span>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  {#if selectedDoc}
    <div class="document-detail card">
      <h3>{selectedDoc.title}</h3>
      <div class="detail-content">
        {selectedDoc.content}
      </div>
    </div>
  {/if}
</div>

<style>
  .documents-page {
    display: grid;
    gap: 2rem;
  }

  .upload-section h2,
  .documents-section h2 {
    margin: 0 0 1rem;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .documents-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 1rem;
  }

  .document-card {
    cursor: pointer;
    transition: all 0.2s;
  }

  .document-card:hover {
    border-color: var(--accent);
  }

  .document-card.selected {
    border-color: var(--accent);
    background: rgba(99, 102, 241, 0.1);
  }

  .doc-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }

  .doc-header h3 {
    margin: 0;
    font-size: 1rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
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

  .preview {
    color: var(--text-secondary);
    font-size: 0.875rem;
    margin: 0.75rem 0;
  }

  .doc-meta {
    font-size: 0.75rem;
    color: var(--text-secondary);
  }

  .loading-text,
  .empty-text {
    color: var(--text-secondary);
    text-align: center;
    padding: 2rem;
  }

  .document-detail {
    max-height: 400px;
    overflow-y: auto;
  }

  .document-detail h3 {
    margin: 0 0 1rem;
  }

  .detail-content {
    white-space: pre-wrap;
    font-size: 0.875rem;
    color: var(--text-secondary);
  }
</style>
