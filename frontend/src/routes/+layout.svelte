<script lang="ts">
  import '../app.css';
  import { page } from '$app/stores';
  
  // Reactive current path
  $: currentPath = $page.url.pathname;
</script>

<div class="app">
  <header>
    <nav>
      <a href="/" class:active={currentPath === '/'}>Chat</a>
      <a href="/documents" class:active={currentPath === '/documents'}>Documents</a>
      <a href="/search" class:active={currentPath === '/search'}>Search</a>
      <a href="/collections" class:active={currentPath === '/collections'}>Collections</a>
    </nav>
    <h1>RAG Document Search</h1>
  </header>

  <main>
    <slot />
  </main>
</div>

<style>
  .app {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
  }

  header {
    background: #1a1a2e;
    color: white;
    padding: 1rem 2rem;
    display: flex;
    align-items: center;
    gap: 2rem;
  }

  nav {
    display: flex;
    gap: 0.5rem;
  }

  nav a {
    color: #a0a0c0;
    text-decoration: none;
    padding: 0.5rem 1rem;
    border-radius: 4px;
    transition: all 0.2s;
  }

  nav a:hover {
    background: rgba(255, 255, 255, 0.1);
    color: white;
  }

  nav a.active {
    background: rgba(99, 102, 241, 0.3);
    color: white;
  }

  h1 {
    font-size: 1.25rem;
    margin: 0;
    font-weight: 500;
    margin-left: auto;
  }

  main {
    flex: 1;
    padding: 2rem;
    max-width: 1400px;
    margin: 0 auto;
    width: 100%;
  }
</style>
