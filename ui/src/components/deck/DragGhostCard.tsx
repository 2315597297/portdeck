import { ArrowRight, Layers } from 'lucide-react';
import { buildIconHeroBackdrop, resolveCoverPreset } from '../../covers';
import { useI18n } from '../../i18n';
import type { DeckEntry, DropIntent } from './deckTypes';

/**
 * Lightweight floating drag preview that switches between:
 *  - a 216px mini-card while reordering across the grid
 *  - a compact cursor-side chip near the group rail or drop targets so labels stay readable
 */
export function DragGhostCard({
  entry,
  compact,
  dropIntent,
}: {
  entry: DeckEntry;
  compact: boolean;
  dropIntent: DropIntent;
}) {
  const { t } = useI18n();
  const lead = entry.lead;
  const coverUrl = entry.members.find((m) => m.cover_url)?.cover_url || lead.cover_url;
  const iconUrl = entry.members.find((m) => m.icon_url)?.icon_url || lead.icon_url;
  const accent = entry.members.find((m) => m.accent_color)?.accent_color || lead.accent_color;
  const preset = resolveCoverPreset(lead);
  const iconHero = buildIconHeroBackdrop(accent);
  const isStack = entry.members.length > 1;
  const anyLive = entry.members.some((m) => m.status === 'running' || m.status === 'starting');

  if (compact) {
    const targetTag =
      dropIntent.kind === 'pill'
        ? dropIntent.groupName || dropIntent.label
        : dropIntent.kind === 'create-group'
          ? dropIntent.label
          : dropIntent.kind === 'merge'
            ? dropIntent.groupName || dropIntent.label
            : '';

    return (
      <div
        className="flex items-center gap-2 rounded-xl border px-2.5 py-2 shadow-2xl"
        style={{
          background: '#141418',
          borderColor: targetTag ? '#f97316' : 'rgba(255, 255, 255, 0.22)',
          boxShadow: targetTag
            ? '0 0 0 2px rgba(249, 115, 22, 0.35), 0 14px 32px rgba(0, 0, 0, 0.82)'
            : '0 14px 32px rgba(0, 0, 0, 0.78)',
          maxWidth: '280px',
        }}
      >
        <div
          className="flex h-6 w-6 shrink-0 items-center justify-center overflow-hidden rounded-md border"
          style={{
            background: coverUrl ? '#0b0b0e' : iconUrl ? iconHero.bg : preset.bg,
            borderColor: 'rgba(255,255,255,0.12)',
          }}
        >
          {coverUrl ? (
            <img src={coverUrl} alt="" className="h-full w-full object-cover" />
          ) : iconUrl ? (
            <img src={iconUrl} alt="" className="h-4 w-4 object-contain" />
          ) : (
            <span className={`led-dot ${anyLive ? 'led-running' : 'led-stopped'}`} />
          )}
        </div>
        <span className="max-w-[116px] truncate text-xs font-semibold text-zinc-100">{entry.stackTitle}</span>
        {targetTag && (
          <span
            className="inline-flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-[10.5px] font-semibold text-white"
            style={{ background: '#f97316' }}
          >
            <ArrowRight className="h-2.5 w-2.5" />
            <span className="max-w-[96px] truncate">{targetTag}</span>
          </span>
        )}
      </div>
    );
  }

  return (
    <div
      className="w-[216px] overflow-hidden rounded-2xl border"
      style={{
        background: '#141418',
        borderColor: dropIntent.kind === 'merge' ? '#f97316' : 'rgba(249, 115, 22, 0.55)',
        boxShadow: '0 22px 44px -10px rgba(0, 0, 0, 0.85), 0 0 0 1px rgba(255, 255, 255, 0.08)',
      }}
    >
      <div
        className="relative h-24 w-full overflow-hidden border-b"
        style={{
          background: coverUrl ? '#0b0b0e' : iconUrl ? iconHero.bg : preset.bg,
          borderColor: 'rgba(255, 255, 255, 0.08)',
        }}
      >
        {coverUrl ? (
          <img src={coverUrl} alt="" className="h-full w-full object-cover" />
        ) : iconUrl ? (
          <div className="flex h-full w-full items-center justify-center">
            <img src={iconUrl} alt="" className="h-11 w-11 object-contain" />
          </div>
        ) : null}
        <div
          className="absolute inset-0"
          style={{
            background: 'linear-gradient(180deg, rgba(9,9,11,0.12) 0%, rgba(9,9,11,0.68) 100%)',
          }}
        />
        <div className="absolute bottom-2 left-2.5 flex items-center gap-1.5">
          <span className={`led-dot ${anyLive ? 'led-running' : 'led-stopped'}`} />
          {isStack ? (
            <span className="inline-flex items-center gap-1 rounded bg-black/70 px-1.5 py-0.5 font-mono-tech text-[10px] text-zinc-200">
              <Layers className="h-2.5 w-2.5" />
              {entry.members.length}
            </span>
          ) : lead.port > 0 ? (
            <span className="rounded bg-black/70 px-1.5 py-0.5 font-mono-tech text-[10px] text-zinc-200">
              :{lead.port}
            </span>
          ) : null}
        </div>
      </div>

      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <span className="truncate text-xs font-semibold text-zinc-100">{entry.stackTitle}</span>
        {dropIntent.kind === 'merge' && (
          <span className="shrink-0 rounded-full bg-orange-500 px-2 py-0.5 text-[10px] font-semibold text-white">
            + {dropIntent.groupName || t('groups.newGroup')}
          </span>
        )}
      </div>
    </div>
  );
}
