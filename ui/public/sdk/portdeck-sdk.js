/**
 * PortDeck Zero-Dependency SDK for Custom UIs
 * Drop a custom index.html inside ~/.portdeck/ui/<your-theme>/ and load /sdk/portdeck-sdk.js
 */
(function (global) {
  function createClient(baseUrl = '') {
    const base = baseUrl.replace(/\/$/, '');
    async function json(path, opts = {}) {
      const res = await fetch(base + path, {
        ...opts,
        headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) },
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
      return data;
    }
    return {
      getSnapshot: () => json('/api/v1/snapshot'),
      subscribe(onSnapshot) {
        const es = new EventSource(base + '/api/v1/events');
        es.addEventListener('snapshot', (e) => {
          try { onSnapshot(JSON.parse(e.data)); } catch (_) {}
        });
        return () => es.close();
      },
      scan: () => json('/api/v1/scan', { method: 'POST' }),
      createService: (payload) => json('/api/v1/services', { method: 'POST', body: JSON.stringify(payload) }),
      updateService: (id, patch) => json(`/api/v1/services/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify(patch) }),
      deleteService: (id) => json(`/api/v1/services/${encodeURIComponent(id)}`, { method: 'DELETE' }),
      batchOrganize: (items) => json('/api/v1/services/batch-organize', { method: 'POST', body: JSON.stringify({ items }) }),
      action: (id, action) => json(`/api/v1/services/${encodeURIComponent(id)}/action`, { method: 'POST', body: JSON.stringify({ action }) }),
      createGroup: (name, color) => json('/api/v1/groups', { method: 'POST', body: JSON.stringify({ name, color }) }),
      updateGroup: (id, patch) => json(`/api/v1/groups/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify(patch) }),
      deleteGroup: (id) => json(`/api/v1/groups/${encodeURIComponent(id)}`, { method: 'DELETE' }),
      saveDeckLayout: (payload) => json('/api/v1/deck/layout', { method: 'POST', body: JSON.stringify(payload) }),
      switchUI: (themeId) => json('/api/v1/ui/active', { method: 'POST', body: JSON.stringify({ id: themeId }) }),
      createJoinToken: (label) => json('/api/v1/cluster/join-token', { method: 'POST', body: JSON.stringify({ label }) }),
    };
  }
  global.PortDeckSDK = { createClient };
})(window);
