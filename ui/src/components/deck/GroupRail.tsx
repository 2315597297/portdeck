import type React from 'react';
import { motion } from 'motion/react';
import { Check, Folder, FolderPlus, GripVertical, Plus, X } from 'lucide-react';
import { useI18n } from '../../i18n';
import type { DeckGroup, GroupColor } from '../../types';
import { MagneticButton, SPRING_SNAPPY } from '../MotionPrimitives';
import { GROUP_COLORS, resolveGroupColor, type DeckEntry } from './deckTypes';

interface GroupRailProps {
  railRef: React.RefObject<HTMLDivElement | null>;
  groups: DeckGroup[];
  groupedMap: Map<string, DeckEntry[]>;
  totalCount: number;
  ungroupedCount: number;
  selectedGroup: string;
  hoveredGroupPill: string | null;
  isDragging: boolean;
  hasDragSourceCollection: boolean;
  activeDropPill: string | null;
  activeCreateDrop: boolean;
  creatingGroup: boolean;
  newGroupName: string;
  newGroupColor: GroupColor;
  newGroupInputRef: React.RefObject<HTMLInputElement | null>;
  onHoverPill: (id: string | null) => void;
  onSelectGroup: (id: string) => void;
  onStartCreateGroup: () => void;
  onCancelCreateGroup: () => void;
  onChangeNewGroupName: (val: string) => void;
  onChangeNewGroupColor: (color: GroupColor) => void;
  onSubmitCreateGroup: (e: React.FormEvent) => void;
}

export function GroupRail({
  railRef,
  groups,
  groupedMap,
  totalCount,
  ungroupedCount,
  selectedGroup,
  hoveredGroupPill,
  isDragging,
  hasDragSourceCollection,
  activeDropPill,
  activeCreateDrop,
  creatingGroup,
  newGroupName,
  newGroupColor,
  newGroupInputRef,
  onHoverPill,
  onSelectGroup,
  onStartCreateGroup,
  onCancelCreateGroup,
  onChangeNewGroupName,
  onChangeNewGroupColor,
  onSubmitCreateGroup,
}: GroupRailProps) {
  const { t } = useI18n();

  return (
    <div
      ref={railRef}
      className="flex flex-wrap items-center justify-between gap-2.5 rounded-xl border p-1.5 text-xs transition-[border-color,background-color] duration-150"
      style={{
        background: isDragging ? 'rgba(20, 20, 24, 0.96)' : 'var(--bg-inset)',
        borderColor: isDragging ? 'rgba(249, 115, 22, 0.45)' : 'var(--border-hairline)',
        boxShadow: isDragging ? '0 8px 28px -8px rgba(0, 0, 0, 0.7)' : undefined,
      }}
    >
      <div onMouseLeave={() => onHoverPill(null)} className="flex flex-wrap items-center gap-1">
        {/* All Groups tab */}
        <motion.button
          type="button"
          data-active={selectedGroup === 'all'}
          whileTap={{ scale: 0.96 }}
          onMouseEnter={() => onHoverPill('all')}
          onClick={() => onSelectGroup('all')}
          className={`rail-tab relative inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium ${
            isDragging ? 'opacity-45' : ''
          }`}
        >
          {!isDragging && hoveredGroupPill === 'all' && selectedGroup !== 'all' && (
            <motion.span
              layoutId="group-hover-pill"
              transition={SPRING_SNAPPY}
              className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-lg"
            />
          )}
          {selectedGroup === 'all' && (
            <motion.span
              layoutId="group-active-pill"
              transition={SPRING_SNAPPY}
              className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-lg"
            />
          )}
          <Folder className="relative z-10 h-3.5 w-3.5 opacity-80" />
          <span className="relative z-10">{t('groups.all')}</span>
          <span className="relative z-10 font-mono-tech text-[10px] opacity-65">{totalCount}</span>
        </motion.button>

        {/* User group pills */}
        {groups.map((g) => {
          const count = (groupedMap.get(g.id) || []).length;
          const active = selectedGroup === g.id;
          const isHover = hoveredGroupPill === g.id;
          const dropHit = isDragging && activeDropPill === g.id;
          const colorToken = resolveGroupColor(g.color);
          return (
            <motion.button
              key={g.id}
              type="button"
              data-active={active || dropHit}
              data-drop-group-pill={g.id}
              whileTap={{ scale: 0.96 }}
              onMouseEnter={() => onHoverPill(g.id)}
              onClick={() => onSelectGroup(g.id)}
              className={`rail-tab relative inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium transition-transform ${
                dropHit ? 'scale-[1.06]' : ''
              }`}
            >
              {!isDragging && isHover && !active && (
                <motion.span
                  layoutId="group-hover-pill"
                  transition={SPRING_SNAPPY}
                  className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-lg"
                />
              )}
              {!isDragging && active && (
                <motion.span
                  layoutId="group-active-pill"
                  transition={SPRING_SNAPPY}
                  className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-lg"
                />
              )}
              {isDragging && (
                <span
                  className="pointer-events-none absolute inset-0 rounded-lg border transition-all duration-120"
                  style={{
                    background: dropHit ? 'rgba(249, 115, 22, 0.28)' : 'rgba(255, 255, 255, 0.04)',
                    borderStyle: dropHit ? 'solid' : 'dashed',
                    borderColor: dropHit ? '#f97316' : 'rgba(255, 255, 255, 0.22)',
                    boxShadow: dropHit ? '0 0 0 2px rgba(249, 115, 22, 0.35)' : undefined,
                  }}
                />
              )}
              <span
                className="relative z-10 h-2 w-2 rounded-full"
                style={{ background: colorToken.hex, boxShadow: `0 0 6px ${colorToken.ring}` }}
              />
              <span className="relative z-10">{g.name}</span>
              <span className="relative z-10 font-mono-tech text-[10px] opacity-70">{count}</span>
            </motion.button>
          );
        })}

        {/* Ungrouped tab / drop target */}
        {(groups.length > 0 || (isDragging && hasDragSourceCollection)) && (
          <motion.button
            type="button"
            data-active={selectedGroup === 'ungrouped' || (isDragging && activeDropPill === '')}
            data-drop-group-pill="__UNGROUPED__"
            whileTap={{ scale: 0.96 }}
            onMouseEnter={() => onHoverPill('ungrouped')}
            onClick={() => onSelectGroup('ungrouped')}
            className={`rail-tab relative inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium transition-transform ${
              isDragging && activeDropPill === '' ? 'scale-[1.06]' : ''
            }`}
          >
            {!isDragging && hoveredGroupPill === 'ungrouped' && selectedGroup !== 'ungrouped' && (
              <motion.span
                layoutId="group-hover-pill"
                transition={SPRING_SNAPPY}
                className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-lg"
              />
            )}
            {!isDragging && selectedGroup === 'ungrouped' && (
              <motion.span
                layoutId="group-active-pill"
                transition={SPRING_SNAPPY}
                className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-lg"
              />
            )}
            {isDragging && (
              <span
                className="pointer-events-none absolute inset-0 rounded-lg border transition-all duration-120"
                style={{
                  background: activeDropPill === '' ? 'rgba(249, 115, 22, 0.22)' : 'rgba(255, 255, 255, 0.03)',
                  borderStyle: activeDropPill === '' ? 'solid' : 'dashed',
                  borderColor: activeDropPill === '' ? '#f97316' : 'rgba(255, 255, 255, 0.18)',
                  boxShadow: activeDropPill === '' ? '0 0 0 2px rgba(249, 115, 22, 0.3)' : undefined,
                }}
              />
            )}
            <span className="relative z-10">{t('groups.ungrouped')}</span>
            <span className="relative z-10 font-mono-tech text-[10px] opacity-65">{ungroupedCount}</span>
          </motion.button>
        )}
      </div>

      {/* Inline new group form or drop-to-create-group target while dragging */}
      <div className="flex items-center gap-2 pr-1">
        {isDragging ? (
          <>
            <span className="hidden items-center gap-1.5 text-[11px] text-zinc-400 md:inline-flex">
              <GripVertical className="h-3.5 w-3.5 text-orange-400/80" />
              <span>{t('groups.draggingReorder')}</span>
            </span>
            <div
              data-drop-group-pill="__CREATE__"
              className={`inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 font-medium transition-all ${
                activeCreateDrop ? 'scale-[1.06]' : ''
              }`}
              style={{
                background: activeCreateDrop ? 'rgba(249, 115, 22, 0.28)' : 'rgba(249, 115, 22, 0.08)',
                borderStyle: activeCreateDrop ? 'solid' : 'dashed',
                borderColor: activeCreateDrop ? '#f97316' : 'rgba(249, 115, 22, 0.45)',
                color: activeCreateDrop ? '#ffffff' : '#fdba74',
                boxShadow: activeCreateDrop ? '0 0 0 2px rgba(249, 115, 22, 0.35)' : undefined,
              }}
            >
              <FolderPlus className="h-3.5 w-3.5" />
              <span>+ {t('groups.newGroup')}</span>
            </div>
          </>
        ) : creatingGroup ? (
          <form onSubmit={onSubmitCreateGroup} className="flex items-center gap-1.5">
            <div
              className="flex items-center gap-1 rounded-lg border px-1.5 py-1"
              style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
            >
              {GROUP_COLORS.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  onClick={() => onChangeNewGroupColor(c.id)}
                  className={`h-3.5 w-3.5 cursor-pointer rounded-full transition-transform ${
                    newGroupColor === c.id ? 'scale-125 ring-2 ring-white/50' : 'opacity-55 hover:opacity-100'
                  }`}
                  style={{ background: c.hex }}
                />
              ))}
            </div>
            <input
              ref={newGroupInputRef}
              value={newGroupName}
              onChange={(e) => onChangeNewGroupName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Escape') onCancelCreateGroup();
              }}
              placeholder={t('groups.namePlaceholder')}
              className="w-44 rounded-lg border px-2.5 py-1 text-xs outline-none focus:border-orange-500/60"
              style={{
                background: 'var(--bg-surface)',
                borderColor: 'var(--border-strong)',
                color: 'var(--text-primary)',
              }}
            />
            <button
              type="submit"
              className="tactile-btn cursor-pointer rounded-lg px-2.5 py-1 text-xs font-semibold"
              style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
            >
              <Check className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={onCancelCreateGroup}
              className="tactile-btn cursor-pointer rounded-lg p-1 opacity-65 hover:bg-[var(--hover-pill-bg)] hover:opacity-100"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </form>
        ) : (
          <MagneticButton
            onClick={onStartCreateGroup}
            className="ctrl-btn inline-flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-xs font-medium"
          >
            <Plus className="h-3.5 w-3.5" />
            <span>{t('groups.newGroup')}</span>
          </MagneticButton>
        )}
      </div>
    </div>
  );
}
