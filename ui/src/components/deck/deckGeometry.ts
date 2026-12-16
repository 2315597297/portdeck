import { toDocRect, type DocRect } from './deckTypes';

export interface DropRectCache {
  cards: Map<string, DocRect>;
  pills: Array<{ id: string; rect: DocRect }>;
  fixedPills: Array<{ id: string; rect: DOMRect }>;
  boxes: Array<{ id: string; rect: DocRect }>;
  sections: Array<{ col: string; rect: DocRect }>;
  groupRailRect: DocRect | null;
  floatingDockRect: DOMRect | null;
}

export function createEmptyDropRectCache(): DropRectCache {
  return {
    cards: new Map(),
    pills: [],
    fixedPills: [],
    boxes: [],
    sections: [],
    groupRailRect: null,
    floatingDockRect: null,
  };
}

/**
 * Measures all drop zones and card resting positions in document coordinates in a single pass
 * so hit-testing during pointer movement reads cached geometry without triggering reflows.
 */
export function snapshotDropRects(
  groupRailEl: HTMLDivElement | null,
  floatingDockEl: HTMLDivElement | null
): DropRectCache {
  const sx = window.scrollX;
  const sy = window.scrollY;

  const cards = new Map<string, DocRect>();
  document.querySelectorAll<HTMLElement>('[data-deck-card-key]').forEach((el) => {
    const k = el.dataset.deckCardKey;
    if (!k) return;
    cards.set(k, toDocRect(el.getBoundingClientRect(), sx, sy));
  });

  const pills: Array<{ id: string; rect: DocRect }> = [];
  document.querySelectorAll<HTMLElement>('[data-drop-group-pill]').forEach((el) => {
    const id = el.dataset.dropGroupPill;
    if (!id) return;
    const r = toDocRect(el.getBoundingClientRect(), sx, sy);
    // Add generous padding around group pills to make drop targeting forgiving.
    pills.push({
      id,
      rect: {
        left: r.left - 6,
        right: r.right + 6,
        top: r.top - 10,
        bottom: r.bottom + 10,
        width: r.width + 12,
        height: r.height + 20,
      },
    });
  });

  const boxes: Array<{ id: string; rect: DocRect }> = [];
  document.querySelectorAll<HTMLElement>('[data-drop-group-box]').forEach((el) => {
    const id = el.dataset.dropGroupBox;
    if (!id) return;
    boxes.push({ id, rect: toDocRect(el.getBoundingClientRect(), sx, sy) });
  });

  const sections: Array<{ col: string; rect: DocRect }> = [];
  document.querySelectorAll<HTMLElement>('[data-drop-group-section]').forEach((el) => {
    const col = el.dataset.dropGroupSection ?? '';
    sections.push({ col, rect: toDocRect(el.getBoundingClientRect(), sx, sy) });
  });

  const groupRailRect = groupRailEl ? toDocRect(groupRailEl.getBoundingClientRect(), sx, sy) : null;

  const fixedPills: Array<{ id: string; rect: DOMRect }> = [];
  document.querySelectorAll<HTMLElement>('[data-drop-fixed-pill]').forEach((el) => {
    const id = el.dataset.dropFixedPill;
    if (!id) return;
    const r = el.getBoundingClientRect();
    fixedPills.push({
      id,
      rect: new DOMRect(r.left - 6, r.top - 10, r.width + 12, r.height + 20),
    });
  });

  const floatingDockRect = floatingDockEl ? floatingDockEl.getBoundingClientRect() : null;

  return {
    cards,
    pills,
    fixedPills,
    boxes,
    sections,
    groupRailRect,
    floatingDockRect,
  };
}

export function captureCardViewportRects(): Map<string, DOMRect> {
  const map = new Map<string, DOMRect>();
  document.querySelectorAll<HTMLElement>('[data-deck-card-key]').forEach((el) => {
    const k = el.dataset.deckCardKey;
    if (k) map.set(k, el.getBoundingClientRect());
  });
  return map;
}

export function cancelRunningCardAnims(activeAnims: Map<string, Animation>) {
  document.querySelectorAll<HTMLElement>('[data-deck-card-key]').forEach((el) => {
    const k = el.dataset.deckCardKey;
    if (!k) return;
    const running = activeAnims.get(k);
    if (running) {
      running.cancel();
      activeAnims.delete(k);
    }
  });
}

export function playFlipTransitions(
  prev: Map<string, DOMRect>,
  restingCards: Map<string, DocRect>,
  activeAnims: Map<string, Animation>,
  activeDragKey?: string
) {
  const sx = window.scrollX;
  const sy = window.scrollY;
  document.querySelectorAll<HTMLElement>('[data-deck-card-key]').forEach((el) => {
    const k = el.dataset.deckCardKey;
    if (!k || k === activeDragKey) return;
    const oldRect = prev.get(k);
    const resting = restingCards.get(k);
    if (!oldRect || !resting) return;

    const dx = oldRect.left - (resting.left - sx);
    const dy = oldRect.top - (resting.top - sy);
    if (Math.abs(dx) < 0.5 && Math.abs(dy) < 0.5) return;

    const anim = el.animate(
      [{ transform: `translate3d(${dx}px, ${dy}px, 0)` }, { transform: 'translate3d(0, 0, 0)' }],
      {
        duration: 280,
        easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
      }
    );
    activeAnims.set(k, anim);
    anim.onfinish = () => {
      if (activeAnims.get(k) === anim) {
        activeAnims.delete(k);
      }
    };
  });
}

export function classifyCardDropZone(
  docX: number,
  docY: number,
  hitRect: DocRect,
  activeRect: DocRect | undefined,
  activeCol: string,
  targetCol: string
): { inMergeCore: boolean; canMerge: boolean; shouldReorderHere: boolean } {
  const rx = (docX - hitRect.left) / Math.max(1, hitRect.width);
  const ry = (docY - hitRect.top) / Math.max(1, hitRect.height);
  const inMergeCore = rx >= 0.22 && rx <= 0.78 && ry >= 0.18 && ry <= 0.82;
  const canMerge = (activeCol === '' && targetCol === '') || (targetCol !== '' && activeCol !== targetCol);

  if (!canMerge) {
    return { inMergeCore, canMerge, shouldReorderHere: true };
  }
  if (activeCol !== targetCol || !activeRect) {
    return { inMergeCore, canMerge, shouldReorderHere: !inMergeCore };
  }

  const dxDir = hitRect.left + hitRect.width * 0.5 - (activeRect.left + activeRect.width * 0.5);
  const dyDir = hitRect.top + hitRect.height * 0.5 - (activeRect.top + activeRect.height * 0.5);
  let shouldReorderHere: boolean;
  if (Math.abs(dxDir) >= Math.abs(dyDir)) {
    shouldReorderHere = dxDir >= 0 ? rx > 0.76 || ry < 0.14 || ry > 0.86 : rx < 0.24 || ry < 0.14 || ry > 0.86;
  } else {
    shouldReorderHere = dyDir >= 0 ? ry > 0.8 || rx < 0.16 || rx > 0.84 : ry < 0.2 || rx < 0.16 || rx > 0.84;
  }
  return { inMergeCore, canMerge, shouldReorderHere };
}
