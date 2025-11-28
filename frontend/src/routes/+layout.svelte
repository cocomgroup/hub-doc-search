<script lang="ts">
  import '../app.css';
</script>

<div class="app">
  <header>
    <nav>
      <a href="/">Chat</a>
      <a href="/documents">Documents</a>
      <a href="/search">Search</a>
    </nav>
    <h1>RAG Vector Database</h1>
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
    gap: 1rem;
  }

  nav a {
    color: #a0a0c0;
    text-decoration: none;
    padding: 0.5rem 1rem;
    border-radius: 4px;
    transition: background 0.2s;
  }

  nav a:hover {
    background: rgba(255, 255, 255, 0.1);
    color: white;
  }

  h1 {
    font-size: 1.25rem;
    margin: 0;
    font-weight: 500;
  }

  main {
    flex: 1;
    padding: 2rem;
    max-width: 1200px;
    margin: 0 auto;
    width: 100%;
  }
</style>
