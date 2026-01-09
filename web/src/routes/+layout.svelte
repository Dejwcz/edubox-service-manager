<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { theme, services, infrastructure, profiles, initSocket, viewMode, selectedServiceId, selectedInfraId } from '$lib/stores';
  import { getServices, getInfrastructure, getProfiles } from '$lib/api';
  import Sidebar from '$lib/components/Sidebar.svelte';
  import Header from '$lib/components/Header.svelte';

  // Apply theme to document
  $: if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-theme', $theme);
  }

  onMount(async () => {
    // Load initial data
    try {
      const [svcData, infraData, profileData] = await Promise.all([
        getServices(),
        getInfrastructure(),
        getProfiles()
      ]);
      services.set(svcData);
      infrastructure.set(infraData);
      profiles.set(profileData);
    } catch (e) {
      console.error('Failed to load data:', e);
    }

    // Init WebSocket
    initSocket();
  });
</script>

<div class="h-screen flex flex-col bg-base-100">
  <Header />

  <div class="flex flex-1 overflow-hidden">
    <Sidebar />

    <main class="flex-1 overflow-auto p-6">
      <slot />
    </main>
  </div>
</div>
