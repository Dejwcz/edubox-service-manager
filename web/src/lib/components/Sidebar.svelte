<script lang="ts">
  import {
    services,
    infrastructure,
    profiles,
    servicesByGroup,
    groupOrder,
    selectedServiceId,
    selectedInfraId,
    viewMode
  } from '$lib/stores';
  import { startService, stopService, startInfrastructure, stopInfrastructure, startInfrastructureService, stopInfrastructureService, startProfile } from '$lib/api';
  import { goto } from '$app/navigation';

  // Collapsed state for groups
  let collapsed: Record<string, boolean> = {};

  // Profile selection
  let selectedProfile = '';

  function toggleGroup(group: string) {
    collapsed[group] = !collapsed[group];
  }

  function selectService(id: string) {
    selectedServiceId.set(id);
    selectedInfraId.set(null);
    viewMode.set('services');
    goto(`/service/${id}`);
  }

  function selectInfra(id: string) {
    selectedInfraId.set(id);
    selectedServiceId.set(null);
    viewMode.set('infrastructure');
  }

  async function toggleService(e: Event, id: string, isRunning: boolean) {
    e.stopPropagation();
    try {
      if (isRunning) {
        await stopService(id);
      } else {
        await startService(id);
      }
    } catch (err) {
      console.error('Failed to toggle service:', err);
    }
  }

  async function toggleInfra(e: Event, id: string, isRunning: boolean) {
    e.stopPropagation();
    try {
      if (isRunning) {
        await stopInfrastructureService(id);
      } else {
        await startInfrastructureService(id);
      }
    } catch (err) {
      console.error('Failed to toggle infra:', err);
    }
  }

  async function handleStartAllInfra() {
    try {
      await startInfrastructure();
    } catch (err) {
      console.error('Failed to start infrastructure:', err);
    }
  }

  async function handleStopAllInfra() {
    try {
      await stopInfrastructure();
    } catch (err) {
      console.error('Failed to stop infrastructure:', err);
    }
  }

  async function handleStartProfile() {
    if (!selectedProfile) return;
    try {
      await startProfile(selectedProfile);
    } catch (err) {
      console.error('Failed to start profile:', err);
    }
  }

  function getGroupIcon(group: string): string {
    switch (group) {
      case 'infrastructure': return '🐳';
      case 'gateway': return '🚪';
      case 'auth': return '🔐';
      case 'backend': return '⚙️';
      case 'frontend': return '🖥️';
      default: return '📦';
    }
  }

  function getGroupLabel(group: string): string {
    switch (group) {
      case 'infrastructure': return 'Infrastructure';
      case 'gateway': return 'Gateways';
      case 'auth': return 'Authentication';
      case 'backend': return 'Backend Services';
      case 'frontend': return 'Frontend Apps';
      default: return 'Other';
    }
  }
</script>

<aside class="w-72 bg-base-200 border-r border-base-300 flex flex-col overflow-hidden">
  <!-- Profile selector -->
  <div class="p-3 border-b border-base-300">
    <div class="flex gap-2">
      <select class="select select-sm select-bordered flex-1" bind:value={selectedProfile}>
        <option value="">Select profile...</option>
        {#each $profiles as profile}
          <option value={profile.id}>{profile.name}</option>
        {/each}
      </select>
      <button
        class="btn btn-sm btn-primary"
        disabled={!selectedProfile}
        on:click={handleStartProfile}
      >
        Start
      </button>
    </div>
  </div>

  <!-- Infrastructure section -->
  <div class="border-b border-base-300">
    <button
      class="w-full px-3 py-2 flex items-center justify-between hover:bg-base-300 transition-colors"
      on:click={() => toggleGroup('infrastructure')}
    >
      <span class="flex items-center gap-2 font-medium text-sm">
        <span>🐳</span>
        Infrastructure
        <span class="badge badge-sm badge-ghost">
          {$infrastructure.filter(i => i.state === 'running').length}/{$infrastructure.length}
        </span>
      </span>
      <svg
        class="w-4 h-4 transition-transform"
        class:rotate-180={!collapsed['infrastructure']}
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 20 20"
        fill="currentColor"
      >
        <path fill-rule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clip-rule="evenodd" />
      </svg>
    </button>

    {#if !collapsed['infrastructure']}
      <div class="px-2 pb-2">
        <!-- Bulk actions -->
        <div class="flex gap-1 mb-2 px-1">
          <button class="btn btn-xs btn-ghost flex-1" on:click={handleStartAllInfra}>
            ▶ All
          </button>
          <button class="btn btn-xs btn-ghost flex-1" on:click={handleStopAllInfra}>
            ■ All
          </button>
        </div>

        {#each $infrastructure as item}
          {@const isRunning = item.state === 'running'}
          <div
            class="w-full px-2 py-1.5 flex items-center justify-between rounded-lg hover:bg-base-300 transition-colors cursor-pointer"
            class:bg-base-300={$selectedInfraId === item.id}
            role="button"
            tabindex="0"
            on:click={() => selectInfra(item.id)}
            on:keydown={(e) => e.key === 'Enter' && selectInfra(item.id)}
          >
            <span class="flex items-center gap-2 text-sm truncate">
              <span class="w-2 h-2 rounded-full flex-shrink-0" class:bg-success={isRunning} class:bg-error={!isRunning}></span>
              <span class="truncate">{item.id}</span>
            </span>
            <button
              class="btn btn-xs btn-ghost px-1"
              on:click={(e) => toggleInfra(e, item.id, isRunning)}
            >
              {isRunning ? '■' : '▶'}
            </button>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Services by group -->
  <div class="flex-1 overflow-y-auto">
    {#each groupOrder.filter(g => g !== 'infrastructure') as group}
      {@const groupServices = $servicesByGroup[group] || []}
      {#if groupServices.length > 0}
        <div class="border-b border-base-300">
          <button
            class="w-full px-3 py-2 flex items-center justify-between hover:bg-base-300 transition-colors"
            on:click={() => toggleGroup(group)}
          >
            <span class="flex items-center gap-2 font-medium text-sm">
              <span>{getGroupIcon(group)}</span>
              {getGroupLabel(group)}
              <span class="badge badge-sm badge-ghost">
                {groupServices.filter(s => s.state === 'running').length}/{groupServices.length}
              </span>
            </span>
            <svg
              class="w-4 h-4 transition-transform"
              class:rotate-180={!collapsed[group]}
              xmlns="http://www.w3.org/2000/svg"
              viewBox="0 0 20 20"
              fill="currentColor"
            >
              <path fill-rule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>

          {#if !collapsed[group]}
            <div class="px-2 pb-2">
              {#each groupServices as service}
                {@const isRunning = service.state === 'running'}
                <div
                  class="w-full px-2 py-1.5 flex items-center justify-between rounded-lg hover:bg-base-300 transition-colors cursor-pointer"
                  class:bg-base-300={$selectedServiceId === service.id}
                  role="button"
                  tabindex="0"
                  on:click={() => selectService(service.id)}
                  on:keydown={(e) => e.key === 'Enter' && selectService(service.id)}
                >
                  <span class="flex items-center gap-2 text-sm truncate">
                    <span class="w-2 h-2 rounded-full flex-shrink-0" class:bg-success={isRunning} class:bg-error={!isRunning}></span>
                    <span class="truncate">{service.name || service.id}</span>
                  </span>
                  <button
                    class="btn btn-xs btn-ghost px-1"
                    on:click={(e) => toggleService(e, service.id, isRunning)}
                  >
                    {isRunning ? '■' : '▶'}
                  </button>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    {/each}
  </div>
</aside>
