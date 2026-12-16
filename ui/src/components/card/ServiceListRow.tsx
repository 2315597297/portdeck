import type React from 'react';
import { motion } from 'motion/react';
import {
  AppWindow,
  ArrowUpRight,
  Check,
  Copy,
  FolderPlus,
  GitBranch,
  Layers,
  Monitor,
  SlidersHorizontal,
  Sparkles,
} from 'lucide-react';
import { formatRAM } from '../../api';
import { useI18n } from '../../i18n';
import type { Service } from '../../types';
import { MagneticButton, SPRING_SNAPPY } from '../MotionPrimitives';
import { ledClass, type CardDerivedModel } from './cardHelpers';

interface ServiceListRowProps {
  cardKey?: string;
  cardRef: React.RefObject<HTMLDivElement | null>;
  service: Service;
  model: CardDerivedModel;
  showNodeBadge: boolean;
  isDragSource?: boolean;
  isMergeTarget?: boolean;
  mergeTargetLabel?: string;
  copiedAddr: boolean;
  onStartDrag?: (cardKey: string, e: React.PointerEvent<HTMLDivElement>) => void;
  onMouseMove: (e: React.MouseEvent<HTMLDivElement>) => void;
  onMouseLeave: () => void;
  onInspect: (svc: Service) => void;
  onAction: (svc: Service, action: 'stop' | 'kill' | 'focus_app') => void;
  onCopyAddress: () => void;
}

export function ServiceListRow({
  cardKey,
  cardRef,
  service,
  model,
  showNodeBadge,
  isDragSource,
  isMergeTarget,
  mergeTargetLabel,
  copiedAddr,
  onStartDrag,
  onMouseMove,
  onMouseLeave,
  onInspect,
  onAction,
  onCopyAddress,
}: ServiceListRowProps) {
  const { t } = useI18n();
  const {
    isStack,
    stackMembers,
    totalRAM,
    ramTooltip,
    ramPrefix,
    memTone,
    preset,
    watermark,
    desktopMember,
    effectiveKind,
    openUrl,
    isRunning,
    isPureLink,
    displayName,
    effectiveCoverUrl,
    effectiveIconUrl,
    iconHero,
    modeLabel,
  } = model;

  return (
    <div
      data-deck-card-key={cardKey}
      onPointerDown={(e) => cardKey && onStartDrag?.(cardKey, e)}
      className={`relative select-none ${isDragSource ? 'opacity-25' : ''}`}
    >
      <motion.div
        ref={cardRef}
        transition={SPRING_SNAPPY}
        whileHover={isDragSource ? undefined : { x: 2 }}
        onMouseMove={onMouseMove}
        onMouseLeave={onMouseLeave}
        onClick={() => !isDragSource && onInspect(service)}
        style={
          isMergeTarget
            ? {
                borderColor: 'rgba(249, 115, 22, 0.85)',
                boxShadow:
                  '0 0 0 2px rgba(249, 115, 22, 0.28), 0 14px 32px -10px rgba(249, 115, 22, 0.35)',
              }
            : undefined
        }
        className={`surface-card group flex cursor-grab items-center justify-between gap-4 overflow-hidden rounded-xl px-4 py-3 active:cursor-grabbing ${
          isMergeTarget ? 'scale-[1.01]' : ''
        }`}
      >
        <div className="card-spotlight" />
        <div className="card-border-glow" />

        <div className="relative z-10 flex min-w-0 items-center gap-3.5">
          <div
            className="relative flex h-10 w-14 shrink-0 items-center justify-center overflow-hidden rounded-lg border"
            style={{
              background: effectiveCoverUrl ? '#0b0b0e' : effectiveIconUrl ? iconHero.bg : preset.bg,
              borderColor: 'var(--border-hairline)',
            }}
          >
            {effectiveCoverUrl ? (
              <>
                <img
                  src={effectiveCoverUrl}
                  alt={displayName}
                  draggable={false}
                  className="h-full w-full object-cover"
                />
                <div className="cover-micro-grid absolute inset-0" />
              </>
            ) : effectiveIconUrl ? (
              <>
                <div className="cover-micro-grid absolute inset-0" />
                <img
                  src={effectiveIconUrl}
                  alt={displayName}
                  draggable={false}
                  className="relative z-10 h-6 w-6 object-contain drop-shadow"
                />
              </>
            ) : (
              <div
                className="flex h-full w-full items-center justify-center font-mono-tech text-[9px] font-semibold"
                style={{ color: 'rgba(255,255,255,0.48)' }}
              >
                {watermark.slice(0, 5)}
              </div>
            )}
          </div>

          <span className={`led-dot ${ledClass(isRunning ? 'running' : service.status)}`} />

          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <span className="truncate text-sm font-semibold tracking-tight">{displayName}</span>
              {isStack ? (
                <span
                  className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 font-mono-tech text-[10px]"
                  style={{
                    background: 'var(--bg-inset)',
                    color: 'var(--text-primary)',
                    border: '1px solid var(--border-strong)',
                  }}
                >
                  <Layers className="h-2.5 w-2.5 opacity-80" />
                  {t('card.portsCount', { count: stackMembers.length })}
                </span>
              ) : service.port > 0 ? (
                <span className="font-mono-tech text-xs" style={{ color: 'var(--text-muted)' }}>
                  :{service.port}
                </span>
              ) : null}
              <span
                className="font-mono-tech rounded px-1.5 py-0.5 text-[10px]"
                style={{
                  background: 'var(--bg-inset)',
                  color: 'var(--text-muted)',
                  border: '1px solid var(--border-hairline)',
                }}
              >
                {modeLabel}
              </span>
              {showNodeBadge && (
                <span
                  title={`Host: ${service.node_name}`}
                  className="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 font-mono-tech text-[10px]"
                  style={{
                    background: 'var(--bg-inset)',
                    color: 'var(--text-secondary)',
                    border: '1px solid var(--border-hairline)',
                  }}
                >
                  <Monitor className="h-2.5 w-2.5 shrink-0 opacity-75" />
                  {service.node_name}
                </span>
              )}
            </div>
            <div
              className="mt-0.5 flex flex-wrap items-center gap-2 truncate text-xs"
              style={{ color: 'var(--text-muted)' }}
            >
              {isStack ? (
                <span className="font-mono-tech text-[11px]">
                  {stackMembers.map((m) => `:${m.port}`).join('  ')}
                </span>
              ) : (
                <>
                  {service.note && <span className="text-orange-300/90">{service.note}</span>}
                  {service.port_role && <span>{service.port_role}</span>}
                  {service.session && (
                    <span className="inline-flex items-center gap-1" style={{ color: 'var(--accent-signal)' }}>
                      <Sparkles className="h-3 w-3" />
                      {service.session}
                    </span>
                  )}
                  {service.git_branch && (
                    <span className="inline-flex items-center gap-1 font-mono-tech text-[11px]">
                      <GitBranch className="h-3 w-3" />
                      {service.git_branch}
                    </span>
                  )}
                </>
              )}
            </div>
          </div>
        </div>

        <div className="relative z-10 flex shrink-0 items-center gap-2" onClick={(e) => e.stopPropagation()}>
          {!isPureLink && (
            <span
              className="font-mono-tech rounded-md px-2 py-1 text-xs font-medium"
              style={{
                color: memTone.color,
                background: memTone.bg,
                border: `1px solid ${memTone.border}`,
              }}
              title={ramTooltip}
            >
              {ramPrefix}
              {formatRAM(totalRAM)}
            </span>
          )}

          {effectiveKind === 'desktop_app' && desktopMember ? (
            <MagneticButton
              onClick={() => onAction(desktopMember, 'focus_app')}
              className="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium hover:border-[var(--border-strong)]"
              style={{
                background: 'var(--bg-inset)',
                borderColor: 'var(--border-hairline)',
                color: 'var(--text-primary)',
              }}
            >
              <AppWindow className="h-3.5 w-3.5 opacity-80" />
              <span>{t('card.openApp')}</span>
            </MagneticButton>
          ) : effectiveKind === 'copy' ? (
            <MagneticButton
              onClick={onCopyAddress}
              className="ctrl-btn-inset inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium"
            >
              {copiedAddr ? (
                <Check className="h-3.5 w-3.5 text-emerald-400" />
              ) : (
                <Copy className="h-3.5 w-3.5 opacity-75" />
              )}
              <span>{copiedAddr ? t('drawer.copiedUrl') : t('card.copyAddr')}</span>
            </MagneticButton>
          ) : (
            <MagneticButton
              href={openUrl}
              target="_blank"
              rel="noreferrer"
              className="ctrl-btn-inset inline-flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-xs font-medium"
            >
              <span>{t('card.open')}</span>
              <ArrowUpRight className="h-3.5 w-3.5" />
            </MagneticButton>
          )}

          <MagneticButton
            onClick={() => onInspect(service)}
            title={t('card.inspectTooltip')}
            className="ctrl-btn-inset rounded-lg p-1.5"
          >
            <SlidersHorizontal className="h-3.5 w-3.5" />
          </MagneticButton>
        </div>

        {isMergeTarget && (
          <div className="pointer-events-none absolute inset-0 z-30 flex items-center justify-center rounded-xl bg-orange-500/10 backdrop-blur-[1px]">
            <span
              className="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold text-orange-100 shadow-lg"
              style={{
                background: 'rgba(249, 115, 22, 0.92)',
                borderColor: 'rgba(255, 255, 255, 0.25)',
              }}
            >
              <FolderPlus className="h-3.5 w-3.5" />
              {mergeTargetLabel || t('groups.dropToCreateGroup')}
            </span>
          </div>
        )}
      </motion.div>
    </div>
  );
}
