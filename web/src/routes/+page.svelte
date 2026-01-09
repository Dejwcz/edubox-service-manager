<script lang="ts">
  import { services, infrastructure, profiles } from '$lib/stores';
  import { startProfile } from '$lib/api';

  $: runningServices = $services.filter(s => s.state === 'running').length;
  $: runningInfra = $infrastructure.filter(i => i.state === 'running').length;

  let selectedProfile = '';
  let loading = false;

  async function handleStartProfile() {
    if (!selectedProfile || loading) return;
    loading = true;
    try {
      await startProfile(selectedProfile);
    } catch (err) {
      console.error('Failed to start profile:', err);
    }
    loading = false;
  }
</script>

<svelte:head>
  <title>EduBox Service Manager</title>
</svelte:head>

<div class="max-w-4xl mx-auto">
  <!-- Welcome section -->
  <div class="mb-8">
    <h1 class="text-3xl font-bold mb-2">Welcome back!</h1>
    <p class="text-base-content/70">Manage your local development environment from one place.</p>
  </div>

  <!-- Stats cards -->
  <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-8">
    <div class="stat bg-base-200 rounded-box">
      <div class="stat-figure text-primary">
        <svg xmlns="http://www.w3.org/2000/svg" class="w-8 h-8" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
          <line x1="8" y1="21" x2="16" y2="21"/>
          <line x1="12" y1="17" x2="12" y2="21"/>
        </svg>
      </div>
      <div class="stat-title">Services</div>
      <div class="stat-value text-primary">{runningServices}/{$services.length}</div>
      <div class="stat-desc">running</div>
    </div>

    <div class="stat bg-base-200 rounded-box">
      <div class="stat-figure text-secondary">
        <svg xmlns="http://www.w3.org/2000/svg" class="w-8 h-8" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M22 12H2M22 12a10 10 0 01-10 10M22 12a10 10 0 00-10-10m10 10H12m10 0a10 10 0 01-10 10M12 22a10 10 0 01-10-10M12 22V12m0 10a10 10 0 01-10-10M2 12a10 10 0 0110-10M2 12h10m0-10v10m0-10a10 10 0 0110 10"/>
        </svg>
      </div>
      <div class="stat-title">Infrastructure</div>
      <div class="stat-value text-secondary">{runningInfra}/{$infrastructure.length}</div>
      <div class="stat-desc">containers</div>
    </div>

    <div class="stat bg-base-200 rounded-box">
      <div class="stat-figure text-accent">
        <svg xmlns="http://www.w3.org/2000/svg" class="w-8 h-8" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M4 19.5A2.5 2.5 0 016.5 17H20"/>
          <path d="M6.5 2H20v20H6.5A2.5 2.5 0 014 19.5v-15A2.5 2.5 0 016.5 2z"/>
        </svg>
      </div>
      <div class="stat-title">Profiles</div>
      <div class="stat-value text-accent">{$profiles.length}</div>
      <div class="stat-desc">available</div>
    </div>
  </div>

  <!-- Quick start -->
  <div class="card bg-base-200 mb-8">
    <div class="card-body">
      <h2 class="card-title">Quick Start</h2>
      <p class="text-base-content/70 mb-4">Select a profile to quickly start a predefined set of services.</p>

      <div class="flex gap-3 flex-wrap">
        <select class="select select-bordered w-full max-w-xs" bind:value={selectedProfile}>
          <option value="">Select profile...</option>
          {#each $profiles as profile}
            <option value={profile.id}>{profile.name} - {profile.description}</option>
          {/each}
        </select>
        <button
          class="btn btn-primary"
          disabled={!selectedProfile || loading}
          on:click={handleStartProfile}
        >
          {#if loading}
            <span class="loading loading-spinner loading-sm"></span>
          {/if}
          Start Profile
        </button>
      </div>
    </div>
  </div>

  <!-- Profiles list -->
  <h2 class="text-xl font-semibold mb-4">Available Profiles</h2>
  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
    {#each $profiles as profile}
      <div class="card bg-base-200">
        <div class="card-body">
          <h3 class="card-title text-base">{profile.name}</h3>
          <p class="text-sm text-base-content/70">{profile.description || 'No description'}</p>
          <div class="flex flex-wrap gap-1 mt-2">
            {#each profile.services.slice(0, 5) as svc}
              <span class="badge badge-sm">{svc}</span>
            {/each}
            {#if profile.services.length > 5}
              <span class="badge badge-sm badge-ghost">+{profile.services.length - 5}</span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>
</div>
