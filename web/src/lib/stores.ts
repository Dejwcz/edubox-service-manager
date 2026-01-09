import { writable, derived } from 'svelte/store';
import type { Service, InfraStatus, Profile, WsEvent } from './api';

// Services store
export const services = writable<Service[]>([]);
export const infrastructure = writable<InfraStatus[]>([]);
export const profiles = writable<Profile[]>([]);

// Selected service/infra for detail panel
export const selectedServiceId = writable<string | null>(null);
export const selectedInfraId = writable<string | null>(null);

// View mode: 'services' | 'infrastructure' | 'profiles'
export const viewMode = writable<'services' | 'infrastructure' | 'profiles'>('services');

// Logs for current service
export const logs = writable<Array<{ timestamp: string; level: string; message: string }>>([]);

// Theme
export const theme = writable<'light' | 'dark' | 'business'>('business');

// Derived stores
export const selectedService = derived(
  [services, selectedServiceId],
  ([$services, $id]) => $id ? $services.find(s => s.id === $id) : null
);

export const selectedInfra = derived(
  [infrastructure, selectedInfraId],
  ([$infra, $id]) => $id ? $infra.find(i => i.id === $id) : null
);

export const servicesByGroup = derived(services, ($services) => {
  const groups: Record<string, Service[]> = {};
  for (const svc of $services) {
    const group = svc.group || 'other';
    if (!groups[group]) groups[group] = [];
    groups[group].push(svc);
  }
  return groups;
});

// Group display order
export const groupOrder = ['infrastructure', 'gateway', 'auth', 'backend', 'frontend', 'other'];

// WebSocket connection
let socket: WebSocket | null = null;

export function initSocket() {
  if (socket) return;

  const protocol = location.protocol === 'https:' ? 'wss' : 'ws';
  socket = new WebSocket(`${protocol}://${location.host}/ws`);

  socket.addEventListener('message', (event) => {
    try {
      const parsed: WsEvent = JSON.parse(event.data);
      handleWsEvent(parsed);
    } catch {
      // ignore parse errors
    }
  });

  socket.addEventListener('close', () => {
    socket = null;
    // Reconnect after 2s
    setTimeout(initSocket, 2000);
  });
}

function handleWsEvent(event: WsEvent) {
  if (event.type === 'service:status') {
    services.update(list =>
      list.map(svc => svc.id === event.payload.id ? { ...svc, ...event.payload } : svc)
    );
  }
  if (event.type === 'service:log') {
    logs.update(list => [...list, event.payload as any]);
  }
  if (event.type === 'infra:status') {
    infrastructure.update(list =>
      list.map(item => item.id === event.payload.id ? { ...item, ...event.payload } : item)
    );
  }
}

export function subscribeToLogs(serviceId: string) {
  logs.set([]);
  if (socket?.readyState === WebSocket.OPEN) {
    socket.send(JSON.stringify({ type: 'subscribe:logs', payload: { serviceId } }));
  }
}

export function unsubscribeFromLogs(serviceId: string) {
  if (socket?.readyState === WebSocket.OPEN) {
    socket.send(JSON.stringify({ type: 'unsubscribe:logs', payload: { serviceId } }));
  }
}
