<script>
  import { onMount } from 'svelte';
  import { getServices } from '$lib/api';

  let services = [];
  let error = '';

  onMount(async () => {
    try {
      services = await getServices();
    } catch (err) {
      error = err?.message ?? 'Failed to load services';
    }
  });
</script>

<svelte:head>
  <title>EduBox Service Manager</title>
</svelte:head>

<main>
  <header>
    <h1>EduBox Service Manager</h1>
    <p>Local dashboard for services and infrastructure.</p>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {:else if services.length === 0}
    <p>Loading services...</p>
  {:else}
    <section class="grid">
      {#each services as service}
        <article class="card">
          <div class="card-title">{service.name ?? service.id}</div>
          <div class="card-meta">Group: {service.group ?? 'unknown'} | Port: {service.port ?? '-'}</div>
          <div class="card-actions">
            <button>Start</button>
            <button>Stop</button>
          </div>
          <a class="card-link" href={`/service/${service.id}`}>Detail</a>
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
    margin-bottom: 2rem;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
    gap: 1rem;
  }

  .card {
    border: 1px solid #ddd;
    padding: 1rem;
    border-radius: 12px;
    background: #faf6f2;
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
    margin-bottom: 0.75rem;
  }

  button {
    border: 1px solid #222;
    background: #fff;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    cursor: pointer;
  }

  .card-link {
    font-size: 0.85rem;
    color: #2046d3;
  }

  .error {
    color: #b00020;
  }
</style>
