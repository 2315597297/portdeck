import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { api } from '../api';
import { useI18n } from '../i18n';
import type { DeckGroup, GroupColor } from '../types';
import { ServiceCard } from './ServiceCard';
import { DragGhostCard } from './deck/DragGhostCard';
import { FloatingGroupDock } from './deck/FloatingGroupDock';
import { GroupRail } from './deck/GroupRail';
import { GroupSection } from './deck/GroupSection';
import { nextGroupColor, resolveGroupColor, type DeckBoardProps, type DeckEntry } from './deck/deckTypes';
import { useDeckDragDrop } from './deck/useDeckDragDrop';

export { resolveGroupColor, type DeckEntry };

export function DeckBoard({
  entries,
  groups,
  selectedGroup,
  onSelectGroup,
  viewMode,
  showNodeBadge,
  localNodeId,
  onInspect,
  onAction,
  onTogglePin,
  onSwitchToCustomSort,
  onSnapshotUpdate,
  onToast,
}: DeckBoardProps) {
  const { t } = useI18n();

  const [hoveredGroupPill, setHoveredGroupPill] = useState<string | null>(null);
  const [creatingGroup, setCreatingGroup] = useState(false);
  const [newGroupName, setNewGroupName] = useState('');
  const [newGroupColor, setNewGroupColor] = useState<GroupColor>('orange');
  const [editingGroupId, setEditingGroupId] = useState<string | null>(null);
  const [editingGroupName, setEditingGroupName] = useState('');

  const newGroupInputRef = useRef<HTMLInputElement>(null);
  const editGroupInputRef = useRef<HTMLInputElement>(null);
  const groupRailRef = useRef<HTMLDivElement | null>(null);
  const floatingDockRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (creatingGroup) {
      setTimeout(() => newGroupInputRef.current?.focus(), 20);
    }
  }, [creatingGroup]);

  useEffect(() => {
    if (editingGroupId) {
      setTimeout(() => {
        editGroupInputRef.current?.focus();
        editGroupInputRef.current?.select();
      }, 30);
    }
  }, [editingGroupId]);

  const groupMap = useMemo(() => {
    const m = new Map<string, DeckGroup>();
    for (const g of groups) m.set(g.id, g);
    return m;
  }, [groups]);

  const handleCreatedGroupFromDrag = useCallback((group: DeckGroup) => {
    setEditingGroupId(group.id);
    setEditingGroupName(group.name);
  }, []);

  const {
    dragState,
    railOffscreen,
    effectiveEntries,
    overlayElRef,
    pointerPosRef,
    handleStartDrag,
    safeInspect,
  } = useDeckDragDrop({
    entries,
    groups,
    groupMap,
    groupRailRef,
    floatingDockRef,
    onInspect,
    onSwitchToCustomSort,
    onSnapshotUpdate,
    onToast,
    onCreatedGroup: handleCreatedGroupFromDrag,
  });

  // Group CRUD handlers.
  const handleCreateGroupSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const clean = newGroupName.trim();
    if (!clean) return;
    try {
      const res = await api.createGroup(clean, newGroupColor);
      onSnapshotUpdate(res.snapshot);
      onToast(t('groups.createdToast', { name: res.group.name }));
      setNewGroupName('');
      setCreatingGroup(false);
    } catch (err) {
      onToast(err instanceof Error ? err.message : 'Failed to create group');
    }
  };

  const handleCommitRename = async (groupId: string) => {
    const clean = editingGroupName.trim();
    setEditingGroupId(null);
    if (!clean) return;
    const cur = groupMap.get(groupId);
    if (cur && cur.name === clean) return;
    try {
      const res = await api.updateGroup(groupId, { name: clean });
      onSnapshotUpdate(res.snapshot);
    } catch (err) {
      onToast(err instanceof Error ? err.message : 'Rename failed');
    }
  };

  const handleCycleColor = async (group: DeckGroup) => {
    try {
      const res = await api.updateGroup(group.id, { color: nextGroupColor(group.color) });
      onSnapshotUpdate(res.snapshot);
    } catch {
      // ignore transient errors
    }
  };

  const handleToggleCollapse = async (group: DeckGroup) => {
    try {
      const res = await api.updateGroup(group.id, { collapsed: !group.collapsed });
      onSnapshotUpdate(res.snapshot);
    } catch {
      // ignore transient errors
    }
  };

  const handleMoveGroupOrder = async (groupId: string, dir: -1 | 1) => {
    const idx = groups.findIndex((g) => g.id === groupId);
    const targetIdx = idx + dir;
    if (idx < 0 || targetIdx < 0 || targetIdx >= groups.length) return;
    const nextIds = groups.map((g) => g.id);
    const [moved] = nextIds.splice(idx, 1);
    nextIds.splice(targetIdx, 0, moved);
    try {
      const res = await api.saveDeckLayout({ group_order: nextIds });
      onSnapshotUpdate(res.snapshot);
    } catch {
      // ignore transient errors
    }
  };

  const handleDissolveGroup = async (group: DeckGroup) => {
    try {
      const res = await api.deleteGroup(group.id);
      if (selectedGroup === group.id) onSelectGroup('all');
      onSnapshotUpdate(res.snapshot);
      onToast(t('groups.dissolvedToast', { name: group.name }));
    } catch (err) {
      onToast(err instanceof Error ? err.message : 'Delete group failed');
    }
  };

  const { groupedMap, ungroupedEntries } = useMemo(() => {
    const map = new Map<string, DeckEntry[]>();
    for (const g of groups) map.set(g.id, []);
    const ungrouped: DeckEntry[] = [];
    for (const entry of effectiveEntries) {
      if (entry.collection && map.has(entry.collection)) {
        map.get(entry.collection)!.push(entry);
      } else {
        ungrouped.push(entry);
      }
    }
    return { groupedMap: map, ungroupedEntries: ungrouped };
  }, [effectiveEntries, groups]);

  const isDragging = Boolean(dragState);
  const activeDropPill = dragState?.dropIntent.kind === 'pill' ? dragState.dropIntent.collectionId : null;
  const activeCreateDrop = dragState?.dropIntent.kind === 'create-group';
  const activeMergeKey = dragState?.dropIntent.kind === 'merge' ? dragState.dropIntent.targetKey : null;
  const activeMergeLabel = dragState?.dropIntent.kind === 'merge' ? dragState.dropIntent.label : undefined;

  const renderCardGrid = (list: DeckEntry[]) => {
    const wrapperClass =
      viewMode === 'list' ? 'space-y-2' : 'grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4';
    return (
      <div className={wrapperClass}>
        {list.map((entry) => (
          <ServiceCard
            key={entry.key}
            cardKey={entry.key}
            service={entry.lead}
            members={entry.members}
            stackTitle={entry.stackTitle}
            localNodeId={localNodeId}
            viewMode={viewMode}
            showNodeBadge={showNodeBadge}
            isDragSource={dragState?.activeKey === entry.key}
            isMergeTarget={activeMergeKey === entry.key}
            mergeTargetLabel={activeMergeKey === entry.key ? activeMergeLabel : undefined}
            onStartDrag={handleStartDrag}
            onInspect={safeInspect}
            onAction={onAction}
            onTogglePin={onTogglePin}
            onToast={onToast}
          />
        ))}
      </div>
    );
  };

  const renderGroupSection = (group: DeckGroup, idx: number, showReorderControls: boolean) => (
    <GroupSection
      key={group.id}
      group={group}
      idx={idx}
      totalGroups={groups.length}
      items={groupedMap.get(group.id) || []}
      showReorderControls={showReorderControls}
      isDropHighlighted={isDragging && activeDropPill === group.id}
      isEditing={editingGroupId === group.id}
      editingGroupName={editingGroupName}
      editGroupInputRef={editGroupInputRef}
      onChangeEditingName={setEditingGroupName}
      onStartEdit={(g) => {
        setEditingGroupId(g.id);
        setEditingGroupName(g.name);
      }}
      onCancelEdit={() => setEditingGroupId(null)}
      onCommitRename={(id) => void handleCommitRename(id)}
      onToggleCollapse={(g) => void handleToggleCollapse(g)}
      onCycleColor={(g) => void handleCycleColor(g)}
      onMoveGroupOrder={(id, dir) => void handleMoveGroupOrder(id, dir)}
      onDissolveGroup={(g) => void handleDissolveGroup(g)}
      renderCardGrid={renderCardGrid}
    />
  );

  return (
    <div className="space-y-5">
      <GroupRail
        railRef={groupRailRef}
        groups={groups}
        groupedMap={groupedMap}
        totalCount={effectiveEntries.length}
        ungroupedCount={ungroupedEntries.length}
        selectedGroup={selectedGroup}
        hoveredGroupPill={hoveredGroupPill}
        isDragging={isDragging}
        hasDragSourceCollection={Boolean(dragState?.sourceCollection)}
        activeDropPill={activeDropPill}
        activeCreateDrop={activeCreateDrop}
        creatingGroup={creatingGroup}
        newGroupName={newGroupName}
        newGroupColor={newGroupColor}
        newGroupInputRef={newGroupInputRef}
        onHoverPill={setHoveredGroupPill}
        onSelectGroup={onSelectGroup}
        onStartCreateGroup={() => setCreatingGroup(true)}
        onCancelCreateGroup={() => {
          setCreatingGroup(false);
          setNewGroupName('');
        }}
        onChangeNewGroupName={setNewGroupName}
        onChangeNewGroupColor={setNewGroupColor}
        onSubmitCreateGroup={handleCreateGroupSubmit}
      />

      {selectedGroup === 'all' ? (
        groups.length === 0 ? (
          <div data-drop-group-section="">{renderCardGrid(effectiveEntries)}</div>
        ) : (
          <div className="space-y-6">
            {groups.map((g, idx) => renderGroupSection(g, idx, true))}

            {(ungroupedEntries.length > 0 || (isDragging && dragState?.sourceCollection)) && (
              <section
                data-drop-group-section=""
                className="rounded-2xl border p-4 transition-colors"
                style={{
                  background: isDragging && activeDropPill === '' ? 'rgba(249, 115, 22, 0.06)' : 'transparent',
                  borderColor:
                    isDragging && activeDropPill === '' ? 'rgba(249, 115, 22, 0.7)' : 'var(--border-hairline)',
                }}
              >
                <div className="mb-3 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span
                      className="text-xs font-semibold uppercase tracking-wider"
                      style={{ color: 'var(--text-secondary)' }}
                    >
                      {t('groups.ungrouped')}
                    </span>
                    <span className="font-mono-tech text-[11px]" style={{ color: 'var(--text-muted)' }}>
                      {ungroupedEntries.length}
                    </span>
                  </div>
                </div>
                {ungroupedEntries.length > 0 ? (
                  renderCardGrid(ungroupedEntries)
                ) : (
                  <div
                    data-drop-group-box="__UNGROUPED__"
                    className="flex min-h-[88px] items-center justify-center rounded-xl border border-dashed text-xs"
                    style={{
                      borderColor: 'var(--border-strong)',
                      color: 'var(--text-muted)',
                    }}
                  >
                    {t('groups.ungroupDropHint')}
                  </div>
                )}
              </section>
            )}
          </div>
        )
      ) : selectedGroup === 'ungrouped' ? (
        <div data-drop-group-section="">{renderCardGrid(ungroupedEntries)}</div>
      ) : (
        (() => {
          const grp = groupMap.get(selectedGroup);
          if (!grp) return renderCardGrid(effectiveEntries);
          return renderGroupSection(grp, 0, false);
        })()
      )}

      {isDragging && railOffscreen && (
        <FloatingGroupDock
          dockRef={floatingDockRef}
          groups={groups}
          groupedMap={groupedMap}
          ungroupedCount={ungroupedEntries.length}
          hasDragSourceCollection={Boolean(dragState?.sourceCollection)}
          activeDropPill={activeDropPill}
          activeCreateDrop={activeCreateDrop}
        />
      )}

      {/* Floating drag preview portal driven by rAF transform updates */}
      {typeof document !== 'undefined' &&
        dragState &&
        createPortal(
          <div
            ref={(node) => {
              overlayElRef.current = node;
              if (node) {
                const p = pointerPosRef.current;
                const tx = dragState.compactGhost ? p.x + 16 : p.x - 108;
                const ty = dragState.compactGhost ? p.y + 14 : p.y - 36;
                node.style.transform = `translate3d(${tx.toFixed(1)}px, ${ty.toFixed(1)}px, 0)`;
              }
            }}
            data-drag-ghost={dragState.compactGhost ? 'compact' : 'card'}
            style={{
              position: 'fixed',
              top: 0,
              left: 0,
              zIndex: 9999,
              pointerEvents: 'none',
              willChange: 'transform',
            }}
          >
            <DragGhostCard
              entry={dragState.activeEntry}
              compact={dragState.compactGhost}
              dropIntent={dragState.dropIntent}
            />
          </div>,
          document.body
        )}
    </div>
  );
}
