import type React from 'react';
import { motion } from 'motion/react';
import { ArrowDown, ArrowUp, Check, ChevronDown, FolderMinus, FolderPlus, Pencil } from 'lucide-react';
import { formatRAM } from '../../api';
import { useI18n } from '../../i18n';
import type { DeckGroup } from '../../types';
import { SPRING_SNAPPY } from '../MotionPrimitives';
import { computeEntriesRAM, resolveGroupColor, type DeckEntry } from './deckTypes';

interface GroupSectionProps {
  group: DeckGroup;
  idx: number;
  totalGroups: number;
  items: DeckEntry[];
  showReorderControls: boolean;
  isDropHighlighted: boolean;
  isEditing: boolean;
  editingGroupName: string;
  editGroupInputRef: React.RefObject<HTMLInputElement | null>;
  onChangeEditingName: (val: string) => void;
  onStartEdit: (group: DeckGroup) => void;
  onCancelEdit: () => void;
  onCommitRename: (groupId: string) => void;
  onToggleCollapse: (group: DeckGroup) => void;
  onCycleColor: (group: DeckGroup) => void;
  onMoveGroupOrder: (groupId: string, dir: -1 | 1) => void;
  onDissolveGroup: (group: DeckGroup) => void;
  renderCardGrid: (items: DeckEntry[]) => React.ReactNode;
}

export function GroupSection({
  group,
  idx,
  totalGroups,
  items,
  showReorderControls,
  isDropHighlighted,
  isEditing,
  editingGroupName,
  editGroupInputRef,
  onChangeEditingName,
  onStartEdit,
  onCancelEdit,
  onCommitRename,
  onToggleCollapse,
  onCycleColor,
  onMoveGroupOrder,
  onDissolveGroup,
  renderCardGrid,
}: GroupSectionProps) {
  const { t } = useI18n();
  const colorToken = resolveGroupColor(group.color);
  const liveCount = items.filter((e) =>
    e.members.some((m) => m.status === 'running' || m.status === 'starting')
  ).length;
  const totalRam = computeEntriesRAM(items);

  return (
    <section
      data-drop-group-section={group.collapsed ? undefined : group.id}
      className="rounded-2xl border transition-[border-color,background-color,box-shadow] duration-150"
      style={{
        background: isDropHighlighted
          ? 'rgba(249, 115, 22, 0.08)'
          : 'color-mix(in srgb, var(--bg-surface) 64%, transparent)',
        borderColor: isDropHighlighted ? 'rgba(249, 115, 22, 0.78)' : 'var(--border-hairline)',
        boxShadow: isDropHighlighted
          ? '0 0 0 2px rgba(249, 115, 22, 0.22), 0 14px 36px -14px rgba(0,0,0,0.7)'
          : 'inset 0 1px 0 var(--border-inner)',
      }}
    >
      {/* Group header bar */}
      <div data-drop-group-box={group.id} className="flex flex-wrap items-center justify-between gap-2 px-4 py-3">
        <div className="flex min-w-0 items-center gap-2.5">
          <button
            type="button"
            onClick={() => onToggleCollapse(group)}
            title={group.collapsed ? t('groups.expandTooltip') : t('groups.collapseTooltip')}
            className="ctrl-icon-btn rounded-lg p-1"
          >
            <motion.span
              animate={{ rotate: group.collapsed ? -90 : 0 }}
              transition={SPRING_SNAPPY}
              className="inline-flex"
            >
              <ChevronDown className="h-4 w-4" />
            </motion.span>
          </button>

          <button
            type="button"
            onClick={() => onCycleColor(group)}
            title={t('groups.colorTooltip')}
            className="tactile-btn flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded-md border hover:scale-110"
            style={{
              background: colorToken.bg,
              borderColor: colorToken.ring,
            }}
          >
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: colorToken.hex, boxShadow: `0 0 8px ${colorToken.ring}` }}
            />
          </button>

          {isEditing ? (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                onCommitRename(group.id);
              }}
              className="flex items-center gap-1.5"
            >
              <input
                ref={editGroupInputRef}
                value={editingGroupName}
                onChange={(e) => onChangeEditingName(e.target.value)}
                onBlur={() => onCommitRename(group.id)}
                onKeyDown={(e) => {
                  if (e.key === 'Escape') onCancelEdit();
                }}
                placeholder={t('groups.renamePlaceholder')}
                className="w-56 rounded-lg border px-2.5 py-1 text-xs font-semibold outline-none focus:border-orange-500/60 sm:w-64"
                style={{
                  background: 'var(--bg-inset)',
                  borderColor: 'var(--border-strong)',
                  color: 'var(--text-primary)',
                }}
              />
              <button
                type="submit"
                className="tactile-btn cursor-pointer rounded-md bg-orange-500/20 p-1 text-orange-400 hover:bg-orange-500/35"
              >
                <Check className="h-3.5 w-3.5" />
              </button>
            </form>
          ) : (
            <h3
              onDoubleClick={() => onStartEdit(group)}
              title={t('groups.renameTooltip')}
              className="cursor-pointer truncate rounded px-1 py-0.5 text-sm font-semibold tracking-tight transition-colors hover:bg-[var(--hover-pill-bg)]"
            >
              {group.name}
            </h3>
          )}

          <span
            className="font-mono-tech rounded-md px-1.5 py-0.5 text-[10.5px]"
            style={{
              background: 'var(--bg-inset)',
              color: 'var(--text-secondary)',
              border: '1px solid var(--border-hairline)',
            }}
          >
            {t('groups.itemCount', { count: items.length })}
          </span>

          {liveCount > 0 && (
            <span className="inline-flex items-center gap-1 font-mono-tech text-[10.5px] text-emerald-400">
              <span className="led-dot led-running" />
              {t('groups.liveCount', { count: liveCount })}
            </span>
          )}

          {totalRam > 0 && (
            <span className="hidden font-mono-tech text-[10.5px] sm:inline" style={{ color: 'var(--text-muted)' }}>
              {formatRAM(totalRam)}
            </span>
          )}

          {isDropHighlighted && (
            <span
              className="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[10.5px] font-semibold text-white"
              style={{ background: '#f97316' }}
            >
              <FolderPlus className="h-3 w-3" />
              {t('groups.dropToGroup', { name: group.name })}
            </span>
          )}
        </div>

        <div className="flex items-center gap-1">
          {showReorderControls && totalGroups > 1 && (
            <>
              <button
                type="button"
                disabled={idx === 0}
                onClick={() => onMoveGroupOrder(group.id, -1)}
                className="ctrl-icon-btn rounded-lg p-1.5 disabled:pointer-events-none disabled:opacity-20"
              >
                <ArrowUp className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={idx === totalGroups - 1}
                onClick={() => onMoveGroupOrder(group.id, 1)}
                className="ctrl-icon-btn rounded-lg p-1.5 disabled:pointer-events-none disabled:opacity-20"
              >
                <ArrowDown className="h-3.5 w-3.5" />
              </button>
            </>
          )}

          <button
            type="button"
            onClick={() => onStartEdit(group)}
            title={t('groups.renameTooltip')}
            className="ctrl-icon-btn rounded-lg p-1.5"
          >
            <Pencil className="h-3.5 w-3.5" />
          </button>

          <button
            type="button"
            onClick={() => onDissolveGroup(group)}
            title={t('groups.dissolveTooltip')}
            className="ctrl-icon-btn-danger rounded-lg p-1.5"
          >
            <FolderMinus className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      {/* Collapsed preview strip or expanded card grid */}
      {group.collapsed ? (
        <div
          data-drop-group-box={group.id}
          onClick={() => onToggleCollapse(group)}
          className="flex cursor-pointer flex-wrap items-center gap-2 border-t px-4 py-3 transition-colors hover:bg-[var(--hover-pill-bg)]"
          style={{ borderColor: 'var(--border-hairline)' }}
        >
          {items.length === 0 ? (
            <span className="text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('groups.emptyDropHint', { name: group.name })}
            </span>
          ) : (
            <>
              {items.slice(0, 8).map((item) => {
                const thumb =
                  item.members.find((m) => m.icon_url)?.icon_url ||
                  item.members.find((m) => m.cover_url)?.cover_url;
                const live = item.members.some((m) => m.status === 'running' || m.status === 'starting');
                return (
                  <div
                    key={item.key}
                    className="ctrl-btn inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs"
                  >
                    <span className={`led-dot ${live ? 'led-running' : 'led-stopped'}`} />
                    {thumb && (
                      <img
                        src={thumb}
                        alt=""
                        draggable={false}
                        className="h-3.5 w-3.5 rounded-[3px] object-contain"
                      />
                    )}
                    <span className="max-w-[140px] truncate font-medium">{item.stackTitle}</span>
                    {item.lead.port > 0 && (
                      <span className="font-mono-tech text-[10px]" style={{ color: 'var(--text-muted)' }}>
                        :{item.lead.port}
                      </span>
                    )}
                  </div>
                );
              })}
              {items.length > 8 && (
                <span
                  className="rounded-lg border px-2 py-1 font-mono-tech text-[11px]"
                  style={{
                    background: 'var(--bg-inset)',
                    borderColor: 'var(--border-hairline)',
                    color: 'var(--text-secondary)',
                  }}
                >
                  +{items.length - 8}
                </span>
              )}
            </>
          )}
        </div>
      ) : (
        <div className="border-t p-4" style={{ borderColor: 'var(--border-hairline)' }}>
          {items.length === 0 ? (
            <div
              data-drop-group-box={group.id}
              className="flex min-h-[112px] items-center justify-center rounded-xl border border-dashed px-4 text-center text-xs transition-colors"
              style={{
                borderColor: isDropHighlighted ? 'rgba(249, 115, 22, 0.78)' : 'var(--border-strong)',
                background: isDropHighlighted ? 'rgba(249, 115, 22, 0.08)' : 'rgba(9, 9, 11, 0.28)',
                color: isDropHighlighted ? '#fb923c' : 'var(--text-muted)',
              }}
            >
              <div className="flex items-center gap-2">
                <FolderPlus className="h-4 w-4 opacity-75" />
                <span>{t('groups.emptyDropHint', { name: group.name })}</span>
              </div>
            </div>
          ) : (
            renderCardGrid(items)
          )}
        </div>
      )}
    </section>
  );
}
