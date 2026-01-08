export type Service = {
  id: string;
  name?: string;
  group?: string;
  port?: number;
};

export type Profile = {
  id: string;
  name: string;
  services: string[];
  description?: string;
  startOrder?: string[];
};

export async function getServices(): Promise<Service[]> {
  const res = await fetch('/api/services');
  if (!res.ok) {
    throw new Error('Failed to load services');
  }
  const data = await res.json();
  return data.services ?? [];
}

export async function getProfiles(): Promise<Profile[]> {
  const res = await fetch('/api/profiles');
  if (!res.ok) {
    throw new Error('Failed to load profiles');
  }
  const data = await res.json();
  return data.profiles ?? [];
}
