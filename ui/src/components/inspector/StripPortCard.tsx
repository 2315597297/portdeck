import { useRef } from 'react';
import { motion } from 'motion/react';
import {
  AppWindow,
  ArrowUpRight,
  Check,
  ChevronRight,
  Copy,
  Globe,
  Pencil,
  Power,
  Sparkles,
  StickyNote,
  Terminal,
} from 'lucide-react';
import { formatRAM, resolveOpenUrl } from '../../api';
import { buildIconHeroBackdrop, coverWatermark, resolveCoverPreset } from '../../covers';
import type { Service } from '../../types';
import { MagneticButton, SPRING_SNAPPY } from '../MotionPrimitives';
import { parsePortIdentity } from './portIdentity';

export interface StripPortCardProps {
  sib: Service;
  stackTitle?: string;
  localNodeId?: string;
  sharedPID: boolean;
  copied: boolean;
  t: (key: string, vars?: Record<string, string | number>) => string;
  onInspect: () => void;
  onEdit: () => void;
  onCopy: (url: string) => void;
  onAction: (action: 'stop' | 'focus_app') => void;
}

export function StripPortCard({
  sib,
  stackTitle,
  localNodeId,
  sharedPID,
  copied,
  t,
  onInspect,
  onEdit,
  onCopy,
  onAction,
}: StripPortCardProps) {
  const rowRef = useRef<HTMLDivElement>(null);

  const handleMove = (e: React.MouseEvent<HTMLDivElement>) => {
    const el = rowRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    el.style.setProperty('--mx', `${e.clientX - rect.left}px`);
    el.style.setProperty('--my', `${e.clientY - rect.top}px`);
  };

  const sibRunning = sib.status === 'running' || sib.status === 'starting';
  const bindAddr = (sib.bind_addr || '').trim();
  const isLoopback = !bindAddr || bindAddr === '127.0.0.1' || bindAddr === '::1' || bindAddr === 'localhost';
  const isWildcard = bindAddr === '0.0.0.0' || bindAddr === '::' || bindAddr === '*';
  const isLan = !isLoopback;
  const bindLabel = isLoopback ? t('drawer.localOnly') : isWildcard ? t('drawer.lanExposed') : bindAddr;

  const targetUrl = resolveOpenUrl(sib, localNodeId);
  const isLocal = !localNodeId || !sib.node_id || sib.node_id === localNodeId;
  const showWebOpen = Boolean(
    sib.has_web_ui ||
      sib.launch_kind === 'web' ||
      sib.mode === 'bookmark' ||
      sib.mode === 'managed' ||
      sib.mode === 'registered' ||
      Boolean(sib.target_url)
  );
  const showDesktopFocus = Boolean(!showWebOpen && sibRunning && sib.launch_kind === 'desktop_app' && isLocal);

  const { headline, subTagline, description } = parsePortIdentity(sib, stackTitle);
  const preset = resolveCoverPreset(sib);
  const iconHero = buildIconHeroBackdrop(sib.accent_color);
  const watermark = coverWatermark(sib);
  const displayUrl = (sib.direct_url || targetUrl || '').replace(/^https?:\/\//i, '');

  return (
    <motion.div
      ref={rowRef}
      onMouseMove={handleMove}
      whileHover={{ y: -1.5 }}
      transition={SPRING_SNAPPY}
      onClick={onInspect}
      style={{
        background: sib.cover_url ? '#0c0c0f' : sib.icon_url ? iconHero.bg : preset.bg,
        borderColor: 'var(--border-hairline)',
      }}
      className="group relative cursor-pointer overflow-hidden rounded-xl border transition-[border-color,box-shadow] duration-200 hover:border-[var(--border-strong)] hover:shadow-[0_10px_24px_-12px_rgba(0,0,0,0.65)]"
    >
      {sib.cover_url ? (
        <>
          <img
            src={sib.cover_url}
            alt=""
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 h-full w-full scale-[1.02] object-cover opacity-38 transition-all duration-500 ease-out group-hover:scale-[1.06] group-hover:opacity-55"
          />
          <div className="cover-micro-grid pointer-events-none absolute inset-0 opacity-60" />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0"
            style={{
              background:
                'linear-gradient(90deg, rgba(11,11,14,0.94) 0%, rgba(11,11,14,0.82) 56%, rgba(11,11,14,0.42) 100%)',
            }}
          />
        </>
      ) : sib.icon_url ? (
        <>
          <div className="cover-micro-grid pointer-events-none absolute inset-0 opacity-75" />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0"
            style={{ background: iconHero.glow }}
          />
          <img
            src={sib.icon_url}
            alt=""
            aria-hidden="true"
            className="pointer-events-none absolute -right-3 top-1/2 h-28 w-28 -translate-y-1/2 object-contain opacity-22 blur-xl transition-all duration-500 ease-out group-hover:scale-105 group-hover:opacity-35"
          />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0"
            style={{
              background:
                'linear-gradient(90deg, rgba(12,12,15,0.9) 0%, rgba(12,12,15,0.74) 60%, rgba(12,12,15,0.46) 100%)',
            }}
          />
        </>
      ) : (
        <>
          <div
            style={{
              backgroundImage: `linear-gradient(to right, ${preset.gridColor} 1px, transparent 1px), linear-gradient(to bottom, ${preset.gridColor} 1px, transparent 1px)`,
              backgroundSize: '20px 20px',
            }}
            className="pointer-events-none absolute inset-0 opacity-80"
          />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0"
            style={{ background: preset.glow }}
          />
          <span
            aria-hidden="true"
            className="pointer-events-none absolute right-24 bottom-1 select-none font-mono-tech text-2xl font-bold tracking-tighter opacity-60 transition-transform duration-300 ease-out group-hover:translate-x-0.5"
            style={{ color: preset.watermarkColor }}
          >
            {watermark}
          </span>
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0"
            style={{
              background:
                'linear-gradient(90deg, rgba(12,12,15,0.9) 0%, rgba(12,12,15,0.72) 65%, rgba(12,12,15,0.5) 100%)',
            }}
          />
        </>
      )}

      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 opacity-0 transition-opacity duration-200 group-hover:opacity-100"
        style={{
          background:
            'radial-gradient(240px circle at var(--mx, 50%) var(--my, 50%), rgba(255,255,255,0.08), transparent 65%)',
        }}
      />

      <div className="relative z-10 flex items-start gap-3 p-3.5">
        <div
          style={{
            background: 'rgba(18, 18, 22, 0.78)',
            borderColor: sib.icon_url ? iconHero.ring : 'rgba(255,255,255,0.12)',
            boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.14), 0 8px 18px -6px rgba(0,0,0,0.75)',
          }}
          className="mt-0.5 flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border backdrop-blur-md transition-transform duration-200 ease-out group-hover:-translate-y-0.5 group-hover:scale-[1.05]"
        >
          {sib.icon_url ? (
            <img src={sib.icon_url} alt="" className="h-6 w-6 object-contain drop-shadow" />
          ) : sib.has_web_ui || sib.is_http ? (
            <Globe className="h-4.5 w-4.5 text-emerald-400/85" />
          ) : (
            <Terminal className="h-4.5 w-4.5 text-zinc-400" />
          )}
        </div>

        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <span className={`led-dot ${sibRunning ? 'led-running' : 'led-stopped'}`} />
            <span className="truncate text-[13.5px] font-semibold tracking-tight text-white">{headline}</span>
            <span className="font-mono-tech rounded bg-white/10 px-1.5 py-0.5 text-[10.5px] font-semibold text-zinc-100">
              :{sib.port}
            </span>
            <span
              className="font-mono-tech rounded px-1.5 py-0.5 text-[10px] font-medium"
              style={{
                background: sib.is_http ? 'rgba(16, 185, 129, 0.14)' : 'rgba(24,24,27,0.75)',
                color: sib.is_http ? '#34d399' : 'var(--text-muted)',
                border: `1px solid ${sib.is_http ? 'rgba(16, 185, 129, 0.28)' : 'var(--border-hairline)'}`,
              }}
            >
              {sib.is_http ? t('drawer.httpBadge') : t('drawer.tcpBadge')}
            </span>
            <span
              className="font-mono-tech rounded px-1.5 py-0.5 text-[10px]"
              style={{
                background: 'rgba(24,24,27,0.75)',
                color: isLan ? '#fbbf24' : 'var(--text-muted)',
                border: '1px solid var(--border-hairline)',
              }}
            >
              {bindLabel}
            </span>
            {sib.framework && (
              <span
                className="font-mono-tech rounded px-1.5 py-0.5 text-[10px]"
                style={{
                  background: 'rgba(24,24,27,0.75)',
                  color: 'var(--text-secondary)',
                  border: '1px solid var(--border-hairline)',
                }}
              >
                {sib.framework}
              </span>
            )}
          </div>

          {sib.note && (
            <div
              className="mt-1.5 flex items-start gap-1.5 rounded-md border px-2 py-1 text-[11.5px] leading-snug"
              style={{
                background: 'rgba(249, 115, 22, 0.08)',
                borderColor: 'rgba(249, 115, 22, 0.28)',
                color: '#fed7aa',
              }}
            >
              <StickyNote className="mt-0.5 h-3 w-3 shrink-0 text-orange-400" />
              <span className="line-clamp-2">{sib.note}</span>
            </div>
          )}

          {subTagline && (
            <div className="mt-1 truncate text-[11.5px] font-medium text-zinc-200/90">{subTagline}</div>
          )}
          {description && (
            <p
              className="mt-1 line-clamp-2 text-[11.5px] leading-relaxed"
              style={{ color: 'rgba(228, 228, 231, 0.76)' }}
            >
              {description}
            </p>
          )}

          {(sib.session || (sib.tags && sib.tags.length > 0)) && (
            <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
              {sib.session && (
                <span
                  className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px]"
                  style={{
                    background: 'rgba(249, 115, 22, 0.12)',
                    color: '#fb923c',
                    border: '1px solid rgba(249, 115, 22, 0.25)',
                  }}
                >
                  <Sparkles className="h-2.5 w-2.5" />
                  {sib.session}
                </span>
              )}
              {sib.tags?.slice(0, 4).map((tag) => (
                <span
                  key={tag}
                  className="rounded px-1.5 py-0.5 font-mono-tech text-[10px]"
                  style={{
                    background: 'rgba(255,255,255,0.06)',
                    color: 'var(--text-secondary)',
                    border: '1px solid rgba(255,255,255,0.08)',
                  }}
                >
                  #{tag}
                </span>
              ))}
            </div>
          )}

          <div
            className="mt-2 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 font-mono-tech text-[10.5px]"
            style={{ color: 'var(--text-muted)' }}
          >
            {displayUrl && <span className="max-w-[220px] truncate text-zinc-300/80">{displayUrl}</span>}
            {sib.process_name && <span>{sib.process_name}</span>}
            {sib.pid ? <span>PID #{sib.pid}</span> : null}
            <span>{sharedPID ? t('drawer.sharedPidTag') : formatRAM(sib.memory_mb)}</span>
          </div>
        </div>

        <div className="flex shrink-0 flex-col items-end gap-1.5" onClick={(e) => e.stopPropagation()}>
          {showWebOpen ? (
            <MagneticButton
              href={targetUrl}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-[11px] font-semibold shadow-sm"
              style={{
                background: 'var(--btn-primary-bg)',
                color: 'var(--btn-primary-text)',
              }}
            >
              <span>{t('drawer.open')}</span>
              <ArrowUpRight className="h-3 w-3" />
            </MagneticButton>
          ) : showDesktopFocus ? (
            <MagneticButton
              onClick={() => onAction('focus_app')}
              className="inline-flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-[11px] font-semibold shadow-sm"
              style={{
                background: 'var(--btn-primary-bg)',
                color: 'var(--btn-primary-text)',
              }}
            >
              <AppWindow className="h-3 w-3" />
              <span>{t('card.openApp')}</span>
            </MagneticButton>
          ) : (
            <button
              onClick={() => onCopy(targetUrl)}
              className="inline-flex cursor-pointer items-center gap-1 rounded-lg border px-2 py-1 text-[11px] font-medium hover:border-[var(--border-strong)]"
              style={{
                background: 'rgba(18,18,22,0.8)',
                borderColor: 'var(--border-hairline)',
                color: 'var(--text-primary)',
              }}
            >
              {copied ? <Check className="h-3 w-3 text-emerald-400" /> : <Copy className="h-3 w-3" />}
              <span>{copied ? t('drawer.copiedUrl') : t('card.copyAddr')}</span>
            </button>
          )}

          <div className="flex items-center gap-1">
            <button
              onClick={() => onCopy(targetUrl)}
              title={t('drawer.copyUrl')}
              className="cursor-pointer rounded-lg border p-1.5 backdrop-blur-sm hover:border-[var(--border-strong)]"
              style={{
                background: 'rgba(18,18,22,0.78)',
                borderColor: 'var(--border-hairline)',
                color: 'var(--text-secondary)',
              }}
            >
              {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
            </button>

            <button
              onClick={onEdit}
              title={t('drawer.tabCustomize')}
              className="cursor-pointer rounded-lg border p-1.5 backdrop-blur-sm hover:border-[var(--border-strong)] hover:text-white"
              style={{
                background: 'rgba(18,18,22,0.78)',
                borderColor: 'var(--border-hairline)',
                color: 'var(--text-secondary)',
              }}
            >
              <Pencil className="h-3.5 w-3.5" />
            </button>

            {sibRunning && sib.pid ? (
              <button
                onClick={() => onAction('stop')}
                title={t('card.stopTooltip')}
                className="cursor-pointer rounded-lg border p-1.5 backdrop-blur-sm hover:border-red-500/40 hover:text-red-400"
                style={{
                  background: 'rgba(18,18,22,0.78)',
                  borderColor: 'var(--border-hairline)',
                  color: 'var(--text-secondary)',
                }}
              >
                <Power className="h-3.5 w-3.5" />
              </button>
            ) : null}

            <button
              onClick={onInspect}
              title={t('drawer.inspectPort')}
              className="cursor-pointer rounded-lg border p-1.5 backdrop-blur-sm hover:border-[var(--border-strong)] hover:text-white"
              style={{
                background: 'rgba(18,18,22,0.78)',
                borderColor: 'var(--border-hairline)',
                color: 'var(--text-secondary)',
              }}
            >
              <ChevronRight className="h-3.5 w-3.5 transition-transform duration-200 ease-out group-hover:translate-x-0.5" />
            </button>
          </div>
        </div>
      </div>
    </motion.div>
  );
}
