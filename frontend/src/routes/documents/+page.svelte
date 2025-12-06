<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Document } from '$lib/api';

  let documents: Document[] = [];
  let loading = false;
  let error = '';

  // Tab state
  let activeTab = 'external';

  // URL upload form
  let documentUrl = '';
  let uploading = false;
  let uploadError = '';

  // File upload
  let fileInput: HTMLInputElement;
  let selectedFile: File | null = null;

  // External sources (OneDrive/SharePoint)
  let msAccessToken = '';
  let externalSource = 'onedrive';
  let externalFiles: any[] = [];
  let sharePointSites: any[] = [];
  let selectedSiteId = '';
  let folderPath = '';
  let loadingExternal = false;
  let externalError = '';

  // Selected document
  let selectedDoc: Document | null = null;

  onMount(() => {
    loadDocuments();
  });

  async function loadDocuments() {
    loading = true;
    error = '';
    try {
      documents = await api.listDocuments();
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to load documents';
      documents = [];
    } finally {
      loading = false;
    }
  }

  // URL upload
  async function uploadFromUrl() {
    if (!documentUrl.trim() || uploading) return;

    uploading = true;
    uploadError = '';

    try {
      const doc = await api.ingestFromUrl(documentUrl.trim());
      documents = [doc, ...documents];
      documentUrl = '';
    } catch (e) {
      uploadError = e instanceof Error ? e.message : 'Failed to fetch document from URL';
    } finally {
      uploading = false;
    }
  }

  // File upload
  function handleFileSelect(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      selectedFile = input.files[0];
    }
  }

  async function uploadFile() {
    if (!selectedFile || uploading) return;

    uploading = true;
    uploadError = '';

    try {
      const doc = await api.uploadFile(selectedFile);
      documents = [doc, ...documents];
      selectedFile = null;
      if (fileInput) fileInput.value = '';
    } catch (e) {
      uploadError = e instanceof Error ? e.message : 'Failed to upload file';
    } finally {
      uploading = false;
    }
  }

  // External source functions
  async function connectMicrosoft() {
    try {
      const redirectUri = window.location.origin + '/auth/callback';
      const response = await fetch(`/api/auth/microsoft?redirect_uri=${encodeURIComponent(redirectUri)}`);
      const data = await response.json();
      
      const popup = window.open(data.auth_url, 'Microsoft Auth', 'width=600,height=700');
      
      window.addEventListener('message', async (event) => {
        if (event.data.type === 'oauth_callback' && event.data.code) {
          const tokenResponse = await fetch('/api/auth/microsoft/callback', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ code: event.data.code, redirect_uri: redirectUri })
          });
          const tokenData = await tokenResponse.json();
          msAccessToken = tokenData.access_token;
          popup?.close();
          
          if (externalSource === 'sharepoint') {
            await loadSharePointSites();
          } else {
            await loadExternalFiles();
          }
        }
      });
    } catch (e) {
      externalError = e instanceof Error ? e.message : 'Failed to connect to Microsoft';
    }
  }

  async function loadSharePointSites() {
    if (!msAccessToken) return;
    loadingExternal = true;
    externalError = '';
    try {
      const response = await fetch('/api/external/sharepoint/sites', {
        headers: { 'X-Access-Token': msAccessToken }
      });
      sharePointSites = await response.json();
    } catch (e) {
      externalError = e instanceof Error ? e.message : 'Failed to load SharePoint sites';
    } finally {
      loadingExternal = false;
    }
  }

  async function loadExternalFiles() {
    if (!msAccessToken) return;
    loadingExternal = true;
    externalError = '';
    externalFiles = [];

    try {
      let url = '';
      if (externalSource === 'onedrive') {
        url = `/api/external/onedrive/files?path=${encodeURIComponent(folderPath)}`;
      } else {
        if (!selectedSiteId) {
          loadingExternal = false;
          return;
        }
        url = `/api/external/sharepoint/files?site_id=${selectedSiteId}&path=${encodeURIComponent(folderPath)}`;
      }

      const response = await fetch(url, {
        headers: { 'X-Access-Token': msAccessToken }
      });
      externalFiles = await response.json();
    } catch (e) {
      externalError = e instanceof Error ? e.message : 'Failed to load files';
    } finally {
      loadingExternal = false;
    }
  }

  async function importExternalFile(file: any) {
    uploading = true;
    uploadError = '';

    try {
      const response = await fetch('/api/external/import', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          source: externalSource,
          item_id: file.id,
          site_id: externalSource === 'sharepoint' ? selectedSiteId : undefined,
          access_token: msAccessToken
        })
      });

      if (!response.ok) {
        const err = await response.json();
        throw new Error(err.error || 'Import failed');
      }

      const doc = await response.json();
      documents = [doc, ...documents];
      alert(`Successfully imported: ${file.name}`);
    } catch (e) {
      uploadError = e instanceof Error ? e.message : 'Failed to import file';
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

  function formatFileSize(bytes: number) {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  }
</script>

<svelte:head>
  <title>Documents - RAG</title>
</svelte:head>

<div class="documents-page">
  <div class="upload-section card">
    <h2>Add Document</h2>
    
    <!-- Tabs -->
    <div class="tabs">
      <button 
        type="button"
        class="tab-btn"
        style="background-color: {activeTab === 'external' ? '#6366f1' : 'transparent'}; color: {activeTab === 'external' ? 'white' : '#a0a0c0'};"
        on:click={() => { activeTab = 'external'; }}
      >
        ☁️ OneDrive / SharePoint
      </button>
      <button 
        type="button"
        class="tab-btn"
        style="background-color: {activeTab === 'file' ? '#6366f1' : 'transparent'}; color: {activeTab === 'file' ? 'white' : '#a0a0c0'};"
        on:click={() => { activeTab = 'file'; }}
      >
        📄 Upload File
      </button>
      <button 
        type="button"
        class="tab-btn"
        style="background-color: {activeTab === 'url' ? '#6366f1' : 'transparent'}; color: {activeTab === 'url' ? 'white' : '#a0a0c0'};"
        on:click={() => { activeTab = 'url'; }}
      >
        🔗 Upload from URL
      </button>
    </div>

    <!-- External Tab Content -->
    {#if activeTab === 'external'}
      <div class="form">
        <div class="source-selector">
          <label class="radio-label">
            <input 
              type="radio" 
              name="externalSource" 
              value="onedrive" 
              checked={externalSource === 'onedrive'}
              on:change={() => { externalSource = 'onedrive'; }}
            />
            <span class="radio-circle"></span>
            OneDrive
          </label>
          <label class="radio-label">
            <input 
              type="radio" 
              name="externalSource" 
              value="sharepoint" 
              checked={externalSource === 'sharepoint'}
              on:change={() => { externalSource = 'sharepoint'; }}
            />
            <span class="radio-circle"></span>
            SharePoint
          </label>
        </div>

        {#if !msAccessToken}
          <button class="primary" on:click={connectMicrosoft}>
            🔐 Connect to Microsoft
          </button>
          <p class="hint">You'll be redirected to sign in with your Microsoft account</p>
        {:else}
          <div class="connected-status">
            ✅ Connected to Microsoft
          </div>

          {#if externalSource === 'sharepoint' && sharePointSites.length > 0}
            <select bind:value={selectedSiteId} on:change={loadExternalFiles}>
              <option value="">Select a SharePoint site...</option>
              {#each sharePointSites as site}
                <option value={site.id}>{site.displayName || site.name}</option>
              {/each}
            </select>
          {/if}

          <div class="folder-nav">
            <input
              type="text"
              bind:value={folderPath}
              placeholder="Folder path (e.g., Documents/Reports)"
            />
            <button on:click={loadExternalFiles} disabled={loadingExternal}>
              {loadingExternal ? 'Loading...' : 'Browse'}
            </button>
          </div>

          {#if externalError}
            <div class="error">{externalError}</div>
          {/if}

          {#if externalFiles.length > 0}
            <div class="external-files">
              {#each externalFiles as file}
                <div class="external-file">
                  <span class="file-icon">
                    {file.folder ? '📁' : '📄'}
                  </span>
                  <span class="file-name">{file.name}</span>
                  {#if !file.folder}
                    <span class="file-size">{formatFileSize(file.size)}</span>
                    <button
                      class="import-btn"
                      on:click={() => importExternalFile(file)}
                      disabled={uploading}
                    >
                      Import
                    </button>
                  {:else}
                    <button
                      class="browse-btn"
                      on:click={() => { folderPath = folderPath ? `${folderPath}/${file.name}` : file.name; loadExternalFiles(); }}
                    >
                      Open
                    </button>
                  {/if}
                </div>
              {/each}
            </div>
          {:else if !loadingExternal}
            <p class="empty-text">No files found. Try browsing a different folder.</p>
          {/if}
        {/if}

        {#if uploadError}
          <div class="error">{uploadError}</div>
        {/if}
      </div>
    {/if}

    <!-- File Upload Tab Content -->
    {#if activeTab === 'file'}
      <div class="form">
        <div class="file-upload-area">
          <input
            type="file"
            accept=".pdf,.txt,.md,.html,.htm,.csv"
            on:change={handleFileSelect}
            bind:this={fileInput}
            disabled={uploading}
          />
          {#if selectedFile}
            <p class="selected-file">
              Selected: <strong>{selectedFile.name}</strong> ({formatFileSize(selectedFile.size)})
            </p>
          {:else}
            <p class="file-hint">Supported: PDF, TXT, Markdown, HTML, CSV</p>
          {/if}
        </div>
        {#if uploadError}
          <div class="error">{uploadError}</div>
        {/if}
        <button
          class="primary"
          on:click={uploadFile}
          disabled={uploading || !selectedFile}
        >
          {uploading ? 'Uploading...' : 'Upload File'}
        </button>
      </div>
    {/if}

    <!-- URL Tab Content -->
    {#if activeTab === 'url'}
      <div class="form">
        <input
          type="url"
          bind:value={documentUrl}
          placeholder="https://example.com/document.pdf"
          disabled={uploading}
        />
        <p class="hint">Enter a URL to a document (PDF, HTML, TXT, etc.) to fetch and index its content.</p>
        {#if uploadError}
          <div class="error">{uploadError}</div>
        {/if}
        <button
          class="primary"
          on:click={uploadFromUrl}
          disabled={uploading || !documentUrl.trim()}
        >
          {uploading ? 'Fetching...' : 'Fetch & Index'}
        </button>
      </div>
    {/if}
  </div>

  <div class="documents-section">
    <h2>Your Documents ({documents.length})</h2>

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
              <span class="source-badge">{doc.source_type || 'upload'}</span>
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
      {#if selectedDoc.source_url}
        <p class="source-info">Source: {selectedDoc.source_url}</p>
      {/if}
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

  .tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1rem;
    border-bottom: 1px solid var(--border);
    padding-bottom: 0.5rem;
  }

  .tab-btn {
    border: none;
    padding: 0.5rem 1rem;
    cursor: pointer;
    border-radius: 4px 4px 0 0;
    font-size: 0.875rem;
    transition: all 0.2s;
  }

  .tab-btn:hover {
    opacity: 0.8;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .source-selector {
    display: flex;
    gap: 1.5rem;
  }

  .radio-label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
    font-size: 0.95rem;
  }

  .radio-label input[type="radio"] {
    width: 18px;
    height: 18px;
    accent-color: #6366f1;
  }

  .file-upload-area {
    border: 2px dashed var(--border);
    border-radius: 8px;
    padding: 1.5rem;
    text-align: center;
  }

  .file-upload-area input[type="file"] {
    width: 100%;
  }

  .selected-file {
    margin: 0.5rem 0 0;
    color: var(--accent);
  }

  .file-hint {
    margin: 0.5rem 0 0;
    color: var(--text-secondary);
    font-size: 0.875rem;
  }

  .connected-status {
    color: var(--success, #10b981);
    font-weight: 500;
  }

  .folder-nav {
    display: flex;
    gap: 0.5rem;
  }

  .folder-nav input {
    flex: 1;
  }

  .external-files {
    max-height: 300px;
    overflow-y: auto;
    border: 1px solid var(--border);
    border-radius: 8px;
  }

  .external-file {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border);
  }

  .external-file:last-child {
    border-bottom: none;
  }

  .file-icon {
    font-size: 1.25rem;
  }

  .file-name {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .file-size {
    color: var(--text-secondary);
    font-size: 0.875rem;
  }

  .import-btn, .browse-btn {
    padding: 0.25rem 0.75rem;
    font-size: 0.875rem;
  }

  .import-btn {
    background: var(--accent);
    color: white;
  }

  .browse-btn {
    background: transparent;
    border: 1px solid var(--border);
  }

  .hint {
    color: var(--text-secondary);
    font-size: 0.875rem;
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
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }

  .source-badge {
    background: rgba(99, 102, 241, 0.2);
    color: var(--accent);
    padding: 0.125rem 0.5rem;
    border-radius: 4px;
    text-transform: capitalize;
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
    margin: 0 0 0.5rem;
  }

  .source-info {
    font-size: 0.875rem;
    color: var(--text-secondary);
    margin: 0 0 1rem;
  }

  .detail-content {
    white-space: pre-wrap;
    font-size: 0.875rem;
    color: var(--text-secondary);
  }
</style>
