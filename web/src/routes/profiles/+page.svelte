<script>
  import { onMount } from 'svelte';
  import { createProfile, deleteProfile, getProfiles, startProfile, stopProfile } from '$lib/api';

  let profiles = [];
  let error = '';
  let formId = '';
  let formName = '';
  let formServices = '';

  const load = async () => {
    try {
      profiles = await getProfiles();
    } catch (err) {
      error = err?.message ?? 'Failed to load profiles';
    }
  };

  onMount(load);

  const submit = async () => {
    error = '';
    try {
      await createProfile({
        id: formId,
        name: formName,
        services: formServices.split(',').map((item) => item.trim()).filter(Boolean)
      });
      formId = '';
      formName = '';
      formServices = '';
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to create profile';
    }
  };

  const remove = async (id) => {
    error = '';
    try {
      await deleteProfile(id);
      await load();
    } catch (err) {
      error = err?.message ?? 'Failed to delete profile';
    }
  };

  const start = async (id) => {
    error = '';
    try {
      await startProfile(id);
    } catch (err) {
      error = err?.message ?? 'Failed to start profile';
    }
  };

  const stop = async (id) => {
    error = '';
    try {
      await stopProfile(id);
    } catch (err) {
      error = err?.message ?? 'Failed to stop profile';
    }
  };
</script>

<svelte:head>
  <title>Profiles</title>
</svelte:head>

<main>
  <nav class="tabs">
    <a href="/">Dashboard</a>
    <a class="active" href="/profiles">Profiles</a>
    <a href="/infrastructure">Infrastructure</a>
  </nav>

  <header>
    <h1>Profiles</h1>
    <p>Manage service presets.</p>
  </header>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  <section class="form">
    <h2>New Profile</h2>
    <label>
      ID
      <input bind:value={formId} placeholder="core" />
    </label>
    <label>
      Name
      <input bind:value={formName} placeholder="Core" />
    </label>
    <label>
      Services (comma-separated)
      <input bind:value={formServices} placeholder="auth-server, identity" />
    </label>
    <button on:click={submit}>Create</button>
  </section>

  <section class="list">
    <h2>Existing Profiles</h2>
    {#if profiles.length === 0}
      <p>No profiles yet.</p>
    {:else}
      <ul>
        {#each profiles as profile}
          <li>
            <div>
              <strong>{profile.name}</strong> ({profile.id})
              <div class="meta">{profile.services.join(', ')}</div>
            </div>
            <div class="actions">
              <button on:click={() => start(profile.id)}>Start</button>
              <button on:click={() => stop(profile.id)}>Stop</button>
              <button on:click={() => remove(profile.id)}>Delete</button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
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

  .form {
    display: grid;
    gap: 0.75rem;
    padding: 1rem;
    border: 1px solid #ddd;
    border-radius: 12px;
    margin-bottom: 2rem;
  }

  label {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    font-size: 0.9rem;
  }

  input {
    padding: 0.5rem 0.75rem;
    border-radius: 8px;
    border: 1px solid #ccc;
  }

  button {
    border: 1px solid #222;
    background: #fff;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    cursor: pointer;
  }

  ul {
    list-style: none;
    padding: 0;
    display: grid;
    gap: 0.75rem;
  }

  li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border: 1px solid #eee;
    border-radius: 10px;
    padding: 0.75rem 1rem;
    background: #fff;
  }

  .actions {
    display: flex;
    gap: 0.5rem;
  }

  .meta {
    color: #666;
    font-size: 0.85rem;
  }

  .error {
    color: #b00020;
  }
</style>
