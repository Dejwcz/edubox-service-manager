<script>
  import { onMount } from 'svelte';
  import {
    getInfrastructure,
    startInfrastructure,
    startInfrastructureService,
    stopInfrastructure,
    stopInfrastructureService
  } from '$lib/api';

  let items = [];
  let error = '';

  const load = async () => {
    try {
      items = await getInfrastructure();
    } catch (err) {
      error = err?.message ?? 'Failed to load infrastructure';
    }
  };

  onMount(load);

  const startAll = async () => {
    error = '';
    try {
      await startInfrastructure();
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to start infrastructure';
    }
  };

  const stopAll = async () => {
    error = '';
    try {
      await stopInfrastructure();
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to stop infrastructure';
    }
  };

  const startOne = async (id) => {
    error = '';
    try {
      await startInfrastructureService(id);
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to start service';
    }
  };

  const stopOne = async (id) => {
    error = '';
    try {
      await stopInfrastructureService(id);
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to stop service';
    }
  };
</script>

<svelte:head>
  <title>Infrastructure</title>
</svelte:head>

<main>
  <nav class="tabs">
    <a href="/">Dashboard</a>
    <a href="/profiles">Profiles</a>
    <a class="active" href="/infrastructure">Infrastructure</a>
  </nav>

  <header>
    <h1>Infrastructure</h1>
    <p>Docker-based dependencies (future ready).</p>
    <div class="bulk-actions">
      <button on:click={startAll}>Start All</button>
      <button on:click={stopAll}>Stop All</button>
    </div>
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
            <button on:click={() => startOne(item.id)}>Start</button>
            <button on:click={() => stopOne(item.id)}>Stop</button>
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

  nav.tabs {
    display: flex;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  nav.tabs a {
    text-decoration: none;
    color: #333;
    padding-bottom: 0.25rem;
  }

  nav.tabs a.active {
    border-bottom: 2px solid #222;
  }

  header {
    margin-bottom: 1.5rem;
  }

  .bulk-actions {
    display: flex;
    gap: 0.75rem;
    margin-top: 0.5rem;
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
