import type React from 'react';
import { createPortal } from 'react-dom';
import { FolderPlus } from 'lucide-react';
import { useI18n } from '../../i18n';
import type { DeckGroup } from '../../types';
import { resolveGroupColor, type DeckEntry } from './deckTypes';

interface FloatingGroupDockProps {
  dockRef: React.RefObject<HTMLDivElement | null>;
  groups: DeckGroup[];
  groupedMap: Map<string, DeckEntry[]>;
  ungroupedCount: number;
  hasDragSourceCollection: boolean;
  activeDropPill: string | null;
  activeCreateDrop: boolean;
}

export function FloatingGroupDock({
  dockRef,
  groups,
  groupedMap,
  ungroupedCount,
  hasDragSourceCollection,
  activeDropPill,
  activeCreateDrop,
}: FloatingGroupDockProps) {
  const { t } = useI18n();

  if (typeof document === 'undefined') return null;

  return createPortal(
    <div
      ref={dockRef}
      data-floating-group-dock="true"
      className="fixed top-[106px] left-1/2 z-[9990] flex max-w-[92vw] -translate-x-1/2 flex-wrap items-center justify-center gap-1.5 rounded-2xl border px-3 py-2 text-xs shadow-2xl"
      style={{
        background: 'rgba(14, 14, 17, 0.96)',
        borderColor: 'rgba(249, 115, 22, 0.48)',
        boxShadow: '0 20px 54px -12px rgba(0, 0, 0, 0.92), 0 0 0 1px rgba(249, 115, 22, 0.16)',
      }}
    >
      <span className="mr-1 hidden items-center gap-1 text-[11px] font-medium text-zinc-400 sm:inline-flex">
        <FolderPlus className="h-3.5 w-3.5 text-orange-400" />
      </span>
      {groups.map((g) => {
        const count = (groupedMap.get(g.id) || []).length;
        const dropHit = activeDropPill === g.id;
        const colorToken = resolveGroupColor(g.color);
        return (
          <div
            key={g.id}
            data-drop-fixed-pill={g.id}
            className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border px-3 py-1.5 font-medium transition-all ${
              dropHit ? 'scale-[1.06]' : ''
            }`}
            style={{
              background: dropHit ? 'rgba(249, 115, 22, 0.3)' : 'rgba(255, 255, 255, 0.05)',
              borderStyle: dropHit ? 'solid' : 'dashed',
              borderColor: dropHit ? '#f97316' : 'rgba(255, 255, 255, 0.24)',
              color: dropHit ? '#ffffff' : '#e4e4e7',
              boxShadow: dropHit ? '0 0 0 2px rgba(249, 115, 22, 0.38)' : undefined,
            }}
          >
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: colorToken.hex, boxShadow: `0 0 6px ${colorToken.ring}` }}
            />
            <span>{g.name}</span>
            <span className="font-mono-tech text-[10px] opacity-70">{count}</span>
          </div>
        );
      })}
      {(groups.length > 0 || hasDragSourceCollection) && (
        <div
          data-drop-fixed-pill="__UNGROUPED__"
          className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border px-3 py-1.5 font-medium transition-all ${
            activeDropPill === '' ? 'scale-[1.06]' : ''
          }`}
          style={{
            background: activeDropPill === '' ? 'rgba(249, 115, 22, 0.24)' : 'rgba(255, 255, 255, 0.04)',
            borderStyle: activeDropPill === '' ? 'solid' : 'dashed',
            borderColor: activeDropPill === '' ? '#f97316' : 'rgba(255, 255, 255, 0.2)',
            color: activeDropPill === '' ? '#ffffff' : '#a1a1aa',
            boxShadow: activeDropPill === '' ? '0 0 0 2px rgba(249, 115, 22, 0.32)' : undefined,
          }}
        >
          <span>{t('groups.ungrouped')}</span>
          <span className="font-mono-tech text-[10px] opacity-65">{ungroupedCount}</span>
        </div>
      )}
      <div
        data-drop-fixed-pill="__CREATE__"
        className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border px-3 py-1.5 font-medium transition-all ${
          activeCreateDrop ? 'scale-[1.06]' : ''
        }`}
        style={{
          background: activeCreateDrop ? 'rgba(249, 115, 22, 0.3)' : 'rgba(249, 115, 22, 0.1)',
          borderStyle: activeCreateDrop ? 'solid' : 'dashed',
          borderColor: activeCreateDrop ? '#f97316' : 'rgba(249, 115, 22, 0.48)',
          color: activeCreateDrop ? '#ffffff' : '#fdba74',
          boxShadow: activeCreateDrop ? '0 0 0 2px rgba(249, 115, 22, 0.38)' : undefined,
        }}
      >
        <FolderPlus className="h-3.5 w-3.5" />
        <span>+ {t('groups.newGroup')}</span>
      </div>
    </div>,
    document.body
  );
}
