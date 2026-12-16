import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import {
  ChevronRight,
  Layers,
  LayoutGrid,
  List,
  Plus,
  RefreshCw,
  Shield,
  SlidersHorizontal,
} from 'lucide-react';
import { api, formatRAM } from './api';
import { AddServiceModal } from './components/AddServiceModal';
import { ClusterModal } from './components/ClusterModal';
import { CommandPalette } from './components/CommandPalette';
import { DeckBoard, type DeckEntry } from './components/DeckBoard';
import { Dropdown } from './components/Dropdown';
import { Header } from './components/Header';
import { InspectorDrawer } from './components/InspectorDrawer';
import { InteractiveDotGrid } from './components/InteractiveDotGrid';
import { McpModal } from './components/McpModal';
import { MagneticButton, SPRING_SNAPPY, SPRING_VISCOUS } from './components/MotionPrimitives';
import { ThemeModal } from './components/ThemeModal';
import { useI18n } from './i18n';
import type { AutoGroupReason, Service, Snapshot } from './types';

type FilterTab = 'all' | 'running' | 'bookmarks' | 'discovered' | 'stopped';
type SortMode = 'smart' | 'memory' | 'port' | 'name';

export default function App() {
  const { t } = useI18n();
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [connected, setConnected] = useState(false);
  const [scanning, setScanning] = useState(false);

  const [theme, setTheme] = useState<'dark' | 'light'>(() => {
    const saved = localStorage.getItem('portdeck-theme');
    return saved === 'light' ? 'light' : 'dark';
  });

  const [selectedNode, setSelectedNode] = useState<string>('all');
  const [selectedGroup, setSelectedGroup] = useState<string>('all');
  const [filterTab, setFilterTab] = useState<FilterTab>('all');
  const [hoveredFilter, setHoveredFilter] = useState<FilterTab | null>(null);
  const [sortMode, setSortMode] = useState<SortMode>('smart');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [stackByGroup, setStackByGroup] = useState<boolean>(() => {
    const saved = localStorage.getItem('portdeck-stack');
    return saved === null ? true : saved === 'true';
  });
  const [showSystem, setShowSystem] = useState(false);

  const [inspectedId, setInspectedId] = useState<string | null>(null);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [addOpen, setAddOpen] = useState(false);
  const [clusterOpen, setClusterOpen] = useState(false);
  const [mcpOpen, setMcpOpen] = useState(false);
  const [themesOpen, setThemesOpen] = useState(false);
  const [toast, setToast] = useState<string | null>(null);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('portdeck-theme', theme);
  }, [theme]);

  useEffect(() => {
    localStorage.setItem('portdeck-stack', String(stackByGroup));
  }, [stackByGroup]);

  const pendingSnapRef = useRef<Snapshot | null>(null);

  useEffect(() => {
    const applySnap = (snap: Snapshot) => {
      if (document.body.classList.contains('portdeck-dragging')) {
        pendingSnapRef.current = snap;
        return;
      }
      setSnapshot(snap);
    };
    api.getSnapshot().then(applySnap).catch(() => {});
    const unsub = api.subscribeSnapshot(applySnap, setConnected);
    const onPointerUp = () => {
      if (pendingSnapRef.current) {
        const queued = pendingSnapRef.current;
        pendingSnapRef.current = null;
        setSnapshot(queued);
      }
    };
    window.addEventListener('pointerup', onPointerUp, { passive: true });
    return () => {
      unsub();
      window.removeEventListener('pointerup', onPointerUp);
    };
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    setTimeout(() => setToast((cur) => (cur === msg ? null : cur)), 2800);
  }, []);

  const refresh = useCallback(async () => {
    try {
      const snap = await api.getSnapshot();
      setSnapshot(snap);
    } catch {
      // ignore
    }
  }, []);

  const triggerScan = async () => {
    setScanning(true);
    try {
      const snap = await api.triggerScan();
      setSnapshot(snap);
      showToast(t('toasts.scanRefreshed'));
    } finally {
      setTimeout(() => setScanning(false), 350);
    }
  };

  const handleAction = useCallback(
    async (svc: Service, action: 'stop' | 'kill' | 'focus_app') => {
      try {
        await api.serviceAction(svc.id, action);
        if (action === 'focus_app') {
          showToast(t('toasts.appFocused', { name: svc.auto_group || svc.name }));
        } else {
          showToast(t('toasts.actionDone', { name: svc.name, action }));
          refresh();
        }
      } catch (e) {
        showToast(e instanceof Error ? e.message : 'Action failed');
      }
    },
    [refresh, showToast, t]
  );

  const handleTogglePin = useCallback(
    async (svc: Service) => {
      try {
        await api.patchService(svc.id, { pinned: !svc.pinned });
        refresh();
      } catch (e) {
        showToast(e instanceof Error ? e.message : 'Pin update failed');
      }
    },
    [refresh, showToast]
  );

  const handleInspect = useCallback((s: Service) => setInspectedId(s.id), []);
  const handleSwitchToCustomSort = useCallback(() => setSortMode('smart'), []);

  const allServices = snapshot?.services || [];
  const allGroups = snapshot?.groups || [];
  const persistedCardOrder = snapshot?.card_order || [];

  const { deckEntries, systemServices, tabCounts } = useMemo(() => {
    const byNode =
      selectedNode === 'all'
        ? allServices
        : allServices.filter((s) => s.node_id === selectedNode);

    const sys = byNode.filter((s) => s.is_system || s.hidden);
    const nonSys = byNode.filter((s) => !s.is_system && !s.hidden);
    const counts = {
      all: nonSys.length,
      running: nonSys.filter((s) => s.status === 'running' || s.status === 'starting').length,
      bookmarks: nonSys.filter((s) => s.mode === 'bookmark' || s.mode === 'managed' || s.mode === 'registered').length,
      discovered: nonSys.filter((s) => s.mode === 'discovered').length,
      stopped: nonSys.filter((s) => s.status === 'stopped' || s.status === 'error').length,
    };

    let list = nonSys;
    switch (filterTab) {
      case 'running':
        list = list.filter((s) => s.status === 'running' || s.status === 'starting');
        break;
      case 'bookmarks':
        list = list.filter((s) => s.mode === 'bookmark' || s.mode === 'managed' || s.mode === 'registered');
        break;
      case 'discovered':
        list = list.filter((s) => s.mode === 'discovered');
        break;
      case 'stopped':
        list = list.filter((s) => s.status === 'stopped' || s.status === 'error');
        break;
    }

    const sorted = [...list];
    if (sortMode === 'memory') {
      sorted.sort((a, b) => (b.memory_mb !== a.memory_mb ? b.memory_mb - a.memory_mb : a.port - b.port));
    } else if (sortMode === 'port') {
      sorted.sort((a, b) => a.port - b.port);
    } else if (sortMode === 'name') {
      sorted.sort((a, b) => a.name.localeCompare(b.name));
    }

    let entries: DeckEntry[] = [];
    if (!stackByGroup) {
      entries = sorted.map((s) => ({
        key: s.id,
        lead: s,
        members: [s],
        stackTitle: s.name,
        mergeReason: '',
        collection: s.collection || '',
      }));
    } else {
      const buckets = new Map<string, DeckEntry>();
      for (const s of sorted) {
        // Universal rule-based merging for multi-port apps (Web + API of same app):
        // Priority 1: Explicit Stack Group -> Priority 2: Universal OS/Project AutoGroup -> Priority 3: Service Name
        const customGroup = s.group?.trim() || '';
        const autoGroup = s.auto_group?.trim() || '';
        const effectiveTitle = customGroup || autoGroup || s.name;
        const mergeReason: AutoGroupReason = customGroup
          ? 'custom'
          : s.auto_group_reason || 'same_process';
        const rawKey = `${s.node_id}:${customGroup ? 'grp' : 'auto'}:${effectiveTitle.toLowerCase()}`;

        const existing = buckets.get(rawKey);
        if (existing) {
          existing.members.push(s);
          if (!existing.collection && s.collection) {
            existing.collection = s.collection;
          }
          // Prefer a member with a custom cover, real icon, or HTTP web endpoint as lead
          const leadScore = (x: Service) =>
            (x.cover_url ? 8 : 0) + (x.icon_url ? 4 : 0) + (x.is_http ? 2 : 0) + (x.status === 'running' ? 1 : 0);
          if (leadScore(s) > leadScore(existing.lead)) {
            existing.lead = s;
          }
        } else {
          buckets.set(rawKey, {
            key: rawKey,
            lead: s,
            members: [s],
            stackTitle: effectiveTitle,
            mergeReason,
            collection: s.collection || '',
          });
        }
      }
      entries = Array.from(buckets.values());
    }

    // Apply persisted user drag-and-drop card order seamlessly in default 'smart' mode
    if (sortMode === 'smart' && persistedCardOrder.length > 0) {
      const orderRank = new Map<string, number>();
      persistedCardOrder.forEach((k, idx) => orderRank.set(k, idx));
      entries.sort((a, b) => {
        const ra = orderRank.has(a.key) ? orderRank.get(a.key)! : 999999;
        const rb = orderRank.has(b.key) ? orderRank.get(b.key)! : 999999;
        if (ra !== rb) return ra - rb;
        return 0;
      });
    }

    return { deckEntries: entries, systemServices: sys, tabCounts: counts };
  }, [allServices, selectedNode, filterTab, sortMode, stackByGroup, persistedCardOrder]);

  const inspectedService = useMemo(
    () => allServices.find((s) => s.id === inspectedId) || null,
    [allServices, inspectedId]
  );

  const inspectedEntry = useMemo(() => {
    if (!inspectedService || !stackByGroup) return null;
    const match = deckEntries.find((e) => e.members.some((m) => m.id === inspectedService.id));
    return match && match.members.length > 1 ? match : null;
  }, [inspectedService, deckEntries, stackByGroup]);

  const showNodeBadge = useMemo(() => {
    if (selectedNode !== 'all') return false;
    const distinctNodes = new Set(deckEntries.map((e) => e.lead.node_id).filter(Boolean));
    return distinctNodes.size > 1;
  }, [deckEntries, selectedNode]);
  const localNodeId = useMemo(
    () => snapshot?.nodes?.find((n) => n.is_local)?.id,
    [snapshot?.nodes]
  );

  return (
    <div className="relative min-h-screen pb-16">
      <InteractiveDotGrid theme={theme} />

      <div className="relative z-10">
        <Header
          snapshot={snapshot}
          connected={connected}
          scanning={scanning}
          theme={theme}
          selectedNode={selectedNode}
          onSelectNode={setSelectedNode}
          onToggleTheme={() => setTheme((tMode) => (tMode === 'dark' ? 'light' : 'dark'))}
          onScan={triggerScan}
          onOpenPalette={() => setPaletteOpen(true)}
          onOpenAdd={() => setAddOpen(true)}
          onOpenCluster={() => setClusterOpen(true)}
          onOpenMcp={() => setMcpOpen(true)}
          onOpenThemes={() => setThemesOpen(true)}
          onLocaleChanged={(name) => showToast(t('toasts.languageSwitched', { name }))}
        />

        <main className="mx-auto max-w-[1440px] px-5 pt-6">
          {/* Filter tabs and view controls */}
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
            <div
              onMouseLeave={() => setHoveredFilter(null)}
              className="inline-flex max-w-full flex-wrap items-center gap-0.5 rounded-xl border p-1 text-xs"
              style={{
                background: 'var(--bg-inset)',
                borderColor: 'var(--border-hairline)',
              }}
            >
              {(
                [
                  ['all', t('filters.all'), tabCounts.all],
                  ['running', t('filters.live'), tabCounts.running],
                  ['discovered', t('filters.discovered'), tabCounts.discovered],
                  ...(tabCounts.bookmarks > 0
                    ? ([['bookmarks', t('filters.bookmarks'), tabCounts.bookmarks]] as const)
                    : []),
                  ...(tabCounts.stopped > 0
                    ? ([['stopped', t('filters.stopped'), tabCounts.stopped]] as const)
                    : []),
                ] as const
              ).map(([key, label, count]) => {
                const active = filterTab === key;
                const isHover = hoveredFilter === key;
                return (
                  <motion.button
                    key={key}
                    type="button"
                    data-active={active}
                    whileTap={{ scale: 0.96 }}
                    onMouseEnter={() => setHoveredFilter(key)}
                    onClick={() => setFilterTab(key)}
                    className="rail-tab relative inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium"
                  >
                    {isHover && !active && (
                      <motion.span
                        layoutId="filter-hover-pill"
                        transition={SPRING_SNAPPY}
                        className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-lg"
                      />
                    )}
                    {active && (
                      <motion.span
                        layoutId="filter-active-pill"
                        transition={SPRING_SNAPPY}
                        className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-lg"
                      />
                    )}
                    <span className="relative z-10">{label}</span>
                    <span className="relative z-10 font-mono-tech text-[10px] opacity-65">
                      {count}
                    </span>
                  </motion.button>
                );
              })}
            </div>

            <div className="flex shrink-0 flex-wrap items-center gap-2 text-xs">
              {/* Same-app stack grouping toggle */}
              <MagneticButton
                onClick={() => setStackByGroup((v) => !v)}
                title={t('view.stackTooltip')}
                className={`${
                  stackByGroup ? 'ctrl-btn-strong' : 'ctrl-btn-muted'
                } inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs font-medium`}
              >
                <span
                  className={`h-1.5 w-1.5 rounded-full transition-colors ${
                    stackByGroup ? 'bg-emerald-400 shadow-[0_0_6px_rgba(16,185,129,0.6)]' : 'bg-zinc-600'
                  }`}
                />
                <Layers className="h-3.5 w-3.5 opacity-80" />
                <span>{t('view.stackLabel')}</span>
              </MagneticButton>

              <Dropdown<SortMode>
                value={sortMode}
                onChange={setSortMode}
                icon={<SlidersHorizontal className="h-3 w-3" />}
                minWidth={190}
                options={[
                  { value: 'smart', label: t('sort.smart') },
                  { value: 'memory', label: t('sort.memory') },
                  { value: 'port', label: t('sort.port') },
                  { value: 'name', label: t('sort.name') },
                ]}
              />

              <div
                className="inline-flex shrink-0 rounded-lg border p-0.5"
                style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
              >
                {(
                  [
                    ['grid', t('view.gridTooltip'), LayoutGrid],
                    ['list', t('view.listTooltip'), List],
                  ] as const
                ).map(([mode, title, Icon]) => {
                  const active = viewMode === mode;
                  return (
                    <button
                      key={mode}
                      onClick={() => setViewMode(mode)}
                      className="relative cursor-pointer rounded-md p-1.5 transition-colors"
                      style={{
                        color: active ? 'var(--text-primary)' : 'var(--text-muted)',
                      }}
                      title={title}
                      aria-label={title}
                    >
                      {active && (
                        <motion.span
                          layoutId="view-mode-pill"
                          transition={SPRING_SNAPPY}
                          className="pointer-events-none absolute inset-0 rounded-md"
                          style={{ background: 'var(--bg-inset)' }}
                        />
                      )}
                      <Icon className="relative z-10 h-3.5 w-3.5" />
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          {/* Deck board with groups, reordering, and drag-to-group */}
          {deckEntries.length === 0 && allGroups.length === 0 ? (
            <motion.div
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={SPRING_VISCOUS}
              className="empty-deck-stage flex w-full flex-col items-center justify-center overflow-hidden rounded-2xl px-8 py-16 text-center"
            >
              <div className="cover-micro-grid absolute inset-0 opacity-45" />
              <div className="relative z-10 flex max-w-md flex-col items-center">
                <div
                  className="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl border"
                  style={{
                    background: 'var(--bg-surface)',
                    borderColor: 'var(--border-strong)',
                    boxShadow: 'inset 0 1px 0 var(--border-inner)',
                  }}
                >
                  <LayoutGrid className="h-5 w-5" style={{ color: 'var(--text-secondary)' }} />
                </div>
                <h2 className="text-base font-semibold tracking-tight">{t('empty.title')}</h2>
                <p
                  className="mt-2 text-xs leading-relaxed"
                  style={{ color: 'var(--text-secondary)' }}
                >
                  {t('empty.description')}
                </p>
                <div className="mt-6 flex items-center gap-2.5">
                  <MagneticButton
                    onClick={() => setAddOpen(true)}
                    className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-4 py-2 text-xs font-semibold shadow-sm"
                    style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
                  >
                    <Plus className="h-3.5 w-3.5" />
                    {t('empty.addService')}
                  </MagneticButton>
                  <MagneticButton
                    onClick={triggerScan}
                    className="ctrl-btn inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-medium"
                  >
                    <RefreshCw className="h-3.5 w-3.5" />
                    {t('empty.scanNow')}
                  </MagneticButton>
                </div>
              </div>
            </motion.div>
          ) : (
            <DeckBoard
              entries={deckEntries}
              groups={allGroups}
              selectedGroup={selectedGroup}
              onSelectGroup={setSelectedGroup}
              viewMode={viewMode}
              showNodeBadge={showNodeBadge}
              localNodeId={localNodeId}
              onInspect={handleInspect}
              onAction={handleAction}
              onTogglePin={handleTogglePin}
              onSwitchToCustomSort={handleSwitchToCustomSort}
              onSnapshotUpdate={setSnapshot}
              onToast={showToast}
            />
          )}

          {/* Collapsible System & Hidden Ports Drawer */}
          {systemServices.length > 0 && (
            <section className="mt-10 border-t pt-5" style={{ borderColor: 'var(--border-hairline)' }}>
              <button
                onClick={() => setShowSystem((v) => !v)}
                className="inline-flex cursor-pointer items-center gap-2 text-xs font-medium opacity-75 transition-opacity hover:opacity-100"
                style={{ color: 'var(--text-secondary)' }}
              >
                <motion.span
                  animate={{ rotate: showSystem ? 90 : 0 }}
                  transition={SPRING_SNAPPY}
                  className="inline-flex"
                >
                  <ChevronRight className="h-3.5 w-3.5" />
                </motion.span>
                <Shield className="h-3.5 w-3.5" />
                <span>{t('system.portsLabel', { count: systemServices.length })}</span>
              </button>

              <AnimatePresence initial={false}>
                {showSystem && (
                  <motion.div
                    initial={{ height: 0, opacity: 0 }}
                    animate={{ height: 'auto', opacity: 1 }}
                    exit={{ height: 0, opacity: 0 }}
                    transition={SPRING_VISCOUS}
                    className="overflow-hidden"
                  >
                    <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
                      {systemServices.map((s) => (
                        <motion.div
                          key={s.id}
                          whileHover={{ y: -1.5, borderColor: 'var(--border-strong)' }}
                          whileTap={{ scale: 0.99 }}
                          transition={SPRING_SNAPPY}
                          onClick={() => setInspectedId(s.id)}
                          className="flex cursor-pointer items-center justify-between rounded-xl border px-3.5 py-2.5 text-xs"
                          style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
                        >
                          <div className="flex min-w-0 items-center gap-2">
                            <span className="led-dot led-stopped" />
                            <span className="truncate font-medium">{s.name || s.process_name}</span>
                            <span className="font-mono-tech text-[11px] opacity-60">:{s.port}</span>
                            {s.hidden && (
                              <span
                                className="font-mono-tech rounded px-1.5 py-0.5 text-[9px]"
                                style={{ background: 'var(--bg-inset)', color: 'var(--text-muted)' }}
                              >
                                {t('system.hiddenTag')}
                              </span>
                            )}
                          </div>
                          <div className="flex shrink-0 items-center gap-2">
                            {s.hidden && (
                              <button
                                onClick={async (e) => {
                                  e.stopPropagation();
                                  await api.patchService(s.id, { hidden: false });
                                  refresh();
                                }}
                                className="ctrl-btn-inset rounded px-1.5 py-0.5 text-[10px]"
                              >
                                {t('system.restore')}
                              </button>
                            )}
                            <span className="font-mono-tech text-[11px]" style={{ color: 'var(--text-muted)' }}>
                              {formatRAM(s.memory_mb)}
                            </span>
                          </div>
                        </motion.div>
                      ))}
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>
            </section>
          )}
        </main>
      </div>

      {/* Slide-over inspector drawer */}
      <InspectorDrawer
        service={inspectedService}
        siblings={inspectedEntry?.members}
        stackTitle={inspectedEntry?.stackTitle}
        mergeReason={inspectedEntry?.mergeReason}
        groups={allGroups}
        localNodeId={localNodeId}
        onSelectService={(id) => setInspectedId(id)}
        onClose={() => setInspectedId(null)}
        onRefresh={refresh}
        onToast={showToast}
      />

      <CommandPalette
        open={paletteOpen}
        services={allServices}
        localNodeId={localNodeId}
        onClose={() => setPaletteOpen(false)}
        onInspect={(s) => setInspectedId(s.id)}
        onScan={triggerScan}
        onToggleTheme={() => setTheme((tMode) => (tMode === 'dark' ? 'light' : 'dark'))}
        onOpenCluster={() => setClusterOpen(true)}
        onOpenMcp={() => setMcpOpen(true)}
      />

      <AddServiceModal
        open={addOpen}
        groups={allGroups}
        defaultGroupId={selectedGroup !== 'all' && selectedGroup !== 'ungrouped' ? selectedGroup : undefined}
        onClose={() => setAddOpen(false)}
        onCreated={refresh}
        onToast={showToast}
      />

      <ClusterModal
        open={clusterOpen}
        hubPort={snapshot?.hub_port || 19800}
        nodes={snapshot?.nodes || []}
        onClose={() => setClusterOpen(false)}
        onRefresh={refresh}
        onToast={showToast}
      />

      <McpModal
        open={mcpOpen}
        hubPort={snapshot?.hub_port || 19800}
        onClose={() => setMcpOpen(false)}
      />

      <ThemeModal
        open={themesOpen}
        theme={theme}
        activeUI={snapshot?.active_ui || 'builtin'}
        availableUIs={snapshot?.available_uis || []}
        onSetTheme={setTheme}
        onClose={() => setThemesOpen(false)}
        onToast={showToast}
      />

      <AnimatePresence>
        {toast && (
          <motion.div
            key={toast}
            initial={{ opacity: 0, y: 16, scale: 0.94 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 10, scale: 0.95 }}
            transition={SPRING_SNAPPY}
            className="fixed right-5 bottom-5 z-50 rounded-xl border px-4 py-2.5 text-xs font-medium shadow-2xl backdrop-blur-xl"
            style={{
              background: 'var(--bg-elevated)',
              borderColor: 'var(--border-strong)',
              color: 'var(--text-primary)',
            }}
          >
            {toast}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
