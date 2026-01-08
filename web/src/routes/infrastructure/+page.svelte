<script>
  import { onMount } from 'svelte';
  import { getInfrastructure } from '$lib/api';

  let items = [];
  let error = '';

  onMount(async () => {
    try {
      items = await getInfrastructure();
    } catch (err) {
      error = err?.message ?? 'Failed to load infrastructure';
    }
  });
</script>

<svelte:head>
  <title>Infrastructure</title>
</svelte:head>

<main>
  <header>
    <h1>Infrastructure</h1>
    <p>Docker-based dependencies (future ready).</p>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {:else if items.length === 0}
    <p>No infrastructure services configured.</p>
  {:else}
    <section class="grid">
      {#each items as item}
        <article class="card">
          <div class="card-title">{item.id}</div>
          <div class="card-meta">Status: {item.state}</div>
          <div class="card-actions">
            <button>Start</button>
            <button>Stop</button>
          </div>
        </article>
      {/each}
    </section>
  {/if}
</main>

<style>
  main {
    padding: 2rem;
    font-family: "IBM Plex Sans", system-ui, sans-serif;
  }

  header {
    margin-bottom: 1.5rem;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 1rem;
  }

  .card {
    border: 1px solid #ddd;
    padding: 1rem;
    border-radius: 12px;
    background: #f3f6fb;
  }

  .card-title {
    font-weight: 600;
    margin-bottom: 0.25rem;
  }

  .card-meta {
    font-size: 0.85rem;
    color: #555;
    margin-bottom: 0.75rem;
  }

  .card-actions {
    display: flex;
    gap: 0.5rem;
  }

  button {
    border: 1px solid #222;
    background: #fff;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    cursor: pointer;
  }

  .error {
    color: #b00020;
  }
</style>
