<script>
  import { onDestroy, onMount } from 'svelte';
  import { page } from '$app/stores';
  import { getServices, openSocket, restartService, startService, stopService } from '$lib/api';

  const serviceId = $page.params.id;
  let service = null;
  let error = '';
  let logs = [];
  let levelFilter = 'all';
  let paused = false;
  let socket;
  let logContainer;

  const load = async () => {
    try {
      const all = await getServices();
      service = all.find((svc) => svc.id === serviceId) ?? null;
    } catch (err) {
      error = err?.message ?? 'Failed to load service';
    }
  };

  const addLog = (entry) => {
    if (paused) return;
    logs = [...logs, entry];
    if (logContainer) {
      requestAnimationFrame(() => {
        logContainer.scrollTop = logContainer.scrollHeight;
      });
    }
  };

  onMount(async () => {
    await load();
    socket = openSocket((event) => {
      if (event.type === 'service:status' && event.payload.id === serviceId) {
        service = { ...service, ...event.payload };
      }
      if (event.type === 'service:log' && event.payload.serviceId === serviceId) {
        addLog(event.payload);
      }
    });
    socket.addEventListener('open', () => {
      socket.send(JSON.stringify({ type: 'subscribe:logs', payload: { serviceId } }));
    });
  });

  onDestroy(() => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ type: 'unsubscribe:logs', payload: { serviceId } }));
    }
    socket?.close();
  });

  const start = async () => {
    error = '';
    try {
      await startService(serviceId);
    } catch (err) {
      error = err?.message ?? 'Failed to start';
    }
  };

  const stop = async () => {
    error = '';
    try {
      await stopService(serviceId);
    } catch (err) {
      error = err?.message ?? 'Failed to stop';
    }
  };

  const restart = async () => {
    error = '';
    try {
      await restartService(serviceId);
    } catch (err) {
      error = err?.message ?? 'Failed to restart';
    }
  };

  const visibleLogs = () =>
    levelFilter === 'all'
      ? logs
      : logs.filter((entry) => entry.level === levelFilter);
</script>

<svelte:head>
  <title>Service Detail</title>
</svelte:head>

<main>
  <header>
    <a href="/">Back</a>
    <h1>Service: {serviceId}</h1>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  <section class="status">
    <span class={`badge ${service?.state ?? 'stopped'}`}>{service?.state ?? 'stopped'}</span>
    <span class={`badge ${service?.health ?? 'unknown'}`}>{service?.health ?? 'unknown'}</span>
    <span>PID: {service?.pid ?? '-'}</span>
    <span>Uptime: {service?.uptimeSeconds ?? 0}s</span>
    <span>Port: {service?.port ?? '-'}</span>
  </section>

  <section class="actions">
    <button on:click={start}>Start</button>
    <button on:click={stop}>Stop</button>
    <button on:click={restart}>Restart</button>
  </section>

  <section class="log-controls">
    <button on:click={() => (paused = !paused)}>{paused ? 'Resume' : 'Pause'}</button>
    <button on:click={() => (logs = [])}>Clear</button>
    <select bind:value={levelFilter}>
      <option value="all">All</option>
      <option value="stdout">Stdout</option>
      <option value="stderr">Stderr</option>
      <option value="system">System</option>
    </select>
  </section>

  <section class="logs">
    <h2>Logs</h2>
    <div class="log-container" bind:this={logContainer}>
      {#each visibleLogs() as entry}
        <div class="log-line">
          <span class="log-time">{new Date(entry.timestamp).toLocaleTimeString()}</span>
          <span class="log-level">{entry.level}</span>
          <span class="log-message">{entry.message}</span>
        </div>
      {/each}
    </div>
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

  .status {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    align-items: center;
    margin-bottom: 1.5rem;
  }

  .actions {
    display: flex;
    gap: 0.75rem;
    margin-bottom: 1rem;
  }

  .log-controls {
    display: flex;
    gap: 0.75rem;
    margin-bottom: 1rem;
  }

  button {
    border: 1px solid #222;
    background: #fff;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    cursor: pointer;
  }

  .badge {
    font-size: 0.75rem;
    padding: 0.2rem 0.5rem;
    border-radius: 999px;
    background: #e0e0e0;
    text-transform: capitalize;
  }

  .badge.running {
    background: #d8f3dc;
    color: #1b4332;
  }

  .badge.stopped {
    background: #ffe5e5;
    color: #8b0000;
  }

  .badge.starting {
    background: #fff3bf;
    color: #7a5c00;
  }

  .badge.healthy {
    background: #e9f5ff;
    color: #114b8a;
  }

  .badge.unhealthy {
    background: #ffd6a5;
    color: #8a3d00;
  }

  .logs {
    margin-top: 1rem;
  }

  .log-container {
    background: #101010;
    color: #f5f5f5;
    padding: 1rem;
    border-radius: 8px;
    height: 320px;
    overflow-y: auto;
    font-family: "IBM Plex Mono", ui-monospace, monospace;
    font-size: 0.85rem;
  }

  .log-line {
    display: grid;
    grid-template-columns: 90px 70px 1fr;
    gap: 0.75rem;
    padding: 0.15rem 0;
  }

  .log-time {
    color: #9ca3af;
  }

  .log-level {
    text-transform: uppercase;
    color: #a5b4fc;
  }

  .error {
    color: #b00020;
  }
</style>
