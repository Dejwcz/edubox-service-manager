<script>
  import { onMount } from 'svelte';
  import { getProfiles, getServices, openSocket, startProfile, startService, stopService } from '$lib/api';

  let services = [];
  let profiles = [];
  let filter = 'all';
  let selectedProfile = '';
  let error = '';
  let socket;

  const load = async () => {
    try {
      services = await getServices();
      profiles = await getProfiles();
    } catch (err) {
      error = err?.message ?? 'Failed to load services';
    }
  };

  onMount(async () => {
    await load();
    socket = openSocket((event) => {
      if (event.type === 'service:status') {
        services = services.map((svc) =>
          svc.id === event.payload.id
            ? { ...svc, ...event.payload }
            : svc
        );
      }
    });
  });

  const filtered = () =>
    filter === 'all'
      ? services
      : services.filter((svc) => (svc.group ?? 'unknown') === filter);

  const start = async (id) => {
    error = '';
    try {
      await startService(id);
    } catch (err) {
      error = err?.message ?? 'Failed to start';
    }
  };

  const stop = async (id) => {
    error = '';
    try {
      await stopService(id);
    } catch (err) {
      error = err?.message ?? 'Failed to stop';
    }
  };

  const startSelectedProfile = async () => {
    if (!selectedProfile) return;
    error = '';
    try {
      await startProfile(selectedProfile);
    } catch (err) {
      error = err?.message ?? 'Failed to start profile';
    }
  };
</script>

<svelte:head>
  <title>EduBox Service Manager</title>
</svelte:head>

<main>
  <nav class="tabs">
    <a class="active" href="/">Dashboard</a>
    <a href="/profiles">Profiles</a>
    <a href="/infrastructure">Infrastructure</a>
  </nav>

  <header>
    <div>
      <h1>EduBox Service Manager</h1>
      <p>Local dashboard for services and infrastructure.</p>
    </div>
    <div class="profile-controls">
      <select bind:value={selectedProfile}>
        <option value="">Select profile</option>
        {#each profiles as profile}
          <option value={profile.id}>{profile.name}</option>
        {/each}
      </select>
      <button disabled={!selectedProfile} on:click={startSelectedProfile}>Start Profile</button>
    </div>
  </header>

  <section class="filters">
    {#each ['all', 'backend', 'gateway', 'frontend', 'infrastructure', 'auth'] as group}
      <button class:active={filter === group} on:click={() => (filter = group)}>
        {group}
      </button>
    {/each}
  </section>

  {#if error}
    <p class="error">{error}</p>
  {:else if services.length === 0}
    <p>Loading services...</p>
  {:else}
    <section class="grid">
      {#each filtered() as service}
        <article class="card">
          <div class="card-title">{service.name ?? service.id}</div>
          <div class="card-meta">Group: {service.group ?? 'unknown'} | Port: {service.port ?? '-'}</div>
          <div class="badges">
            <span class={`badge ${service.state ?? 'stopped'}`}>{service.state ?? 'stopped'}</span>
            <span class={`badge ${service.health ?? 'unknown'}`}>{service.health ?? 'unknown'}</span>
          </div>
          <div class="card-actions">
            <button on:click={() => start(service.id)}>Start</button>
            <button on:click={() => stop(service.id)}>Stop</button>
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
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 2rem;
    margin-bottom: 1.5rem;
  }

  .profile-controls {
    display: flex;
    gap: 0.75rem;
    align-items: center;
  }

  select {
    padding: 0.4rem 0.6rem;
    border-radius: 8px;
    border: 1px solid #ccc;
  }

  .filters {
    display: flex;
    gap: 0.5rem;
    flex-wrap: wrap;
    margin-bottom: 1rem;
  }

  .filters button.active {
    background: #222;
    color: #fff;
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

  .badges {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 0.75rem;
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

  button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .card-link {
    font-size: 0.85rem;
    color: #2046d3;
  }

  .error {
    color: #b00020;
  }
</style>
