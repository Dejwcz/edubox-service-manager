<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { page } from '$app/stores';
  import { services, logs, subscribeToLogs, unsubscribeFromLogs, selectedServiceId } from '$lib/stores';
  import { startService, stopService, restartService } from '$lib/api';

  const serviceId = $page.params.id;

  // Set selected service in store
  $: selectedServiceId.set(serviceId);

  // Get service from store
  $: service = $services.find(s => s.id === serviceId);

  let paused = false;
  let logContainer: HTMLDivElement;
  let activeTab = 'logs';

  // Auto-scroll logs
  $: if (logContainer && !paused && $logs.length > 0) {
    requestAnimationFrame(() => {
      logContainer.scrollTop = logContainer.scrollHeight;
    });
  }

  onMount(() => {
    subscribeToLogs(serviceId);
  });

  onDestroy(() => {
    unsubscribeFromLogs(serviceId);
  });

  async function handleStart() {
    try {
      await startService(serviceId);
    } catch (err) {
      console.error('Failed to start:', err);
    }
  }

  async function handleStop() {
    try {
      await stopService(serviceId);
    } catch (err) {
      console.error('Failed to stop:', err);
    }
  }

  async function handleRestart() {
    try {
      await restartService(serviceId);
    } catch (err) {
      console.error('Failed to restart:', err);
    }
  }

  function clearLogs() {
    logs.set([]);
  }

  function formatUptime(seconds: number): string {
    if (!seconds) return '0s';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    if (h > 0) return `${h}h ${m}m`;
    if (m > 0) return `${m}m ${s}s`;
    return `${s}s`;
  }
</script>

<svelte:head>
  <title>{service?.name || serviceId} - Service Manager</title>
</svelte:head>

<div class="h-full flex flex-col">
  <!-- Header -->
  <div class="flex items-start justify-between mb-6">
    <div>
      <h1 class="text-2xl font-bold">{service?.name || serviceId}</h1>
      <p class="text-base-content/60">Port: {service?.port || '-'} • Group: {service?.group || 'unknown'}</p>
    </div>

    <div class="flex gap-2">
      <button class="btn btn-success btn-sm" on:click={handleStart}>
        <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor">
          <path d="M8 5v14l11-7z"/>
        </svg>
        Start
      </button>
      <button class="btn btn-error btn-sm" on:click={handleStop}>
        <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor">
          <rect x="6" y="6" width="12" height="12"/>
        </svg>
        Stop
      </button>
      <button class="btn btn-warning btn-sm" on:click={handleRestart}>
        <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 2v6h-6M3 12a9 9 0 0115-6.7L21 8M3 22v-6h6M21 12a9 9 0 01-15 6.7L3 16"/>
        </svg>
        Restart
      </button>
    </div>
  </div>

  <!-- Status cards -->
  <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
    <div class="stat bg-base-200 rounded-box py-3">
      <div class="stat-title text-xs">Status</div>
      <div class="stat-value text-lg">
        {#if service?.state === 'running'}
          <span class="text-success">Running</span>
        {:else if service?.state === 'starting'}
          <span class="text-warning">Starting</span>
        {:else if service?.state === 'stopping'}
          <span class="text-warning">Stopping</span>
        {:else}
          <span class="text-error">Stopped</span>
        {/if}
      </div>
    </div>

    <div class="stat bg-base-200 rounded-box py-3">
      <div class="stat-title text-xs">Health</div>
      <div class="stat-value text-lg">
        {#if service?.health === 'healthy'}
          <span class="text-success">Healthy</span>
        {:else if service?.health === 'unhealthy'}
          <span class="text-error">Unhealthy</span>
        {:else}
          <span class="text-base-content/50">Unknown</span>
        {/if}
      </div>
    </div>

    <div class="stat bg-base-200 rounded-box py-3">
      <div class="stat-title text-xs">PID</div>
      <div class="stat-value text-lg">{service?.pid || '-'}</div>
    </div>

    <div class="stat bg-base-200 rounded-box py-3">
      <div class="stat-title text-xs">Uptime</div>
      <div class="stat-value text-lg">{formatUptime(service?.uptimeSeconds || 0)}</div>
    </div>
  </div>

  <!-- Tabs -->
  <div role="tablist" class="tabs tabs-bordered mb-4">
    <button
      role="tab"
      class="tab"
      class:tab-active={activeTab === 'logs'}
      on:click={() => activeTab = 'logs'}
    >
      Logs
    </button>
    <button
      role="tab"
      class="tab"
      class:tab-active={activeTab === 'config'}
      on:click={() => activeTab = 'config'}
    >
      Config
    </button>
  </div>

  <!-- Tab content -->
  {#if activeTab === 'logs'}
    <!-- Log controls -->
    <div class="flex gap-2 mb-3">
      <button class="btn btn-sm btn-ghost" on:click={() => paused = !paused}>
        {paused ? '▶ Resume' : '⏸ Pause'}
      </button>
      <button class="btn btn-sm btn-ghost" on:click={clearLogs}>
        🗑 Clear
      </button>
      <span class="text-sm text-base-content/50 ml-auto self-center">
        {$logs.length} lines
      </span>
    </div>

    <!-- Log viewer -->
    <div
      bind:this={logContainer}
      class="flex-1 bg-neutral text-neutral-content rounded-box p-4 font-mono text-sm overflow-y-auto min-h-[300px]"
    >
      {#if $logs.length === 0}
        <div class="text-neutral-content/50 text-center py-8">
          No logs yet. Start the service to see output.
        </div>
      {:else}
        {#each $logs as entry}
          <div class="flex gap-3 py-0.5 hover:bg-white/5">
            <span class="text-neutral-content/50 flex-shrink-0">
              {new Date(entry.timestamp).toLocaleTimeString()}
            </span>
            <span class="whitespace-pre-wrap break-all">{entry.message}</span>
          </div>
        {/each}
      {/if}
    </div>
  {:else if activeTab === 'config'}
    <div class="bg-base-200 rounded-box p-4">
      <dl class="grid grid-cols-2 gap-4">
        <div>
          <dt class="text-sm text-base-content/60">Service ID</dt>
          <dd class="font-mono">{serviceId}</dd>
        </div>
        <div>
          <dt class="text-sm text-base-content/60">Type</dt>
          <dd class="font-mono">{service?.type || '-'}</dd>
        </div>
        <div>
          <dt class="text-sm text-base-content/60">Port</dt>
          <dd class="font-mono">{service?.port || '-'}</dd>
        </div>
        <div>
          <dt class="text-sm text-base-content/60">Group</dt>
          <dd class="font-mono">{service?.group || '-'}</dd>
        </div>
        <div class="col-span-2">
          <dt class="text-sm text-base-content/60">Health Endpoint</dt>
          <dd class="font-mono">{service?.healthEndpoint || '-'}</dd>
        </div>
      </dl>
    </div>
  {/if}
</div>
