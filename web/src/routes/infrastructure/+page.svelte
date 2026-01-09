<script lang="ts">
  import { infrastructure } from '$lib/stores';
  import { startInfrastructure, stopInfrastructure, startInfrastructureService, stopInfrastructureService } from '$lib/api';

  async function handleStartAll() {
    try {
      await startInfrastructure();
    } catch (err) {
      console.error('Failed to start all:', err);
    }
  }

  async function handleStopAll() {
    try {
      await stopInfrastructure();
    } catch (err) {
      console.error('Failed to stop all:', err);
    }
  }

  async function toggleService(id: string, isRunning: boolean) {
    try {
      if (isRunning) {
        await stopInfrastructureService(id);
      } else {
        await startInfrastructureService(id);
      }
    } catch (err) {
      console.error('Failed to toggle service:', err);
    }
  }
</script>

<svelte:head>
  <title>Infrastructure - Service Manager</title>
</svelte:head>

<div class="max-w-4xl mx-auto">
  <div class="flex items-center justify-between mb-6">
    <div>
      <h1 class="text-2xl font-bold">Infrastructure</h1>
      <p class="text-base-content/60">Docker containers for local development</p>
    </div>

    <div class="flex gap-2">
      <button class="btn btn-success btn-sm" on:click={handleStartAll}>
        ▶ Start All
      </button>
      <button class="btn btn-error btn-sm" on:click={handleStopAll}>
        ■ Stop All
      </button>
    </div>
  </div>

  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
    {#each $infrastructure as item}
      {@const isRunning = item.state === 'running'}
      <div class="card bg-base-200">
        <div class="card-body py-4">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <span class="w-3 h-3 rounded-full" class:bg-success={isRunning} class:bg-error={!isRunning}></span>
              <div>
                <h3 class="font-semibold">{item.id}</h3>
                <p class="text-xs text-base-content/60">{isRunning ? 'Running' : 'Stopped'}</p>
              </div>
            </div>
            <button
              class="btn btn-sm"
              class:btn-error={isRunning}
              class:btn-success={!isRunning}
              on:click={() => toggleService(item.id, isRunning)}
            >
              {isRunning ? '■' : '▶'}
            </button>
          </div>
        </div>
      </div>
    {/each}
  </div>
</div>
