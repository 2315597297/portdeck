import type React from 'react';
import { motion, type MotionValue } from 'motion/react';
import { Layers, Monitor, Pin } from 'lucide-react';
import { useI18n } from '../../i18n';
import type { Service } from '../../types';
import { SPRING_SNAPPY } from '../MotionPrimitives';
import { ledClass, type CardDerivedModel } from './cardHelpers';

export interface CoverStageSprings {
  coverRotX: MotionValue<number>;
  coverRotY: MotionValue<number>;
  iconRotX: MotionValue<number>;
  iconRotY: MotionValue<number>;
  artX: MotionValue<number>;
  artY: MotionValue<number>;
  depthX: MotionValue<number>;
  depthY: MotionValue<number>;
  glowX: MotionValue<number>;
  glowY: MotionValue<number>;
  coverScale: MotionValue<number>;
  iconScale: MotionValue<number>;
}

interface CardCoverHeroProps {
  coverRef: React.RefObject<HTMLDivElement | null>;
  service: Service;
  model: CardDerivedModel;
  springs: CoverStageSprings;
  showNodeBadge: boolean;
  onInspect: (svc: Service) => void;
  onTogglePin: (svc: Service) => void;
}

export function CardCoverHero({
  coverRef,
  service,
  model,
  springs,
  showNodeBadge,
  onInspect,
  onTogglePin,
}: CardCoverHeroProps) {
  const { t } = useI18n();
  const {
    isStack,
    stackMembers,
    preset,
    watermark,
    isRunning,
    displayName,
    effectiveCoverUrl,
    effectiveIconUrl,
    iconHero,
    statusLabel,
    modeLabel,
  } = model;

  return (
    <div
      ref={coverRef}
      className="relative h-44 w-full overflow-hidden border-b"
      style={{
        background: effectiveCoverUrl ? '#0b0b0e' : effectiveIconUrl ? iconHero.bg : preset.bg,
        borderColor: 'var(--border-hairline)',
      }}
    >
      {effectiveCoverUrl ? (
        <>
          <motion.img
            src={effectiveCoverUrl}
            alt={displayName}
            draggable={false}
            style={{
              transformPerspective: 720,
              rotateX: springs.coverRotX,
              rotateY: springs.coverRotY,
              x: springs.artX,
              y: springs.artY,
              scale: springs.coverScale,
              willChange: 'transform',
            }}
            className="h-full w-full object-cover"
          />
          <motion.div
            style={{ x: springs.depthX, y: springs.depthY }}
            className="cover-micro-grid pointer-events-none absolute -inset-4 opacity-90"
          />
          <div
            className="pointer-events-none absolute inset-0"
            style={{
              background:
                'linear-gradient(180deg, rgba(9,9,11,0.22) 0%, rgba(9,9,11,0.04) 44%, rgba(9,9,11,0.72) 100%)',
            }}
          />
        </>
      ) : effectiveIconUrl ? (
        <>
          <motion.div
            style={{
              transformPerspective: 720,
              rotateX: springs.coverRotX,
              rotateY: springs.coverRotY,
              x: springs.depthX,
              y: springs.depthY,
            }}
            className="cover-micro-grid pointer-events-none absolute -inset-6"
          />
          <motion.div
            style={{ x: springs.glowX, y: springs.glowY, background: iconHero.glow }}
            className="pointer-events-none absolute -inset-4"
          />
          <motion.img
            src={effectiveIconUrl}
            alt=""
            aria-hidden="true"
            style={{ x: springs.depthX, y: springs.depthY }}
            className="pointer-events-none absolute -right-4 top-1/2 h-40 w-40 -translate-y-1/2 scale-125 object-contain opacity-28 blur-2xl"
          />
          <div className="pointer-events-none absolute inset-y-0 right-7 flex items-center" style={{ perspective: 620 }}>
            <motion.div
              style={{
                rotateX: springs.iconRotX,
                rotateY: springs.iconRotY,
                x: springs.artX,
                y: springs.artY,
                scale: springs.iconScale,
                transformStyle: 'preserve-3d',
                willChange: 'transform',
              }}
              className="relative flex h-24 w-24 items-center justify-center"
            >
              <div
                className="absolute inset-0 rounded-[22px] border backdrop-blur-xl"
                style={{
                  background: 'rgba(18, 18, 22, 0.74)',
                  borderColor: iconHero.ring,
                  boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.22), 0 22px 42px -12px rgba(0,0,0,0.85)',
                }}
              />
              <img
                src={effectiveIconUrl}
                alt={displayName}
                draggable={false}
                style={{ transform: 'translateZ(20px)' }}
                className="relative z-10 h-14 w-14 object-contain drop-shadow-[0_10px_18px_rgba(0,0,0,0.65)]"
              />
            </motion.div>
          </div>
          <div
            className="pointer-events-none absolute inset-0"
            style={{
              background:
                'linear-gradient(180deg, rgba(9,9,11,0.16) 0%, rgba(9,9,11,0) 45%, rgba(9,9,11,0.68) 100%)',
            }}
          />
        </>
      ) : (
        <>
          <motion.div
            style={{
              transformPerspective: 720,
              rotateX: springs.coverRotX,
              rotateY: springs.coverRotY,
              x: springs.depthX,
              y: springs.depthY,
              backgroundImage: `linear-gradient(to right, ${preset.gridColor} 1px, transparent 1px), linear-gradient(to bottom, ${preset.gridColor} 1px, transparent 1px)`,
              backgroundSize: '20px 20px',
            }}
            className="pointer-events-none absolute -inset-6"
          />
          <motion.div
            style={{ x: springs.glowX, y: springs.glowY, background: preset.glow }}
            className="pointer-events-none absolute -inset-4"
          />
          <motion.span
            style={{
              transformPerspective: 650,
              rotateX: springs.iconRotX,
              rotateY: springs.iconRotY,
              x: springs.artX,
              y: springs.artY,
              color: preset.watermarkColor,
              willChange: 'transform',
            }}
            className="pointer-events-none absolute right-3.5 bottom-3 select-none font-mono-tech text-[34px] font-bold tracking-tighter"
          >
            {watermark}
          </motion.span>
        </>
      )}

      {/* Pointer specular glare */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 opacity-0 transition-opacity duration-300 group-hover:opacity-100"
        style={{
          background:
            'radial-gradient(280px circle at var(--mx, 50%) var(--my, 50%), rgba(255,255,255,0.13), transparent 62%)',
        }}
      />

      {/* Top-left status capsule */}
      <div className="absolute top-3 left-3 z-10 flex items-center gap-1.5">
        <span
          className="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 font-mono-tech text-[10px] font-medium uppercase tracking-wider text-zinc-100 backdrop-blur-md"
          style={{
            background: 'rgba(9, 9, 11, 0.68)',
            border: '1px solid rgba(255, 255, 255, 0.13)',
          }}
        >
          <span className={`led-dot ${ledClass(isRunning ? 'running' : service.status)}`} />
          {statusLabel}
        </span>

        {isStack ? (
          <span
            className="inline-flex items-center gap-1 rounded-full px-2 py-1 font-mono-tech text-[10px] font-medium text-zinc-100 backdrop-blur-md"
            style={{
              background: 'rgba(24, 24, 27, 0.78)',
              border: '1px solid rgba(255, 255, 255, 0.2)',
            }}
          >
            <Layers className="h-2.5 w-2.5 opacity-85" />
            {t('card.portsCount', { count: stackMembers.length })}
          </span>
        ) : modeLabel !== statusLabel ? (
          <span
            className="rounded-full px-2 py-1 font-mono-tech text-[10px] font-medium text-zinc-300 backdrop-blur-md"
            style={{
              background: 'rgba(9, 9, 11, 0.58)',
              border: '1px solid rgba(255, 255, 255, 0.1)',
            }}
          >
            {modeLabel}
          </span>
        ) : null}
      </div>

      {/* Top-right node badge and pin button */}
      <div className="absolute top-3 right-3 z-10 flex items-center gap-1.5" onClick={(e) => e.stopPropagation()}>
        {showNodeBadge && (
          <span
            title={`Host: ${service.node_name}`}
            className="inline-flex items-center gap-1 rounded-md px-2 py-1 font-mono-tech text-[10px] text-zinc-200 backdrop-blur-md"
            style={{
              background: 'rgba(9, 9, 11, 0.72)',
              border: '1px solid rgba(255, 255, 255, 0.14)',
            }}
          >
            <Monitor className="h-2.5 w-2.5 shrink-0 opacity-75" />
            {service.node_name}
          </span>
        )}
        <motion.button
          whileHover={{ scale: 1.1 }}
          whileTap={{ scale: 0.9 }}
          transition={SPRING_SNAPPY}
          onClick={() => onTogglePin(service)}
          title={service.pinned ? t('card.unpin') : t('card.pin')}
          aria-label={service.pinned ? t('card.unpin') : t('card.pin')}
          className={`cursor-pointer rounded-full p-1.5 backdrop-blur-md transition-opacity ${
            service.pinned ? 'text-amber-400 opacity-100' : 'text-zinc-300 opacity-0 group-hover:opacity-100'
          }`}
          style={{
            background: 'rgba(9, 9, 11, 0.64)',
            border: '1px solid rgba(255, 255, 255, 0.12)',
          }}
        >
          <Pin className="h-3 w-3" />
        </motion.button>
      </div>

      {/* Bottom-left port chips */}
      <div
        className="absolute right-3 bottom-2.5 left-3 z-10 flex flex-wrap items-center gap-1.5"
        onClick={(e) => e.stopPropagation()}
      >
        {isStack ? (
          <>
            {stackMembers.slice(0, 3).map((m) => (
              <button
                key={m.id}
                type="button"
                onClick={() => onInspect(m)}
                title={`${m.port_role || m.name} (:${m.port})`}
                className="port-chip-btn rounded px-1.5 py-0.5 font-mono-tech text-[10px] font-medium text-zinc-100 backdrop-blur-md"
              >
                :{m.port}
              </button>
            ))}
            {stackMembers.length > 3 && (
              <button
                type="button"
                onClick={() => onInspect(service)}
                className="port-chip-btn rounded px-1.5 py-0.5 font-mono-tech text-[10px] font-medium text-zinc-200 backdrop-blur-md"
              >
                +{stackMembers.length - 3}
              </button>
            )}
          </>
        ) : (
          service.port > 0 && (
            <span
              className="rounded px-1.5 py-0.5 font-mono-tech text-[11px] font-medium text-zinc-100 backdrop-blur-md"
              style={{
                background: 'rgba(9, 9, 11, 0.68)',
                border: '1px solid rgba(255, 255, 255, 0.12)',
              }}
            >
              :{service.port}
            </span>
          )
        )}
      </div>
    </div>
  );
}
