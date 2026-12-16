import { computeAttributedRAM } from '../../api';
import type { AutoGroupReason, DeckGroup, GroupColor, Service, Snapshot } from '../../types';

export interface DeckEntry {
  key: string;
  lead: Service;
  members: Service[];
  stackTitle: string;
  mergeReason: AutoGroupReason;
  collection: string;
}

export const GROUP_COLORS: { id: GroupColor; hex: string; ring: string; bg: string }[] = [
  { id: 'orange', hex: '#f97316', ring: 'rgba(249, 115, 22, 0.45)', bg: 'rgba(249, 115, 22, 0.12)' },
  { id: 'emerald', hex: '#10b981', ring: 'rgba(16, 185, 129, 0.45)', bg: 'rgba(16, 185, 129, 0.12)' },
  { id: 'amber', hex: '#f59e0b', ring: 'rgba(245, 158, 11, 0.45)', bg: 'rgba(245, 158, 11, 0.12)' },
  { id: 'cyan', hex: '#06b6d4', ring: 'rgba(6, 182, 212, 0.45)', bg: 'rgba(6, 182, 212, 0.12)' },
  { id: 'rose', hex: '#f43f5e', ring: 'rgba(244, 63, 94, 0.45)', bg: 'rgba(244, 63, 94, 0.12)' },
  { id: 'zinc', hex: '#a1a1aa', ring: 'rgba(161, 161, 170, 0.4)', bg: 'rgba(161, 161, 170, 0.12)' },
];

export function resolveGroupColor(color?: string) {
  return GROUP_COLORS.find((c) => c.id === color) || GROUP_COLORS[0];
}

export function nextGroupColor(color?: string): GroupColor {
  const idx = GROUP_COLORS.findIndex((c) => c.id === color);
  return GROUP_COLORS[(idx + 1) % GROUP_COLORS.length].id;
}

export interface DocRect {
  left: number;
  top: number;
  right: number;
  bottom: number;
  width: number;
  height: number;
}

export type DropIntent =
  | { kind: 'reorder' }
  | { kind: 'pill'; collectionId: string; label: string; groupName?: string }
  | { kind: 'create-group'; label: string }
  | {
      kind: 'merge';
      targetKey: string;
      targetEntry: DeckEntry;
      targetCollection: string;
      label: string;
      groupName?: string;
    };

export interface ActiveDragState {
  activeKey: string;
  activeEntry: DeckEntry;
  sourceCollection: string;
  previewOrder: string[];
  previewCollections: Record<string, string>;
  dropIntent: DropIntent;
  compactGhost: boolean;
}

export interface PendingDrag {
  entry: DeckEntry;
  startX: number;
  startY: number;
}

export interface DeckBoardProps {
  entries: DeckEntry[];
  groups: DeckGroup[];
  selectedGroup: string;
  onSelectGroup: (groupId: string) => void;
  viewMode: 'grid' | 'list';
  showNodeBadge: boolean;
  localNodeId?: string;
  onInspect: (svc: Service) => void;
  onAction: (svc: Service, action: 'stop' | 'kill' | 'focus_app') => void;
  onTogglePin: (svc: Service) => void;
  onSwitchToCustomSort: () => void;
  onSnapshotUpdate: (snap: Snapshot) => void;
  onToast: (msg: string) => void;
}

export function computeEntriesRAM(list: DeckEntry[]): number {
  const members: Service[] = [];
  for (const e of list) {
    for (const m of e.members) members.push(m);
  }
  return computeAttributedRAM(members).mb;
}

export function isInteractiveTarget(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) return false;
  return Boolean(target.closest('a, button, input, textarea, select, [data-no-drag]'));
}

export function toDocRect(r: DOMRect, sx: number, sy: number): DocRect {
  return {
    left: r.left + sx,
    top: r.top + sy,
    right: r.right + sx,
    bottom: r.bottom + sy,
    width: r.width,
    height: r.height,
  };
}
