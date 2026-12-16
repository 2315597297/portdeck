import { memo, useRef, useState } from 'react';
import { motion, useMotionValue, useSpring } from 'motion/react';
import {
  AppWindow,
  ArrowUpRight,
  Check,
  Copy,
  FolderPlus,
  GitBranch,
  SlidersHorizontal,
  Sparkles,
} from 'lucide-react';
import { formatRAM } from '../api';
import { useI18n } from '../i18n';
import { MagneticButton, SPRING_SNAPPY } from './MotionPrimitives';
import { CardCoverHero } from './card/CardCoverHero';
import { ServiceListRow } from './card/ServiceListRow';
import { deriveCardModel, type ServiceCardProps } from './card/cardHelpers';

export const ServiceCard = memo(function ServiceCard({
  cardKey,
  service,
  members,
  stackTitle,
  localNodeId,
  viewMode,
  showNodeBadge,
  isDragSource,
  isMergeTarget,
  mergeTargetLabel,
  onStartDrag,
  onInspect,
  onAction,
  onTogglePin,
  onToast,
}: ServiceCardProps) {
  const { t } = useI18n();
  const cardRef = useRef<HTMLDivElement>(null);
  const coverRef = useRef<HTMLDivElement>(null);
  const [copiedAddr, setCopiedAddr] = useState(false);

  const model = deriveCardModel(service, members, stackTitle, localNodeId, t);

  const coverRotX = useMotionValue(0);
  const coverRotY = useMotionValue(0);
  const iconRotX = useMotionValue(0);
  const iconRotY = useMotionValue(0);
  const artShiftX = useMotionValue(0);
  const artShiftY = useMotionValue(0);
  const depthShiftX = useMotionValue(0);
  const depthShiftY = useMotionValue(0);
  const glowShiftX = useMotionValue(0);
  const glowShiftY = useMotionValue(0);
  const coverScale = useMotionValue(1.12);
  const iconScale = useMotionValue(1);

  const artTiltSpring = { stiffness: 240, damping: 24, mass: 0.52 };
  const depthSpring = { stiffness: 210, damping: 24, mass: 0.58 };
  const scaleSpring = { stiffness: 260, damping: 26, mass: 0.5 };

  const springs = {
    coverRotX: useSpring(coverRotX, artTiltSpring),
    coverRotY: useSpring(coverRotY, artTiltSpring),
    iconRotX: useSpring(iconRotX, artTiltSpring),
    iconRotY: useSpring(iconRotY, artTiltSpring),
    artX: useSpring(artShiftX, depthSpring),
    artY: useSpring(artShiftY, depthSpring),
    depthX: useSpring(depthShiftX, depthSpring),
    depthY: useSpring(depthShiftY, depthSpring),
    glowX: useSpring(glowShiftX, { stiffness: 170, damping: 24, mass: 0.65 }),
    glowY: useSpring(glowShiftY, { stiffness: 170, damping: 24, mass: 0.65 }),
    coverScale: useSpring(coverScale, scaleSpring),
    iconScale: useSpring(iconScale, scaleSpring),
  };

  const handleMouseMove = (e: React.MouseEvent<HTMLDivElement>) => {
    if (isDragSource || document.body.classList.contains('portdeck-dragging')) return;
    const el = cardRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    el.style.setProperty('--mx', `${x}px`);
    el.style.setProperty('--my', `${y}px`);

    if (viewMode === 'grid') {
      const stageRect = coverRef.current?.getBoundingClientRect() ?? rect;
      const nx = Math.max(-1, Math.min(1, ((e.clientX - stageRect.left) / stageRect.width - 0.5) * 2));
      const ny = Math.max(-1, Math.min(1, ((e.clientY - stageRect.top) / stageRect.height - 0.5) * 2));

      // Keep the outer card stationary and drive perspective tilt inside the cover artwork stage.
      coverRotX.set(-ny * 9);
      coverRotY.set(nx * 11);
      iconRotX.set(-ny * 16);
      iconRotY.set(nx * 18);

      artShiftX.set(nx * 7);
      artShiftY.set(ny * 5);
      depthShiftX.set(-nx * 6);
      depthShiftY.set(-ny * 5);
      glowShiftX.set(nx * 14);
      glowShiftY.set(ny * 10);
      coverScale.set(1.18);
      iconScale.set(1.07);
    }
  };

  const handleMouseLeave = () => {
    coverRotX.set(0);
    coverRotY.set(0);
    iconRotX.set(0);
    iconRotY.set(0);
    artShiftX.set(0);
    artShiftY.set(0);
    depthShiftX.set(0);
    depthShiftY.set(0);
    glowShiftX.set(0);
    glowShiftY.set(0);
    coverScale.set(1.12);
    iconScale.set(1);
  };

  const handleCopyAddress = () => {
    navigator.clipboard.writeText(model.copyTargetAddr);
    setCopiedAddr(true);
    onToast?.(t('toasts.addrCopied', { addr: model.copyTargetAddr }));
    setTimeout(() => setCopiedAddr(false), 1500);
  };

  if (viewMode === 'list') {
    return (
      <ServiceListRow
        cardKey={cardKey}
        cardRef={cardRef}
        service={service}
        model={model}
        showNodeBadge={showNodeBadge}
        isDragSource={isDragSource}
        isMergeTarget={isMergeTarget}
        mergeTargetLabel={mergeTargetLabel}
        copiedAddr={copiedAddr}
        onStartDrag={onStartDrag}
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
        onInspect={onInspect}
        onAction={onAction}
        onCopyAddress={handleCopyAddress}
      />
    );
  }

  const {
    isStack,
    stackMembers,
    ramInfo,
    totalRAM,
    ramTooltip,
    ramPrefix,
    memTone,
    desktopMember,
    effectiveKind,
    openUrl,
    isPureLink,
    displayName,
    effectiveCoverUrl,
    effectiveIconUrl,
  } = model;

  return (
    <div
      data-deck-card-key={cardKey}
      onPointerDown={(e) => cardKey && onStartDrag?.(cardKey, e)}
      className="relative select-none"
    >
      {/* Stacked bottom plate when multiple ports are grouped on one card */}
      {isStack && !isDragSource && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-3 -bottom-1.5 h-4 rounded-b-2xl border border-t-0"
          style={{
            background: 'var(--bg-surface)',
            borderColor: 'var(--border-strong)',
            opacity: 0.72,
          }}
        />
      )}

      {/* Recessed placeholder slot while this card is being dragged */}
      {isDragSource && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 z-20 rounded-2xl border-2 border-dashed"
          style={{
            background: 'rgba(249, 115, 22, 0.04)',
            borderColor: 'rgba(249, 115, 22, 0.42)',
            boxShadow: 'inset 0 0 24px rgba(249, 115, 22, 0.06)',
          }}
        />
      )}

      <motion.div
        ref={cardRef}
        whileHover={isDragSource ? undefined : { y: -2 }}
        transition={SPRING_SNAPPY}
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
        onClick={() => !isDragSource && onInspect(service)}
        style={
          isMergeTarget
            ? {
                borderColor: 'rgba(249, 115, 22, 0.9)',
                boxShadow:
                  '0 0 0 2px rgba(249, 115, 22, 0.34), 0 18px 40px -12px rgba(249, 115, 22, 0.45)',
              }
            : undefined
        }
        className={`surface-card group relative flex flex-col overflow-hidden rounded-2xl transition-transform duration-150 ${
          isDragSource ? 'pointer-events-none opacity-20' : 'cursor-grab active:cursor-grabbing'
        } ${isMergeTarget ? 'scale-[1.025]' : ''}`}
      >
        <div className="card-spotlight" />
        <div className="card-border-glow" />

        <CardCoverHero
          coverRef={coverRef}
          service={service}
          model={model}
          springs={springs}
          showNodeBadge={showNodeBadge}
          onInspect={onInspect}
          onTogglePin={onTogglePin}
        />

        {/* Card title, context line, and footer controls */}
        <div className="relative z-10 flex flex-1 flex-col justify-between p-3.5">
          <div>
            <div className="flex items-center justify-between gap-2">
              <div className="flex min-w-0 items-center gap-2">
                {effectiveIconUrl && effectiveCoverUrl && (
                  <img
                    src={effectiveIconUrl}
                    alt=""
                    className="h-4 w-4 shrink-0 rounded-[4px] bg-white/[0.08] p-[1px] object-contain"
                  />
                )}
                <h3 className="truncate text-[14.5px] font-semibold tracking-tight">{displayName}</h3>
              </div>
              {!isStack && service.agent && (
                <span
                  className="shrink-0 rounded px-1.5 py-0.5 font-mono-tech text-[10px]"
                  style={{
                    background: 'var(--bg-inset)',
                    color: 'var(--text-muted)',
                    border: '1px solid var(--border-hairline)',
                  }}
                >
                  {service.agent}
                </span>
              )}
            </div>

            <div className="mt-1 flex items-center gap-1.5 truncate text-xs">
              {isStack ? (
                <span className="truncate text-[11.5px]" style={{ color: 'var(--text-secondary)' }}>
                  {Array.from(new Set(stackMembers.map((m) => m.port_role || m.page_title || m.name)))
                    .slice(0, 2)
                    .join(' · ')}
                </span>
              ) : service.session ? (
                <span
                  className="inline-flex max-w-full items-center gap-1 truncate rounded-md px-1.5 py-0.5 text-[11px] font-medium"
                  style={{
                    background: 'rgba(249, 115, 22, 0.12)',
                    color: 'var(--accent-signal)',
                    border: '1px solid rgba(249, 115, 22, 0.25)',
                  }}
                  title={`${t('drawer.taskSession')}: ${service.session}`}
                >
                  <Sparkles className="h-3 w-3 shrink-0" />
                  <span className="truncate">{service.session}</span>
                </span>
              ) : service.note ? (
                <span className="truncate text-[11.5px]" style={{ color: 'var(--text-secondary)' }}>
                  {service.note}
                </span>
              ) : service.port_role ? (
                <span className="truncate text-[11.5px]" style={{ color: 'var(--text-secondary)' }}>
                  {service.port_role}
                </span>
              ) : service.page_title ? (
                <span className="truncate text-[11.5px]" style={{ color: 'var(--text-secondary)' }}>
                  {service.page_title}
                </span>
              ) : service.git_branch ? (
                <span
                  className="inline-flex items-center gap-1 font-mono-tech text-[11px]"
                  style={{ color: 'var(--text-secondary)' }}
                >
                  <GitBranch className="h-3 w-3 opacity-70" />
                  {service.git_branch}
                  {service.is_worktree ? ' · wt' : ''}
                </span>
              ) : (
                <span className="truncate font-mono-tech text-[11px]" style={{ color: 'var(--text-muted)' }}>
                  {isPureLink
                    ? openUrl.replace(/^https?:\/\//i, '')
                    : service.framework || service.process_name || t('card.fallbackSubtitle')}
                </span>
              )}
            </div>
          </div>

          <div
            className="mt-3 flex items-center justify-between gap-2 border-t pt-2.5"
            style={{ borderColor: 'var(--border-hairline)' }}
            onClick={(e) => e.stopPropagation()}
          >
            {isPureLink ? (
              <span
                className="max-w-[140px] truncate rounded-md px-2 py-1 font-mono-tech text-[10.5px]"
                style={{
                  color: 'var(--text-muted)',
                  background: 'var(--bg-inset)',
                  border: '1px solid var(--border-hairline)',
                }}
              >
                {openUrl.replace(/^https?:\/\//i, '').split('/')[0]}
              </span>
            ) : (
              <div
                className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 font-mono-tech text-[11px] font-medium"
                style={{
                  color: memTone.color,
                  background: memTone.bg,
                  border: `1px solid ${memTone.border}`,
                }}
                title={ramTooltip}
              >
                <span>
                  {ramPrefix}
                  {formatRAM(totalRAM)}
                </span>
                {!isStack && ramInfo.processCount > 1 && (
                  <span className="text-[10px] opacity-65">×{ramInfo.processCount}</span>
                )}
              </div>
            )}

            <div className="flex items-center gap-1.5">
              <MagneticButton
                onClick={() => onInspect(service)}
                title={t('card.inspectTooltip')}
                className="ctrl-btn-inset rounded-lg p-1.5 opacity-80 hover:opacity-100"
              >
                <SlidersHorizontal className="h-3.5 w-3.5" />
              </MagneticButton>

              {effectiveKind === 'desktop_app' && desktopMember ? (
                <MagneticButton
                  strength={0.22}
                  onClick={() => onAction(desktopMember, 'focus_app')}
                  className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium shadow-sm transition-opacity hover:opacity-92"
                  style={{
                    background: 'var(--btn-primary-bg)',
                    color: 'var(--btn-primary-text)',
                  }}
                >
                  <AppWindow className="h-3.5 w-3.5" />
                  <span>{t('card.openApp')}</span>
                </MagneticButton>
              ) : effectiveKind === 'copy' ? (
                <MagneticButton
                  strength={0.22}
                  onClick={handleCopyAddress}
                  className="ctrl-btn-strong inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium"
                >
                  {copiedAddr ? (
                    <Check className="h-3.5 w-3.5 text-emerald-400" />
                  ) : (
                    <Copy className="h-3.5 w-3.5 opacity-80" />
                  )}
                  <span>{copiedAddr ? t('drawer.copiedUrl') : t('card.copyAddr')}</span>
                </MagneticButton>
              ) : (
                <MagneticButton
                  strength={0.22}
                  href={openUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="group/open inline-flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1.5 text-xs font-medium shadow-sm transition-opacity hover:opacity-92"
                  style={{
                    background: 'var(--btn-primary-bg)',
                    color: 'var(--btn-primary-text)',
                  }}
                >
                  <span>{t('card.open')}</span>
                  <ArrowUpRight className="h-3.5 w-3.5 transition-transform duration-150 group-hover/open:translate-x-0.5 group-hover/open:-translate-y-0.5" />
                </MagneticButton>
              )}
            </div>
          </div>
        </div>

        {/* Drop-to-group merge overlay */}
        {isMergeTarget && (
          <div className="pointer-events-none absolute inset-0 z-30 flex items-center justify-center rounded-2xl bg-orange-500/14">
            <div
              className="inline-flex items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-xs font-semibold text-white shadow-xl"
              style={{
                background: 'rgba(249, 115, 22, 0.95)',
                borderColor: 'rgba(255, 255, 255, 0.28)',
              }}
            >
              <FolderPlus className="h-3.5 w-3.5" />
              <span>{mergeTargetLabel || t('groups.dropToCreateGroup')}</span>
            </div>
          </div>
        )}
      </motion.div>
    </div>
  );
});
