<script lang="ts">
  import '../app.css';
  import { page } from '$app/stores';
</script>

<div class="app">
  <header>
    <nav>
      <a 
        href="/" 
        style="background: {$page.url.pathname === '/' ? 'rgba(99, 102, 241, 0.3)' : 'transparent'}; color: {$page.url.pathname === '/' ? 'white' : '#a0a0c0'};"
      >Chat</a>
      <a 
        href="/documents" 
        style="background: {$page.url.pathname === '/documents' ? 'rgba(99, 102, 241, 0.3)' : 'transparent'}; color: {$page.url.pathname === '/documents' ? 'white' : '#a0a0c0'};"
      >Documents</a>
      <a 
        href="/search" 
        style="background: {$page.url.pathname === '/search' ? 'rgba(99, 102, 241, 0.3)' : 'transparent'}; color: {$page.url.pathname === '/search' ? 'white' : '#a0a0c0'};"
      >Search</a>
      <a 
        href="/collections" 
        style="background: {$page.url.pathname === '/collections' ? 'rgba(99, 102, 241, 0.3)' : 'transparent'}; color: {$page.url.pathname === '/collections' ? 'white' : '#a0a0c0'};"
      >Collections</a>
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
    text-decoration: none;
    padding: 0.5rem 1rem;
    border-radius: 4px;
    transition: all 0.2s;
  }

  nav a:hover {
    background: rgba(255, 255, 255, 0.1) !important;
    color: white !important;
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
