<script lang="ts">
  import { api, type ChatMessage, type Source } from '$lib/api';

  let messages: ChatMessage[] = [];
  let sources: Source[] = [];
  let input = '';
  let loading = false;
  let error = '';
  let useRAG = true;

  async function sendMessage() {
    if (!input.trim() || loading) return;

    const userMessage: ChatMessage = { role: 'user', content: input.trim() };
    messages = [...messages, userMessage];
    input = '';
    loading = true;
    error = '';
    sources = [];

    try {
      const response = await api.chat(messages, useRAG);
      messages = [...messages, response.message];
      sources = response.sources || [];
    } catch (e) {
      error = e instanceof Error ? e.message : 'Failed to send message';
      // Remove the user message on error
      messages = messages.slice(0, -1);
    } finally {
      loading = false;
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  }

  function clearChat() {
    messages = [];
    sources = [];
    error = '';
  }
</script>

<svelte:head>
  <title>RAG Chat</title>
</svelte:head>

<div class="chat-container">
  <div class="chat-header">
    <h2>Chat with your documents</h2>
    <div class="controls">
      <label class="toggle">
        <input type="checkbox" bind:checked={useRAG} />
        <span>Use RAG</span>
      </label>
      <button class="secondary" on:click={clearChat}>Clear</button>
    </div>
  </div>

  <div class="messages">
    {#if messages.length === 0}
      <div class="empty">
        <p>Start a conversation! Ask questions about your uploaded documents.</p>
        <p class="hint">RAG will retrieve relevant context from your documents.</p>
      </div>
    {/if}

    {#each messages as message}
      <div class="message {message.role}">
        <div class="role">{message.role === 'user' ? 'You' : 'Assistant'}</div>
        <div class="content">{message.content}</div>
      </div>
    {/each}

    {#if loading}
      <div class="message assistant">
        <div class="role">Assistant</div>
        <div class="content loading">Thinking...</div>
      </div>
    {/if}
  </div>

  {#if sources.length > 0}
    <div class="sources">
      <h4>Sources used:</h4>
      {#each sources as source}
        <div class="source">
          <span class="similarity">{(source.similarity * 100).toFixed(1)}%</span>
          <span class="text">{source.content}</span>
        </div>
      {/each}
    </div>
  {/if}

  {#if error}
    <div class="error">{error}</div>
  {/if}

  <div class="input-area">
    <textarea
      bind:value={input}
      on:keydown={handleKeydown}
      placeholder="Type your message..."
      disabled={loading}
    ></textarea>
    <button class="primary" on:click={sendMessage} disabled={loading || !input.trim()}>
      Send
    </button>
  </div>
</div>

<style>
  .chat-container {
    display: flex;
    flex-direction: column;
    height: calc(100vh - 150px);
  }

  .chat-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }

  .chat-header h2 {
    margin: 0;
  }

  .controls {
    display: flex;
    gap: 1rem;
    align-items: center;
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
  }

  .toggle input {
    width: auto;
  }

  .messages {
    flex: 1;
    overflow-y: auto;
    padding: 1rem;
    background: var(--bg-secondary);
    border-radius: 8px;
    margin-bottom: 1rem;
  }

  .empty {
    text-align: center;
    color: var(--text-secondary);
    padding: 2rem;
  }

  .hint {
    font-size: 0.875rem;
    opacity: 0.7;
  }

  .message {
    margin-bottom: 1rem;
    padding: 1rem;
    border-radius: 8px;
  }

  .message.user {
    background: var(--bg-tertiary);
    margin-left: 2rem;
  }

  .message.assistant {
    background: rgba(99, 102, 241, 0.1);
    margin-right: 2rem;
  }

  .role {
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: uppercase;
    color: var(--text-secondary);
    margin-bottom: 0.5rem;
  }

  .content {
    white-space: pre-wrap;
  }

  .loading {
    opacity: 0.6;
    animation: pulse 1.5s infinite;
  }

  @keyframes pulse {
    0%, 100% { opacity: 0.6; }
    50% { opacity: 0.3; }
  }

  .sources {
    background: var(--bg-tertiary);
    border-radius: 8px;
    padding: 1rem;
    margin-bottom: 1rem;
  }

  .sources h4 {
    margin: 0 0 0.5rem;
    font-size: 0.875rem;
    color: var(--text-secondary);
  }

  .source {
    display: flex;
    gap: 0.75rem;
    padding: 0.5rem 0;
    border-bottom: 1px solid var(--border);
    font-size: 0.875rem;
  }

  .source:last-child {
    border-bottom: none;
  }

  .similarity {
    color: var(--accent);
    font-weight: 600;
    flex-shrink: 0;
  }

  .text {
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .input-area {
    display: flex;
    gap: 1rem;
  }

  .input-area textarea {
    flex: 1;
    min-height: 60px;
    max-height: 120px;
  }

  .input-area button {
    align-self: flex-end;
  }
</style>
