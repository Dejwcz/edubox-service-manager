<script>
  import { page } from '$app/stores';

  const serviceId = $page.params.id;
  const logs = [
    'Starting service...',
    'Loading configuration...',
    'Service ready.'
  ];
</script>

<svelte:head>
  <title>Service Detail</title>
</svelte:head>

<main>
  <header>
    <a href="/">Back</a>
    <h1>Service: {serviceId}</h1>
  </header>

  <section class="actions">
    <button>Start</button>
    <button>Stop</button>
    <button>Restart</button>
  </section>

  <section class="logs">
    <h2>Logs</h2>
    <pre>
{#each logs as line}
{line}
{/each}
    </pre>
  </section>
</main>

<style>
  main {
    padding: 2rem;
    font-family: "IBM Plex Sans", system-ui, sans-serif;
  }

  header {
    display: flex;
    align-items: center;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .actions {
    display: flex;
    gap: 0.75rem;
    margin-bottom: 2rem;
  }

  button {
    border: 1px solid #222;
    background: #fff;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    cursor: pointer;
  }

  .logs pre {
    background: #101010;
    color: #f5f5f5;
    padding: 1rem;
    border-radius: 8px;
  }
</style>
