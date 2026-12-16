import type { DeckGroup, JoinTokenResponse, Service, Snapshot } from './types';

async function reqJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  getSnapshot: () => reqJSON<Snapshot>('/api/v1/snapshot'),

  subscribeSnapshot: (onData: (snap: Snapshot) => void, onStatus?: (connected: boolean) => void) => {
    const es = new EventSource('/api/v1/events');
    es.addEventListener('snapshot', (ev: MessageEvent) => {
      try {
        onData(JSON.parse(ev.data));
        onStatus?.(true);
      } catch {
        // ignore parse glitch
      }
    });
    es.onopen = () => onStatus?.(true);
    es.onerror = () => onStatus?.(false);
    return () => es.close();
  },

  triggerScan: () => reqJSON<Snapshot>('/api/v1/scan', { method: 'POST' }),

  createService: (payload: Record<string, unknown>) =>
    reqJSON<Service>('/api/v1/services', { method: 'POST', body: JSON.stringify(payload) }),

  patchService: (id: string, payload: Record<string, unknown>) =>
    reqJSON<Service>(`/api/v1/services/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  deleteService: (id: string) =>
    reqJSON<{ deleted: boolean }>(`/api/v1/services/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),

  serviceAction: (
    id: string,
    action: 'stop' | 'kill' | 'open_folder' | 'focus_app'
  ) =>
    reqJSON<{ ok: boolean; state?: string }>(`/api/v1/services/${encodeURIComponent(id)}/action`, {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),

  uploadCover: (dataUrl: string, filename?: string) =>
    reqJSON<{ url: string }>('/api/v1/covers', {
      method: 'POST',
      body: JSON.stringify({ data_url: dataUrl, filename }),
    }),

  createJoinToken: (label?: string) =>
    reqJSON<JoinTokenResponse>('/api/v1/cluster/join-token', {
      method: 'POST',
      body: JSON.stringify({ label: label || '' }),
    }),

  allowFirewall: () =>
    reqJSON<{ ok: boolean; firewall?: { blocked: boolean; reason?: string; fix_cmd?: string } }>(
      '/api/v1/cluster/allow-firewall',
      { method: 'POST' }
    ),

  deleteNode: (nodeId: string) =>
    reqJSON<{ deleted: boolean }>(`/api/v1/cluster/nodes/${encodeURIComponent(nodeId)}`, {
      method: 'DELETE',
    }),

  setActiveUI: (id: string) =>
    reqJSON<{ active: string }>('/api/v1/ui/active', {
      method: 'POST',
      body: JSON.stringify({ id }),
    }),

  getUIContract: () => reqJSON<Record<string, unknown>>('/api/v1/ui-contract'),

  callMCPStatusTest: () =>
    reqJSON<Record<string, unknown>>('/mcp', {
      method: 'POST',
      body: JSON.stringify({
        jsonrpc: '2.0',
        id: 1,
        method: 'tools/call',
        params: { name: 'portdeck', arguments: { action: 'status' } },
      }),
    }),

  batchOrganize: (items: Record<string, unknown>[]) =>
    reqJSON<{ updated: number; snapshot: Snapshot }>('/api/v1/services/batch-organize', {
      method: 'POST',
      body: JSON.stringify({ items }),
    }),

  createGroup: (name: string, color?: string) =>
    reqJSON<{ group: DeckGroup; snapshot: Snapshot }>('/api/v1/groups', {
      method: 'POST',
      body: JSON.stringify({ name, color }),
    }),

  updateGroup: (
    id: string,
    patch: { name?: string; color?: string; collapsed?: boolean; order?: number }
  ) =>
    reqJSON<{ group: DeckGroup; snapshot: Snapshot }>(`/api/v1/groups/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(patch),
    }),

  deleteGroup: (id: string) =>
    reqJSON<{ deleted: boolean; snapshot: Snapshot }>(`/api/v1/groups/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),

  saveDeckLayout: (payload: {
    card_order?: string[];
    group_order?: string[];
    create_group_name?: string;
    create_group_color?: string;
    assignments?: { service_ids: string[]; collection: string }[];
  }) =>
    reqJSON<{ created_group?: DeckGroup; snapshot: Snapshot }>('/api/v1/deck/layout', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  fetchCover: (target: string, source: string, isGroup = false) =>
    reqJSON<{ url: string; updated: number }>('/api/v1/covers/fetch', {
      method: 'POST',
      body: JSON.stringify({ target, source, is_group: isGroup }),
    }),
};

/**
 * Rejects dangerous URI schemes (javascript:, vbscript:, data:) before binding to <a href>.
 * When allowCustomSchemes is false, only http:// and https:// URLs are permitted.
 */
export function sanitizeHref(raw: string | undefined, allowCustomSchemes = false): string {
  const s = (raw || '').trim();
  if (!s) return '#';
  const low = s.toLowerCase();
  if (low.startsWith('http://') || low.startsWith('https://')) {
    return s;
  }
  if (allowCustomSchemes) {
    if (low.startsWith('javascript:') || low.startsWith('vbscript:') || low.startsWith('data:')) {
      return '#';
    }
    if (/^[a-z][a-z0-9+.-]*:/.test(low)) {
      return s;
    }
  }
  return '#';
}

/**
 * Resolves the direct target URL for a service or bookmarked website.
 * PortDeck is strictly an information-collection & direct-jump console:
 * links ALWAYS go straight to the real target URL with zero proxy/wake interception.
 */
export function resolveOpenUrl(svc: Service, _localNodeId?: string): string {
  if (svc.direct_url) return sanitizeHref(svc.direct_url);
  if (svc.target_url) return sanitizeHref(svc.target_url);
  if (svc.port > 0) {
    const bind =
      svc.bind_addr && svc.bind_addr !== '0.0.0.0' && svc.bind_addr !== '::' && svc.bind_addr !== '*'
        ? svc.bind_addr
        : '127.0.0.1';
    const dp = svc.default_path && svc.default_path !== '/' ? (svc.default_path.startsWith('/') ? svc.default_path : `/${svc.default_path}`) : '';
    return `http://${bind}:${svc.port}${dp}`;
  }
  return '#';
}

export interface AttributedRAM {
  /** Fair-share attributed RAM in MB (sums cleanly across cards, groups, and host) */
  mb: number;
  /** True when at least one underlying PID is shared with other ports outside this card/group */
  isSharedPartial: boolean;
  /** Combined exclusive RAM of any partially-shared PID(s), for tooltip clarity */
  sharedHostMB: number;
  /** Highest shared port count among partially-shared PIDs */
  maxSharedPorts: number;
  /** Number of unique OS processes contributing to this set */
  processCount: number;
}

/**
 * Computes deduplicated, fair-share attributed RAM across a card's stacked ports or a group's cards.
 * - Exclusive process trees already stop at child TCP listeners (no parent swallowing child APIs).
 * - If 1 PID serves N ports across different cards (e.g. a multi-site static launcher on 3100-3113),
 *   each card receives (k / N) of that PID's RAM where k is how many of those ports live on this card.
 * - When all N ports live in the same card/group (e.g. a desktop app with 5 ports, or a Web Projects group holding 14 sites),
 *   k / N == 1, so the sum equals the exact physical RAM without double-counting.
 */
export function computeAttributedRAM(members: Service[]): AttributedRAM {
  const byPid = new Map<
    string,
    { ports: Set<number>; sharedPorts: number; memMB: number; treePids: Set<number>; fallbackCount: number }
  >();
  let unattributedMB = 0;

  for (const m of members) {
    if (m.status !== 'running' && m.status !== 'starting') continue;
    if (!m.pid) {
      unattributedMB += m.memory_mb || 0;
      continue;
    }
    const key = `${m.node_id || 'local'}:${m.pid}`;
    let bucket = byPid.get(key);
    if (!bucket) {
      bucket = {
        ports: new Set<number>(),
        sharedPorts: 1,
        memMB: 0,
        treePids: new Set<number>(),
        fallbackCount: 1,
      };
      byPid.set(key, bucket);
    }
    if (m.port > 0) bucket.ports.add(m.port);
    if ((m.shared_port_count || 1) > bucket.sharedPorts) {
      bucket.sharedPorts = m.shared_port_count || 1;
    }
    if ((m.memory_mb || 0) > bucket.memMB) {
      bucket.memMB = m.memory_mb || 0;
    }
    if ((m.process_count || 1) > bucket.fallbackCount) {
      bucket.fallbackCount = m.process_count || 1;
    }
    if (m.process_tree && m.process_tree.length > 0) {
      for (const node of m.process_tree) {
        if (node.pid) bucket.treePids.add(node.pid);
      }
    } else {
      bucket.treePids.add(m.pid);
    }
  }

  let totalMB = unattributedMB;
  let isSharedPartial = false;
  let sharedHostMB = 0;
  let maxSharedPorts = 1;
  const uniqueProcessPids = new Set<string>();
  let fallbackProcessCount = 0;

  for (const [pidKey, b] of byPid.entries()) {
    const localPorts = Math.max(1, b.ports.size);
    const totalPorts = Math.max(localPorts, b.sharedPorts);
    const ratio = localPorts / totalPorts;
    totalMB += b.memMB * ratio;
    if (localPorts < totalPorts) {
      isSharedPartial = true;
      sharedHostMB += b.memMB;
      if (totalPorts > maxSharedPorts) maxSharedPorts = totalPorts;
    }
    const nodePrefix = pidKey.split(':')[0];
    if (b.treePids.size > 0) {
      for (const p of b.treePids) uniqueProcessPids.add(`${nodePrefix}:${p}`);
    } else {
      fallbackProcessCount += b.fallbackCount;
    }
  }

  return {
    mb: totalMB,
    isSharedPartial,
    sharedHostMB,
    maxSharedPorts,
    processCount: Math.max(uniqueProcessPids.size + fallbackProcessCount, members.length > 0 ? 1 : 0),
  };
}

export function formatRAM(mb: number): string {
  if (!mb || mb <= 0) return '0 MB';
  if (mb >= 1024) return `${(mb / 1024).toFixed(2)} GB`;
  if (mb < 10) return `${mb.toFixed(1)} MB`;
  return `${Math.round(mb)} MB`;
}

export function formatDuration(seconds: number): string {
  if (!seconds || seconds < 60) return `${Math.max(0, Math.floor(seconds || 0))}s`;
  const m = Math.floor(seconds / 60);
  if (m < 60) return `${m}m`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ${m % 60}m`;
  const d = Math.floor(h / 24);
  return `${d}d ${h % 24}h`;
}
