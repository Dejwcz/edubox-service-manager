<script lang="ts">
  import { profiles } from '$lib/stores';
  import { startProfile, stopProfile, createProfile, deleteProfile } from '$lib/api';

  let loadingProfile = '';
  let showForm = false;
  let formId = '';
  let formName = '';
  let formServices = '';

  async function handleStart(id: string) {
    loadingProfile = id;
    try {
      await startProfile(id);
    } catch (err) {
      console.error('Failed to start profile:', err);
    }
    loadingProfile = '';
  }

  async function handleStop(id: string) {
    loadingProfile = id;
    try {
      await stopProfile(id);
    } catch (err) {
      console.error('Failed to stop profile:', err);
    }
    loadingProfile = '';
  }

  async function handleCreate() {
    try {
      await createProfile({
        id: formId,
        name: formName,
        services: formServices.split(',').map(s => s.trim()).filter(Boolean)
      });
      formId = '';
      formName = '';
      formServices = '';
      showForm = false;
      // Reload would happen via API refetch
    } catch (err) {
      console.error('Failed to create profile:', err);
    }
  }

  async function handleDelete(id: string) {
    if (!confirm(`Delete profile "${id}"?`)) return;
    try {
      await deleteProfile(id);
    } catch (err) {
      console.error('Failed to delete profile:', err);
    }
  }
</script>

<svelte:head>
  <title>Profiles - Service Manager</title>
</svelte:head>

<div class="max-w-4xl mx-auto">
  <div class="flex items-center justify-between mb-6">
    <div>
      <h1 class="text-2xl font-bold">Profiles</h1>
      <p class="text-base-content/60">Predefined service configurations for different use cases</p>
    </div>
    <button class="btn btn-primary btn-sm" on:click={() => showForm = !showForm}>
      {showForm ? 'Cancel' : '+ New Profile'}
    </button>
  </div>

  {#if showForm}
    <div class="card bg-base-200 mb-6">
      <div class="card-body">
        <h2 class="card-title text-lg">Create New Profile</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <label class="form-control">
            <div class="label"><span class="label-text">ID</span></div>
            <input type="text" class="input input-bordered" bind:value={formId} placeholder="my-profile" />
          </label>
          <label class="form-control">
            <div class="label"><span class="label-text">Name</span></div>
            <input type="text" class="input input-bordered" bind:value={formName} placeholder="My Profile" />
          </label>
          <label class="form-control md:col-span-2">
            <div class="label"><span class="label-text">Services (comma-separated)</span></div>
            <input type="text" class="input input-bordered" bind:value={formServices} placeholder="auth-server, identity, administration" />
          </label>
        </div>
        <div class="card-actions justify-end mt-4">
          <button class="btn btn-primary" on:click={handleCreate}>Create Profile</button>
        </div>
      </div>
    </div>
  {/if}

  <div class="space-y-4">
    {#each $profiles as profile}
      <div class="card bg-base-200">
        <div class="card-body">
          <div class="flex items-start justify-between">
            <div>
              <h2 class="card-title">{profile.name}</h2>
              <p class="text-base-content/60">{profile.description || 'No description'}</p>
            </div>
            <div class="flex gap-2">
              <button
                class="btn btn-success btn-sm"
                disabled={loadingProfile === profile.id}
                on:click={() => handleStart(profile.id)}
              >
                {#if loadingProfile === profile.id}
                  <span class="loading loading-spinner loading-xs"></span>
                {/if}
                Start
              </button>
              <button
                class="btn btn-error btn-sm"
                disabled={loadingProfile === profile.id}
                on:click={() => handleStop(profile.id)}
              >
                Stop
              </button>
              <button
                class="btn btn-ghost btn-sm"
                on:click={() => handleDelete(profile.id)}
              >
                🗑
              </button>
            </div>
          </div>

          <div class="mt-4">
            <h3 class="text-sm font-medium mb-2">Services ({profile.services.length})</h3>
            <div class="flex flex-wrap gap-1">
              {#each profile.services as svc}
                <span class="badge badge-sm">{svc}</span>
              {/each}
            </div>
          </div>
        </div>
      </div>
    {/each}
  </div>
</div>
