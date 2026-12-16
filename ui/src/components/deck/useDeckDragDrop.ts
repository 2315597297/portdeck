import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { api } from '../../api';
import { useI18n } from '../../i18n';
import type { DeckGroup, Service, Snapshot } from '../../types';
import {
  cancelRunningCardAnims,
  captureCardViewportRects,
  classifyCardDropZone,
  createEmptyDropRectCache,
  playFlipTransitions,
  snapshotDropRects,
  type DropRectCache,
} from './deckGeometry';
import {
  isInteractiveTarget,
  type ActiveDragState,
  type DeckEntry,
  type DocRect,
  type PendingDrag,
} from './deckTypes';

interface UseDeckDragDropOptions {
  entries: DeckEntry[];
  groups: DeckGroup[];
  groupMap: Map<string, DeckGroup>;
  groupRailRef: React.RefObject<HTMLDivElement | null>;
  floatingDockRef: React.RefObject<HTMLDivElement | null>;
  onInspect: (svc: Service) => void;
  onSwitchToCustomSort: () => void;
  onSnapshotUpdate: (snap: Snapshot) => void;
  onToast: (msg: string) => void;
  onCreatedGroup: (group: DeckGroup) => void;
}

export function useDeckDragDrop({
  entries,
  groups,
  groupMap,
  groupRailRef,
  floatingDockRef,
  onInspect,
  onSwitchToCustomSort,
  onSnapshotUpdate,
  onToast,
  onCreatedGroup,
}: UseDeckDragDropOptions) {
  const { t } = useI18n();

  // Show a floating drop dock near the top of the viewport if dragging while scrolled past the rail.
  const [railOffscreen, setRailOffscreen] = useState(false);
  const railOffscreenRef = useRef(false);
  railOffscreenRef.current = railOffscreen;

  // Optimistic order and group assignments right after drop to avoid snap-back before SSE arrives.
  const [optimisticOrder, setOptimisticOrder] = useState<string[] | null>(null);
  const [optimisticCollections, setOptimisticCollections] = useState<Record<string, string> | null>(null);

  const [dragState, setDragState] = useState<ActiveDragState | null>(null);
  const dragStateRef = useRef<ActiveDragState | null>(null);
  dragStateRef.current = dragState;

  const pendingRef = useRef<PendingDrag | null>(null);
  const suppressClickUntilRef = useRef(0);
  const overlayElRef = useRef<HTMLDivElement | null>(null);

  // Pointer coordinates live in refs so pointermove does not trigger React renders per frame.
  const pointerPosRef = useRef({ x: 0, y: 0, lastX: 0, rot: 0, dirty: false });
  const dragFrameRafRef = useRef<number | null>(null);
  const dwellTimerRef = useRef<number | null>(null);
  const optimisticTimerRef = useRef<number | null>(null);
  const dwellTargetRef = useRef<string | null>(null);
  const swapCooldownRef = useRef<{ key: string; until: number }>({ key: '', until: 0 });

  const flipRectsRef = useRef<Map<string, DOMRect> | null>(null);
  const rectCacheRef = useRef<DropRectCache>(createEmptyDropRectCache());
  const activeAnimsRef = useRef<Map<string, Animation>>(new Map());

  useEffect(() => {
    return () => {
      document.body.classList.remove('portdeck-dragging');
      if (dragFrameRafRef.current !== null) cancelAnimationFrame(dragFrameRafRef.current);
      if (dwellTimerRef.current !== null) clearTimeout(dwellTimerRef.current);
      if (optimisticTimerRef.current !== null) clearTimeout(optimisticTimerRef.current);
    };
  }, []);

  const clearOptimisticSoon = useCallback(() => {
    if (optimisticTimerRef.current !== null) {
      window.clearTimeout(optimisticTimerRef.current);
    }
    optimisticTimerRef.current = window.setTimeout(() => {
      optimisticTimerRef.current = null;
      setOptimisticOrder(null);
      setOptimisticCollections(null);
    }, 450);
  }, []);

  const effectiveEntries = useMemo(() => {
    const activeOrder = dragState?.previewOrder || optimisticOrder;
    const activeCols = dragState?.previewCollections || optimisticCollections;

    let ordered = entries;
    if (activeOrder && activeOrder.length > 0) {
      const rank = new Map<string, number>();
      activeOrder.forEach((k, i) => rank.set(k, i));
      ordered = [...entries].sort((a, b) => {
        const ra = rank.has(a.key) ? rank.get(a.key)! : 999999;
        const rb = rank.has(b.key) ? rank.get(b.key)! : 999999;
        return ra - rb;
      });
    }
    if (!activeCols) return ordered;
    return ordered.map((e) => {
      if (Object.prototype.hasOwnProperty.call(activeCols, e.key)) {
        return { ...e, collection: activeCols[e.key] };
      }
      return e;
    });
  }, [entries, dragState?.previewOrder, dragState?.previewCollections, optimisticOrder, optimisticCollections]);

  const effectiveEntriesRef = useRef<DeckEntry[]>(effectiveEntries);
  effectiveEntriesRef.current = effectiveEntries;

  const refreshAllCachedRects = useCallback(() => {
    rectCacheRef.current = snapshotDropRects(groupRailRef.current, floatingDockRef.current);
  }, [groupRailRef, floatingDockRef]);

  const captureFlipRects = useCallback(() => {
    flipRectsRef.current = captureCardViewportRects();
  }, []);

  // Run WAAPI FLIP transitions when card order or group membership changes.
  useLayoutEffect(() => {
    const prev = flipRectsRef.current;
    if (!prev) {
      if (dragStateRef.current) {
        refreshAllCachedRects();
      }
      return;
    }
    flipRectsRef.current = null;

    const activeDragKey = dragStateRef.current?.activeKey;
    cancelRunningCardAnims(activeAnimsRef.current);
    refreshAllCachedRects();
    playFlipTransitions(prev, rectCacheRef.current.cards, activeAnimsRef.current, activeDragKey);
  }, [effectiveEntries, refreshAllCachedRects]);

  // Refresh drop rects immediately when drag starts or the floating dock mounts.
  useLayoutEffect(() => {
    if (dragState) {
      refreshAllCachedRects();
    } else {
      rectCacheRef.current.fixedPills = [];
      rectCacheRef.current.floatingDockRect = null;
    }
  }, [Boolean(dragState), railOffscreen, refreshAllCachedRects]);

  const clearDwellTimer = useCallback(() => {
    if (dwellTimerRef.current !== null) {
      window.clearTimeout(dwellTimerRef.current);
      dwellTimerRef.current = null;
    }
    dwellTargetRef.current = null;
  }, []);

  const applyLiveReorder = useCallback(
    (targetKey: string, targetCollection: string) => {
      const cur = dragStateRef.current;
      if (!cur || cur.activeKey === targetKey) return;

      const fromIdx = cur.previewOrder.indexOf(cur.activeKey);
      const toIdx = cur.previewOrder.indexOf(targetKey);
      if (fromIdx < 0 || toIdx < 0) return;

      const colChanged = cur.previewCollections[cur.activeKey] !== targetCollection;
      if (fromIdx === toIdx && !colChanged) return;

      captureFlipRects();
      const nextOrder = [...cur.previewOrder];
      const [moved] = nextOrder.splice(fromIdx, 1);
      nextOrder.splice(toIdx, 0, moved);

      const nextCols = colChanged
        ? { ...cur.previewCollections, [cur.activeKey]: targetCollection }
        : cur.previewCollections;

      swapCooldownRef.current = { key: targetKey, until: performance.now() + 140 };
      setDragState((prev) =>
        prev
          ? {
              ...prev,
              previewOrder: nextOrder,
              previewCollections: nextCols,
              dropIntent: { kind: 'reorder' },
              compactGhost: false,
            }
          : null
      );
    },
    [captureFlipRects]
  );

  const applyLiveSectionTransfer = useCallback(
    (targetCollection: string) => {
      const cur = dragStateRef.current;
      if (!cur) return;
      if (cur.previewCollections[cur.activeKey] === targetCollection) return;

      captureFlipRects();
      const nextCols = { ...cur.previewCollections, [cur.activeKey]: targetCollection };
      setDragState((prev) =>
        prev
          ? {
              ...prev,
              previewCollections: nextCols,
              dropIntent: { kind: 'reorder' },
              compactGhost: false,
            }
          : null
      );
    },
    [captureFlipRects]
  );

  // Cached-rect hit-testing executed at most once per animation frame.
  const runCachedHitTest = useCallback(
    (clientX: number, clientY: number) => {
      const cur = dragStateRef.current;
      if (!cur) return;

      const cache = rectCacheRef.current;
      const docX = clientX + window.scrollX;
      const docY = clientY + window.scrollY;

      const nearGroupRail = Boolean(cache.groupRailRect && docY <= cache.groupRailRect.bottom + 46);
      const nearFloatingDock = Boolean(
        railOffscreenRef.current && cache.floatingDockRect && clientY <= cache.floatingDockRect.bottom + 44
      );

      const applyPillTarget = (pillId: string) => {
        clearDwellTimer();
        if (pillId === '__CREATE__') {
          if (cur.dropIntent.kind !== 'create-group' || !cur.compactGhost) {
            setDragState((prev) =>
              prev
                ? { ...prev, compactGhost: true, dropIntent: { kind: 'create-group', label: t('groups.newGroup') } }
                : null
            );
          }
          return;
        }
        const colId = pillId === '__UNGROUPED__' ? '' : pillId;
        const groupName = colId === '' ? t('groups.ungrouped') : groupMap.get(colId)?.name || '';
        const label =
          colId === '' ? t('groups.dropToUngroup') : t('groups.dropToGroup', { name: groupName });
        if (cur.dropIntent.kind !== 'pill' || cur.dropIntent.collectionId !== colId || !cur.compactGhost) {
          setDragState((prev) =>
            prev
              ? {
                  ...prev,
                  compactGhost: true,
                  dropIntent: { kind: 'pill', collectionId: colId, label, groupName },
                }
              : null
          );
        }
      };

      // 0. Floating group drop dock when scrolled past the top rail.
      if (railOffscreenRef.current && cache.fixedPills.length > 0) {
        for (const pill of cache.fixedPills) {
          const r = pill.rect;
          if (clientX >= r.left && clientX <= r.right && clientY >= r.top && clientY <= r.bottom) {
            applyPillTarget(pill.id);
            return;
          }
        }
      }

      // 1. Top group rail pills.
      for (const pill of cache.pills) {
        const r = pill.rect;
        if (docX >= r.left && docX <= r.right && docY >= r.top && docY <= r.bottom) {
          applyPillTarget(pill.id);
          return;
        }
      }

      // 2. Group header bars, collapsed strips, and empty group drop zones.
      for (const box of cache.boxes) {
        const r = box.rect;
        if (docX >= r.left && docX <= r.right && docY >= r.top && docY <= r.bottom) {
          applyPillTarget(box.id);
          return;
        }
      }

      if (nearGroupRail || nearFloatingDock) {
        clearDwellTimer();
        if (!cur.compactGhost || cur.dropIntent.kind !== 'reorder') {
          setDragState((prev) => (prev ? { ...prev, compactGhost: true, dropIntent: { kind: 'reorder' } } : null));
        }
        return;
      }

      // 3. Individual card slots (cached resting rects avoid mid-flight FLIP bounce).
      let hitCardKey: string | null = null;
      let hitRect: DocRect | null = null;
      for (const [k, r] of cache.cards.entries()) {
        if (k === cur.activeKey) continue;
        if (docX >= r.left && docX <= r.right && docY >= r.top && docY <= r.bottom) {
          hitCardKey = k;
          hitRect = r;
          break;
        }
      }

      if (hitCardKey && hitRect) {
        const targetEntry = effectiveEntriesRef.current.find((e) => e.key === hitCardKey);
        if (!targetEntry) return;

        const activeCol = cur.previewCollections[cur.activeKey] || '';
        const targetCol = cur.previewCollections[hitCardKey] || '';
        const { inMergeCore, canMerge, shouldReorderHere } = classifyCardDropZone(
          docX,
          docY,
          hitRect,
          cache.cards.get(cur.activeKey),
          activeCol,
          targetCol
        );

        if (cur.dropIntent.kind === 'merge' && cur.dropIntent.targetKey === hitCardKey) {
          if (!inMergeCore) {
            clearDwellTimer();
            applyLiveReorder(hitCardKey, targetCol);
          }
          return;
        }

        if (canMerge && inMergeCore) {
          if (cur.compactGhost) {
            setDragState((prev) => (prev ? { ...prev, compactGhost: false } : null));
          }
          if (dwellTargetRef.current !== hitCardKey) {
            clearDwellTimer();
            dwellTargetRef.current = hitCardKey;
            const lockedKey = hitCardKey;
            const lockedEntry = targetEntry;
            const lockedCol = targetCol;
            dwellTimerRef.current = window.setTimeout(() => {
              const latest = dragStateRef.current;
              if (!latest || dwellTargetRef.current !== lockedKey) return;
              const groupName = lockedCol ? groupMap.get(lockedCol)?.name || '' : '';
              const label = lockedCol
                ? t('groups.dropToGroup', { name: groupName })
                : t('groups.dropToCreateGroup');
              setDragState((prev) =>
                prev
                  ? {
                      ...prev,
                      compactGhost: false,
                      dropIntent: {
                        kind: 'merge',
                        targetKey: lockedKey,
                        targetEntry: lockedEntry,
                        targetCollection: lockedCol,
                        label,
                        groupName,
                      },
                    }
                  : null
              );
            }, 200);
          }
          return;
        }

        if (!shouldReorderHere) {
          clearDwellTimer();
          if (cur.compactGhost) {
            setDragState((prev) => (prev ? { ...prev, compactGhost: false } : null));
          }
          return;
        }

        clearDwellTimer();
        if (swapCooldownRef.current.key === hitCardKey && performance.now() < swapCooldownRef.current.until) {
          if (cur.dropIntent.kind !== 'reorder' || cur.compactGhost) {
            setDragState((prev) => (prev ? { ...prev, compactGhost: false, dropIntent: { kind: 'reorder' } } : null));
          }
          return;
        }
        applyLiveReorder(hitCardKey, targetCol);
        return;
      }

      // 4. Expanded group section background.
      clearDwellTimer();
      for (const sec of cache.sections) {
        const r = sec.rect;
        if (docX >= r.left && docX <= r.right && docY >= r.top && docY <= r.bottom) {
          applyLiveSectionTransfer(sec.col);
          if (cur.compactGhost) {
            setDragState((prev) => (prev ? { ...prev, compactGhost: false } : null));
          }
          return;
        }
      }

      if (cur.dropIntent.kind !== 'reorder' || cur.compactGhost) {
        setDragState((prev) => (prev ? { ...prev, compactGhost: false, dropIntent: { kind: 'reorder' } } : null));
      }
    },
    [applyLiveReorder, applyLiveSectionTransfer, clearDwellTimer, groupMap, t]
  );

  // Per-frame rAF loop updating ghost transform, edge auto-scroll, and cached hit-testing.
  const startDragLoop = useCallback(() => {
    if (dragFrameRafRef.current !== null) return;
    const step = () => {
      const cur = dragStateRef.current;
      if (!cur) {
        dragFrameRafRef.current = null;
        return;
      }

      const p = pointerPosRef.current;
      const vx = p.x - p.lastX;
      p.lastX = p.x;
      const targetRot = cur.compactGhost ? 0 : Math.max(-4, Math.min(4, vx * 0.2));
      p.rot += (targetRot - p.rot) * 0.25;

      const el = overlayElRef.current;
      if (el) {
        const tx = cur.compactGhost ? p.x + 16 : p.x - 108;
        const ty = cur.compactGhost ? p.y + 14 : p.y - 36;
        el.style.transform = `translate3d(${tx.toFixed(1)}px, ${ty.toFixed(1)}px, 0) rotate(${p.rot.toFixed(2)}deg)`;
      }

      const edgeZone = 76;
      if (p.y < edgeZone) {
        window.scrollBy(0, -10);
        p.dirty = true;
      } else if (p.y > window.innerHeight - edgeZone) {
        window.scrollBy(0, 10);
        p.dirty = true;
      }

      const railDoc = rectCacheRef.current.groupRailRect;
      if (railDoc) {
        const shouldFloat = railDoc.bottom - window.scrollY < 104;
        if (shouldFloat !== railOffscreenRef.current) {
          railOffscreenRef.current = shouldFloat;
          setRailOffscreen(shouldFloat);
        }
      }

      if (p.dirty) {
        p.dirty = false;
        runCachedHitTest(p.x, p.y);
      }

      dragFrameRafRef.current = window.requestAnimationFrame(step);
    };
    dragFrameRafRef.current = window.requestAnimationFrame(step);
  }, [runCachedHitTest]);

  const stopDragLoop = useCallback(() => {
    if (dragFrameRafRef.current !== null) {
      window.cancelAnimationFrame(dragFrameRafRef.current);
      dragFrameRafRef.current = null;
    }
  }, []);

  const commitDrop = useCallback(async () => {
    const cur = dragStateRef.current;
    clearDwellTimer();
    stopDragLoop();
    document.body.classList.remove('portdeck-dragging');

    if (!cur) return;

    suppressClickUntilRef.current = performance.now() + 180;
    const { activeKey, activeEntry, sourceCollection, previewOrder, previewCollections, dropIntent } = cur;

    const finalCols = { ...previewCollections };
    const finalOrder = [...previewOrder];
    if (dropIntent.kind === 'pill') {
      finalCols[activeKey] = dropIntent.collectionId;
    } else if (dropIntent.kind === 'merge' && dropIntent.targetCollection) {
      finalCols[activeKey] = dropIntent.targetCollection;
    }

    setOptimisticOrder(finalOrder);
    setOptimisticCollections(finalCols);
    setDragState(null);
    setRailOffscreen(false);
    onSwitchToCustomSort();

    try {
      if (dropIntent.kind === 'create-group') {
        const suggested = `${t('groups.newGroup')} ${groups.length + 1}`;
        const res = await api.saveDeckLayout({
          card_order: finalOrder,
          create_group_name: suggested,
          assignments: [{ service_ids: activeEntry.members.map((m) => m.id), collection: '__NEW__' }],
        });
        onSnapshotUpdate(res.snapshot);
        if (res.created_group) {
          onCreatedGroup(res.created_group);
          onToast(t('groups.createdToast', { name: res.created_group.name }));
        }
      } else if (dropIntent.kind === 'merge') {
        const { targetEntry, targetCollection } = dropIntent;
        if (targetCollection) {
          const res = await api.saveDeckLayout({
            card_order: finalOrder,
            assignments: [{ service_ids: activeEntry.members.map((m) => m.id), collection: targetCollection }],
          });
          onSnapshotUpdate(res.snapshot);
          onToast(t('groups.groupedToast', { name: groupMap.get(targetCollection)?.name || '' }));
        } else {
          const suggested = `${t('groups.newGroup')} ${groups.length + 1}`;
          const res = await api.saveDeckLayout({
            card_order: finalOrder,
            create_group_name: suggested,
            assignments: [
              { service_ids: targetEntry.members.map((m) => m.id), collection: '__NEW__' },
              { service_ids: activeEntry.members.map((m) => m.id), collection: '__NEW__' },
            ],
          });
          onSnapshotUpdate(res.snapshot);
          if (res.created_group) {
            onCreatedGroup(res.created_group);
            onToast(t('groups.createdToast', { name: res.created_group.name }));
          }
        }
      } else if (dropIntent.kind === 'pill') {
        const targetCol = dropIntent.collectionId;
        const res = await api.saveDeckLayout({
          card_order: finalOrder,
          assignments: [{ service_ids: activeEntry.members.map((m) => m.id), collection: targetCol }],
        });
        onSnapshotUpdate(res.snapshot);
        onToast(
          targetCol === ''
            ? t('groups.ungroupedToast')
            : t('groups.groupedToast', { name: groupMap.get(targetCol)?.name || '' })
        );
      } else {
        const nextCol = previewCollections[activeKey] || '';
        const assignments =
          nextCol !== sourceCollection
            ? [{ service_ids: activeEntry.members.map((m) => m.id), collection: nextCol }]
            : undefined;
        const res = await api.saveDeckLayout({
          card_order: finalOrder,
          assignments,
        });
        onSnapshotUpdate(res.snapshot);
        if (assignments) {
          onToast(
            nextCol === ''
              ? t('groups.ungroupedToast')
              : t('groups.groupedToast', { name: groupMap.get(nextCol)?.name || '' })
          );
        }
      }
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Failed to save layout');
    } finally {
      clearOptimisticSoon();
    }
  }, [
    clearDwellTimer,
    clearOptimisticSoon,
    groupMap,
    groups.length,
    onCreatedGroup,
    onSnapshotUpdate,
    onSwitchToCustomSort,
    onToast,
    stopDragLoop,
    t,
  ]);

  const cancelDrag = useCallback(() => {
    clearDwellTimer();
    stopDragLoop();
    pendingRef.current = null;
    document.body.classList.remove('portdeck-dragging');
    setDragState(null);
    setRailOffscreen(false);
  }, [clearDwellTimer, stopDragLoop]);

  // Global window pointer listeners deferring hit-testing and DOM work to the rAF loop.
  useEffect(() => {
    const onPointerMove = (e: PointerEvent) => {
      const pending = pendingRef.current;
      const cur = dragStateRef.current;

      if (!cur && pending) {
        const dist = Math.hypot(e.clientX - pending.startX, e.clientY - pending.startY);
        if (dist < 7) return;
        if (optimisticTimerRef.current !== null) {
          window.clearTimeout(optimisticTimerRef.current);
          optimisticTimerRef.current = null;
        }

        const allCur = effectiveEntriesRef.current;
        const initialCols: Record<string, string> = {};
        for (const item of allCur) {
          initialCols[item.key] = item.collection;
        }

        pointerPosRef.current = { x: e.clientX, y: e.clientY, lastX: e.clientX, rot: 0, dirty: true };
        document.body.classList.add('portdeck-dragging');
        refreshAllCachedRects();
        const railDoc = rectCacheRef.current.groupRailRect;
        const startFloat = Boolean(railDoc && railDoc.bottom - window.scrollY < 104);
        railOffscreenRef.current = startFloat;
        setRailOffscreen(startFloat);

        const nextState: ActiveDragState = {
          activeKey: pending.entry.key,
          activeEntry: pending.entry,
          sourceCollection: pending.entry.collection,
          previewOrder: allCur.map((x) => x.key),
          previewCollections: initialCols,
          dropIntent: { kind: 'reorder' },
          compactGhost: false,
        };
        dragStateRef.current = nextState;
        setDragState(nextState);
        pendingRef.current = null;
        startDragLoop();
        return;
      }

      if (!cur) return;
      pointerPosRef.current.x = e.clientX;
      pointerPosRef.current.y = e.clientY;
      pointerPosRef.current.dirty = true;
    };

    const onPointerUp = () => {
      pendingRef.current = null;
      if (dragStateRef.current) {
        void commitDrop();
      }
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && dragStateRef.current) {
        e.preventDefault();
        cancelDrag();
      }
    };

    window.addEventListener('pointermove', onPointerMove, { passive: true });
    window.addEventListener('pointerup', onPointerUp);
    window.addEventListener('pointercancel', cancelDrag);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('pointermove', onPointerMove);
      window.removeEventListener('pointerup', onPointerUp);
      window.removeEventListener('pointercancel', cancelDrag);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [cancelDrag, commitDrop, refreshAllCachedRects, startDragLoop]);

  const handleStartDrag = useCallback((cardKey: string, e: React.PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0 || isInteractiveTarget(e.target)) return;
    const entry = effectiveEntriesRef.current.find((item) => item.key === cardKey);
    if (!entry) return;
    pendingRef.current = {
      entry,
      startX: e.clientX,
      startY: e.clientY,
    };
  }, []);

  const safeInspect = useCallback(
    (svc: Service) => {
      if (performance.now() < suppressClickUntilRef.current) return;
      onInspect(svc);
    },
    [onInspect]
  );

  return {
    dragState,
    railOffscreen,
    effectiveEntries,
    overlayElRef,
    pointerPosRef,
    handleStartDrag,
    safeInspect,
  };
}
