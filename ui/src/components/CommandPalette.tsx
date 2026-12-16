import { useEffect, useMemo, useRef, useState } from 'react';
import { motion } from 'motion/react';
import { ArrowUpRight, RefreshCw, Search, Server, Sparkles, SunMoon } from 'lucide-react';
import { formatRAM, resolveOpenUrl } from '../api';
import { useI18n } from '../i18n';
import type { Service } from '../types';
import { ModalShell, SPRING_SNAPPY } from './MotionPrimitives';

interface CommandPaletteProps {
  open: boolean;
  services: Service[];
  localNodeId?: string;
  onClose: () => void;
  onInspect: (svc: Service) => void;
  onScan: () => void;
  onToggleTheme: () => void;
  onOpenCluster: () => void;
  onOpenMcp: () => void;
}

export function CommandPalette({
  open,
  services,
  localNodeId,
  onClose,
  onInspect,
  onScan,
  onToggleTheme,
  onOpenCluster,
  onOpenMcp,
}: CommandPaletteProps) {
  const { t } = useI18n();
  const [query, setQuery] = useState('');
  const [idx, setIdx] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (open) {
      setQuery('');
      setIdx(0);
      setTimeout(() => inputRef.current?.focus(), 30);
    }
  }, [open]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    const visible = services.filter((s) => !s.hidden && (!s.is_system || q.length > 0));
    if (!q) return visible.slice(0, 8);
    return visible
      .filter((s) => {
        const blob = `${s.name} ${s.port} ${s.project || ''} ${s.session || ''} ${s.framework || ''} ${s.node_name} ${s.cwd || ''}`.toLowerCase();
        return blob.includes(q);
      })
      .slice(0, 10);
  }, [services, query]);

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setIdx((i) => Math.min(i + 1, Math.max(0, filtered.length - 1)));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setIdx((i) => Math.max(i - 1, 0));
    } else if (e.key === 'Enter' && filtered[idx]) {
      e.preventDefault();
      const target = filtered[idx];
      if (e.metaKey || e.ctrlKey) {
        const dest = resolveOpenUrl(target, localNodeId);
        if (dest !== '#') {
          window.open(dest, '_blank', 'noopener,noreferrer');
        }
      } else {
        onInspect(target);
      }
      onClose();
    }
  };

  return (
    <ModalShell open={open} onClose={onClose} alignTop maxWidth={580} ariaLabel="Command Palette">
      <div
        onKeyDown={handleKeyDown}
        className="w-full overflow-hidden rounded-2xl border backdrop-blur-2xl"
        style={{
          background: 'var(--bg-elevated)',
          borderColor: 'var(--border-strong)',
          boxShadow: 'var(--shadow-elevated)',
        }}
      >
        <div
          className="flex items-center gap-3 border-b px-4 py-3.5"
          style={{ borderColor: 'var(--border-hairline)' }}
        >
          <Search className="h-4 w-4 opacity-60" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setIdx(0);
            }}
            placeholder={t('palette.placeholder')}
            className="w-full bg-transparent text-sm outline-none"
            style={{ color: 'var(--text-primary)' }}
          />
          <kbd
            className="font-mono-tech rounded px-1.5 py-0.5 text-[10px]"
            style={{
              background: 'var(--bg-inset)',
              border: '1px solid var(--border-hairline)',
              color: 'var(--text-muted)',
            }}
          >
            ESC
          </kbd>
        </div>

        <div className="max-h-[340px] overflow-y-auto p-2">
          {filtered.length === 0 ? (
            <div className="py-8 text-center text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('palette.noResults')}
            </div>
          ) : (
            <div className="space-y-0.5">
              {filtered.map((s, i) => (
                <div
                  key={s.id}
                  onMouseEnter={() => setIdx(i)}
                  onClick={() => {
                    onInspect(s);
                    onClose();
                  }}
                  className="relative flex cursor-pointer items-center justify-between gap-3 rounded-xl px-3 py-2.5 text-xs"
                >
                  {i === idx && (
                    <motion.span
                      layoutId="palette-active-row"
                      transition={SPRING_SNAPPY}
                      className="pointer-events-none absolute inset-0 rounded-xl"
                      style={{ background: 'var(--bg-inset)' }}
                    />
                  )}
                  <div className="relative z-10 flex min-w-0 items-center gap-2.5">
                    <span
                      className={`led-dot ${
                        s.status === 'running'
                          ? 'led-running'
                          : s.status === 'sleeping'
                            ? 'led-sleeping'
                            : 'led-stopped'
                      }`}
                    />
                    <span className="truncate font-semibold">{s.name}</span>
                    <span className="font-mono-tech opacity-60">:{s.port}</span>
                    {s.session && (
                      <span className="truncate text-[11px] text-orange-400">· {s.session}</span>
                    )}
                  </div>
                  <div className="relative z-10 flex shrink-0 items-center gap-2.5">
                    <span className="font-mono-tech text-[11px]" style={{ color: 'var(--text-muted)' }}>
                      {formatRAM(s.memory_mb)}
                    </span>
                    <a
                      href={resolveOpenUrl(s, localNodeId)}
                      target="_blank"
                      rel="noreferrer"
                      onClick={(e) => e.stopPropagation()}
                      className="rounded-md border p-1 opacity-70 transition-opacity hover:opacity-100"
                      style={{ borderColor: 'var(--border-hairline)' }}
                      title={t('palette.openTabTooltip')}
                    >
                      <ArrowUpRight className="h-3.5 w-3.5" />
                    </a>
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Quick Actions Footer */}
          <div
            className="mt-2 grid grid-cols-2 gap-1.5 border-t pt-2 sm:grid-cols-4"
            style={{ borderColor: 'var(--border-hairline)' }}
          >
            <button
              onClick={() => {
                onScan();
                onClose();
              }}
              className="tactile-btn flex items-center justify-center gap-1.5 rounded-lg py-2 text-[11px] font-medium hover:bg-white/5"
              style={{ color: 'var(--text-secondary)' }}
            >
              <RefreshCw className="h-3.5 w-3.5" />
              {t('palette.scanPorts')}
            </button>
            <button
              onClick={() => {
                onOpenMcp();
                onClose();
              }}
              className="tactile-btn flex items-center justify-center gap-1.5 rounded-lg py-2 text-[11px] font-medium hover:bg-white/5"
              style={{ color: 'var(--text-secondary)' }}
            >
              <Sparkles className="h-3.5 w-3.5" />
              {t('palette.mcpConfig')}
            </button>
            <button
              onClick={() => {
                onOpenCluster();
                onClose();
              }}
              className="tactile-btn flex items-center justify-center gap-1.5 rounded-lg py-2 text-[11px] font-medium hover:bg-white/5"
              style={{ color: 'var(--text-secondary)' }}
            >
              <Server className="h-3.5 w-3.5" />
              {t('palette.addMachine')}
            </button>
            <button
              onClick={() => {
                onToggleTheme();
                onClose();
              }}
              className="tactile-btn flex items-center justify-center gap-1.5 rounded-lg py-2 text-[11px] font-medium hover:bg-white/5"
              style={{ color: 'var(--text-secondary)' }}
            >
              <SunMoon className="h-3.5 w-3.5" />
              {t('palette.darkLight')}
            </button>
          </div>
        </div>
      </div>
    </ModalShell>
  );
}
