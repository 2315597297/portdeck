import { motion } from 'motion/react';
import { AppWindow, Layers } from 'lucide-react';
import { api, formatRAM } from '../../api';
import { useI18n } from '../../i18n';
import type { AutoGroupReason, Service } from '../../types';
import { MagneticButton } from '../MotionPrimitives';
import { StripPortCard } from './StripPortCard';

interface PortsTabProps {
  service: Service;
  siblings: Service[];
  stackTitle?: string;
  mergeReason?: AutoGroupReason;
  mergeRuleText: string;
  stackRAM: number;
  localNodeId?: string;
  copiedKey: string | null;
  onSelectService?: (id: string) => void;
  onSwitchTab: (tab: 'ports' | 'overview' | 'customize') => void;
  onCopy: (key: string, val: string) => void;
  onAction: (target: Service, action: 'stop' | 'focus_app') => void;
  onRefresh: () => void;
  onToast: (msg: string) => void;
}

export function PortsTab({
  service,
  siblings,
  stackTitle,
  mergeReason,
  mergeRuleText,
  stackRAM,
  localNodeId,
  copiedKey,
  onSelectService,
  onSwitchTab,
  onCopy,
  onAction,
  onRefresh,
  onToast,
}: PortsTabProps) {
  const { t } = useI18n();
  const seenPIDs = new Set<number>();

  return (
    <motion.div
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -4 }}
      transition={{ duration: 0.14 }}
      className="space-y-3"
    >
      <div
        className="flex flex-wrap items-center justify-between gap-2 rounded-xl border px-3.5 py-2.5 text-xs"
        style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
      >
        <div className="flex items-center gap-2">
          <Layers className="h-3.5 w-3.5 opacity-70" />
          <span style={{ color: 'var(--text-secondary)' }}>
            {t('drawer.mergeBasis', { rule: mergeRuleText })}
          </span>
        </div>
        <div className="flex items-center gap-2">
          {siblings.some((m) => m.launch_kind === 'desktop_app') &&
            (!localNodeId || service.node_id === localNodeId) && (
              <MagneticButton
                onClick={() =>
                  onAction(siblings.find((m) => m.launch_kind === 'desktop_app') || service, 'focus_app')
                }
                className="inline-flex items-center gap-1 rounded-lg px-2.5 py-1 text-[11px] font-semibold"
                style={{
                  background: 'var(--btn-primary-bg)',
                  color: 'var(--btn-primary-text)',
                }}
              >
                <AppWindow className="h-3 w-3" />
                <span>{t('drawer.focusApp')}</span>
              </MagneticButton>
            )}
          <span className="font-mono-tech text-[11px]" style={{ color: 'var(--text-primary)' }}>
            {formatRAM(stackRAM)}
          </span>
          {mergeReason === 'custom' && (
            <button
              onClick={async () => {
                await api.batchOrganize(siblings.map((m) => ({ target: m.id, clear_group: true })));
                onToast(t('toasts.saved'));
                onRefresh();
              }}
              className="cursor-pointer rounded-md border px-2 py-0.5 text-[11px] hover:border-[var(--border-strong)]"
              style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
            >
              {t('drawer.splitStack')}
            </button>
          )}
        </div>
      </div>

      <div className="space-y-3">
        {siblings.map((sib) => {
          const sharedPID = Boolean(sib.pid && seenPIDs.has(sib.pid));
          if (sib.pid) seenPIDs.add(sib.pid);
          const copyId = `sib-${sib.id}`;

          return (
            <StripPortCard
              key={sib.id}
              sib={sib}
              stackTitle={stackTitle}
              localNodeId={localNodeId}
              sharedPID={sharedPID}
              copied={copiedKey === copyId}
              t={t}
              onInspect={() => {
                onSelectService?.(sib.id);
                onSwitchTab('overview');
              }}
              onEdit={() => {
                onSelectService?.(sib.id);
                onSwitchTab('customize');
              }}
              onCopy={(url) => onCopy(copyId, url)}
              onAction={(act) => onAction(sib, act)}
            />
          );
        })}
      </div>
    </motion.div>
  );
}
