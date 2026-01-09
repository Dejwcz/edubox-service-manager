export type Service = {
  id: string;
  name?: string;
  type?: string;
  group?: string;
  port?: number;
  state?: string;
  health?: string;
  healthEndpoint?: string;
  pid?: number;
  uptimeSeconds?: number;
};

export type Profile = {
  id: string;
  name: string;
  services: string[];
  description?: string;
  startOrder?: string[];
};

export type InfraStatus = {
  id: string;
  state: string;
};

export type WsEvent = {
  type: string;
  payload: Record<string, any>;
};

export async function getServices(): Promise<Service[]> {
  const res = await fetch('/api/services');
  if (!res.ok) {
    throw new Error('Failed to load services');
  }
  const data = await res.json();
  return data.services ?? [];
}

export async function startService(id: string): Promise<void> {
  const res = await fetch(`/api/services/${id}/start`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to start service');
  }
}

export async function stopService(id: string): Promise<void> {
  const res = await fetch(`/api/services/${id}/stop`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to stop service');
  }
}

export async function restartService(id: string): Promise<void> {
  const res = await fetch(`/api/services/${id}/restart`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to restart service');
  }
}

export async function getProfiles(): Promise<Profile[]> {
  const res = await fetch('/api/profiles');
  if (!res.ok) {
    throw new Error('Failed to load profiles');
  }
  const data = await res.json();
  return data.profiles ?? [];
}

export async function createProfile(profile: Profile): Promise<void> {
  const res = await fetch('/api/profiles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(profile)
  });
  if (!res.ok) {
    throw new Error('Failed to create profile');
  }
}

export async function deleteProfile(id: string): Promise<void> {
  const res = await fetch(`/api/profiles/${id}`, { method: 'DELETE' });
  if (!res.ok) {
    throw new Error('Failed to delete profile');
  }
}

export async function startProfile(id: string): Promise<void> {
  const res = await fetch(`/api/profiles/${id}/start`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to start profile');
  }
}

export async function stopProfile(id: string): Promise<void> {
  const res = await fetch(`/api/profiles/${id}/stop`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to stop profile');
  }
}

export async function getInfrastructure(): Promise<InfraStatus[]> {
  const res = await fetch('/api/infrastructure');
  if (!res.ok) {
    throw new Error('Failed to load infrastructure');
  }
  const data = await res.json();
  return data.infrastructure ?? [];
}

export async function startInfrastructure(): Promise<void> {
  const res = await fetch('/api/infrastructure/start', { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to start infrastructure');
  }
}

export async function stopInfrastructure(): Promise<void> {
  const res = await fetch('/api/infrastructure/stop', { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to stop infrastructure');
  }
}

export async function startInfrastructureService(id: string): Promise<void> {
  const res = await fetch(`/api/infrastructure/${id}/start`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to start infrastructure service');
  }
}

export async function stopInfrastructureService(id: string): Promise<void> {
  const res = await fetch(`/api/infrastructure/${id}/stop`, { method: 'POST' });
  if (!res.ok) {
    throw new Error('Failed to stop infrastructure service');
  }
}

export function openSocket(onEvent: (event: WsEvent) => void): WebSocket {
  const protocol = location.protocol === 'https:' ? 'wss' : 'ws';
  const socket = new WebSocket(`${protocol}://${location.host}/ws`);
  socket.addEventListener('message', (event) => {
    try {
      const parsed = JSON.parse(event.data);
      onEvent(parsed);
    } catch {
      // ignore
    }
  });
  return socket;
}
