import { motion } from 'motion/react';
import { Check, Copy, FolderOpen, GitBranch, StickyNote } from 'lucide-react';
import { formatDuration, formatRAM, resolveOpenUrl } from '../../api';
import { useI18n } from '../../i18n';
import type { Service } from '../../types';
import { MagneticButton, SPRING_VISCOUS } from '../MotionPrimitives';
import { MiniSparkline } from './MiniSparkline';
import { decodeHtmlEntities } from './portIdentity';

interface OverviewTabProps {
  service: Service;
  localNodeId?: string;
  copiedKey: string | null;
  onCopy: (key: string, val: string) => void;
  onOpenFolder: () => void;
}

export function OverviewTab({ service, localNodeId, copiedKey, onCopy, onOpenFolder }: OverviewTabProps) {
  const { t } = useI18n();
  const openUrl = resolveOpenUrl(service, localNodeId);

  return (
    <motion.div
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -4 }}
      transition={{ duration: 0.14 }}
      className="space-y-4"
    >
      {(service.note || service.page_title || service.page_description) && (
        <section
          className="rounded-xl border p-3.5"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        >
          {service.page_title && (
            <div className="text-xs font-semibold" style={{ color: 'var(--text-primary)' }}>
              {decodeHtmlEntities(service.page_title)}
            </div>
          )}
          {service.page_description && (
            <p className="mt-1 text-xs leading-relaxed" style={{ color: 'var(--text-secondary)' }}>
              {decodeHtmlEntities(service.page_description)}
            </p>
          )}
          {service.note && (
            <div
              className="mt-2 flex items-start gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs"
              style={{
                background: 'rgba(249, 115, 22, 0.08)',
                borderColor: 'rgba(249, 115, 22, 0.25)',
                color: '#fed7aa',
              }}
            >
              <StickyNote className="mt-0.5 h-3.5 w-3.5 shrink-0 text-orange-400" />
              <span>{service.note}</span>
            </div>
          )}
        </section>
      )}

      <section
        className="rounded-xl border p-3.5"
        style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
      >
        <div
          className="mb-2 text-[11px] font-medium uppercase tracking-wider"
          style={{ color: 'var(--text-muted)' }}
        >
          {t('drawer.routes')}
        </div>
        <div className="space-y-2 text-xs">
          {openUrl !== '#' && (
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <div className="text-[10px]" style={{ color: 'var(--text-muted)' }}>
                  {t('drawer.directUrlLabel')}
                </div>
                <a
                  href={openUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="block truncate font-mono-tech hover:underline"
                  style={{ color: 'var(--text-primary)' }}
                >
                  {openUrl}
                </a>
              </div>
              <button
                onClick={() => onCopy('direct', openUrl)}
                aria-label={t('drawer.copyUrl')}
                className="shrink-0 cursor-pointer p-1 opacity-70 hover:opacity-100"
              >
                {copiedKey === 'direct' ? (
                  <Check className="h-3.5 w-3.5 text-emerald-400" />
                ) : (
                  <Copy className="h-3.5 w-3.5" />
                )}
              </button>
            </div>
          )}
        </div>
      </section>

      <section
        className="rounded-xl border p-3.5"
        style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
      >
        <div className="mb-2 flex items-center justify-between">
          <span
            className="text-[11px] font-medium uppercase tracking-wider"
            style={{ color: 'var(--text-muted)' }}
          >
            {t('drawer.processTreeRam', { count: service.process_count || 0 })}
          </span>
          <span className="font-mono-tech text-sm font-semibold">{formatRAM(service.memory_mb)}</span>
        </div>

        <div className="my-2">
          <MiniSparkline samples={service.memory_history} emptyLabel={t('drawer.collectingSamples')} />
        </div>

        {service.process_tree && service.process_tree.length > 0 && (
          <div className="mt-3 space-y-1.5 border-t pt-2.5" style={{ borderColor: 'var(--border-hairline)' }}>
            {service.process_tree.map((p) => {
              const pct = service.memory_mb > 0 ? Math.min(100, (p.memory_mb / service.memory_mb) * 100) : 0;
              return (
                <div key={p.pid} className="flex items-center justify-between gap-2 font-mono-tech text-[11px]">
                  <div className="flex min-w-0 items-center gap-2">
                    <span style={{ color: 'var(--text-muted)' }}>#{p.pid}</span>
                    <span className="truncate">{p.name}</span>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    <div className="h-1.5 w-14 overflow-hidden rounded-full bg-zinc-800/60">
                      <motion.div
                        initial={{ width: 0 }}
                        animate={{ width: `${pct}%` }}
                        transition={SPRING_VISCOUS}
                        className="h-full rounded-full bg-orange-500/75"
                      />
                    </div>
                    <span className="w-14 text-right">{formatRAM(p.memory_mb)}</span>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </section>

      <section
        className="rounded-xl border p-3.5"
        style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
      >
        <div
          className="mb-2.5 text-[11px] font-medium uppercase tracking-wider"
          style={{ color: 'var(--text-muted)' }}
        >
          {t('drawer.projectContext')}
        </div>
        <dl className="space-y-2 text-xs">
          {service.project && (
            <div className="flex justify-between gap-3">
              <dt style={{ color: 'var(--text-muted)' }}>{t('drawer.project')}</dt>
              <dd className="font-medium">{service.project}</dd>
            </div>
          )}
          {service.session && (
            <div className="flex justify-between gap-3">
              <dt style={{ color: 'var(--text-muted)' }}>{t('drawer.taskSession')}</dt>
              <dd className="text-right font-medium text-orange-400">{service.session}</dd>
            </div>
          )}
          {service.git_branch && (
            <div className="flex justify-between gap-3">
              <dt style={{ color: 'var(--text-muted)' }}>{t('drawer.gitBranch')}</dt>
              <dd className="inline-flex items-center gap-1 font-mono-tech">
                <GitBranch className="h-3 w-3" />
                {service.git_branch}
                {service.is_worktree ? ' (worktree)' : ''}
              </dd>
            </div>
          )}
          <div className="flex justify-between gap-3">
            <dt style={{ color: 'var(--text-muted)' }}>{t('drawer.uptimeIdle')}</dt>
            <dd className="font-mono-tech">
              {formatDuration(service.total_uptime_s)} ·{' '}
              {t('drawer.idlePrefix', { duration: formatDuration(service.idle_seconds) })}
            </dd>
          </div>
        </dl>

        {service.cwd && (
          <div className="mt-3 border-t pt-3" style={{ borderColor: 'var(--border-hairline)' }}>
            <div className="mb-1.5 text-[11px]" style={{ color: 'var(--text-muted)' }}>
              {t('drawer.workingFolder')}
            </div>
            <div className="flex items-center justify-between gap-2">
              <span className="truncate font-mono-tech text-[11px]" title={service.cwd}>
                {service.cwd}
              </span>
              <MagneticButton
                onClick={onOpenFolder}
                className="inline-flex shrink-0 items-center gap-1 rounded-md border px-2 py-1 text-[11px] font-medium"
                style={{
                  background: 'var(--bg-surface)',
                  borderColor: 'var(--border-hairline)',
                }}
              >
                <FolderOpen className="h-3 w-3" />
                {t('drawer.openFolder')}
              </MagneticButton>
            </div>
          </div>
        )}

        {service.command_line && (
          <div className="mt-3 border-t pt-3" style={{ borderColor: 'var(--border-hairline)' }}>
            <div className="mb-1 text-[11px]" style={{ color: 'var(--text-muted)' }}>
              {t('drawer.commandLine')}
            </div>
            <pre
              className="max-h-24 overflow-auto rounded-lg p-2 font-mono-tech text-[11px] whitespace-pre-wrap break-all"
              style={{ background: 'var(--bg-surface)', color: 'var(--text-secondary)' }}
            >
              {service.command_line}
            </pre>
          </div>
        )}
      </section>
    </motion.div>
  );
}
