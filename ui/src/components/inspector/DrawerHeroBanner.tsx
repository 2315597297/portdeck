import { useRef } from 'react';
import { motion, useMotionValue, useSpring } from 'motion/react';
import { X } from 'lucide-react';
import { buildIconHeroBackdrop, resolveCoverPreset } from '../../covers';
import type { Service } from '../../types';
import { MagneticButton } from '../MotionPrimitives';

export interface DrawerHeroBannerProps {
  coverUrl: string;
  effectiveIcon: string;
  iconHero: ReturnType<typeof buildIconHeroBackdrop>;
  preset: ReturnType<typeof resolveCoverPreset>;
  title: string;
  subtitle: string;
  isRunning: boolean;
  status: Service['status'];
  portBadge: string;
  closeAria: string;
  onClose: () => void;
}

export function DrawerHeroBanner({
  coverUrl,
  effectiveIcon,
  iconHero,
  preset,
  title,
  subtitle,
  isRunning,
  status,
  portBadge,
  closeAria,
  onClose,
}: DrawerHeroBannerProps) {
  const bannerRef = useRef<HTMLDivElement>(null);
  const bgX = useMotionValue(0);
  const bgY = useMotionValue(0);
  const floatX = useMotionValue(0);
  const floatY = useMotionValue(0);
  const glowX = useMotionValue(0);
  const glowY = useMotionValue(0);
  const coverScale = useMotionValue(1.03);
  const iconScale = useMotionValue(1);

  const calmSpring = { stiffness: 165, damping: 26, mass: 0.65 };
  const springBgX = useSpring(bgX, calmSpring);
  const springBgY = useSpring(bgY, calmSpring);
  const springFloatX = useSpring(floatX, calmSpring);
  const springFloatY = useSpring(floatY, calmSpring);
  const springGlowX = useSpring(glowX, { stiffness: 145, damping: 26, mass: 0.72 });
  const springGlowY = useSpring(glowY, { stiffness: 145, damping: 26, mass: 0.72 });
  const springCoverScale = useSpring(coverScale, { stiffness: 200, damping: 26, mass: 0.6 });
  const springIconScale = useSpring(iconScale, { stiffness: 220, damping: 24, mass: 0.55 });

  const handleMove = (e: React.MouseEvent<HTMLDivElement>) => {
    const el = bannerRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    el.style.setProperty('--mx', `${x}px`);
    el.style.setProperty('--my', `${y}px`);
    const nx = Math.max(-1, Math.min(1, (x / rect.width - 0.5) * 2));
    const ny = Math.max(-1, Math.min(1, (y / rect.height - 0.5) * 2));
    bgX.set(-nx * 3);
    bgY.set(-ny * 2.5);
    floatX.set(nx * 4);
    floatY.set(ny * 3);
    glowX.set(nx * 6);
    glowY.set(ny * 4.5);
    coverScale.set(1.06);
    iconScale.set(1.04);
  };

  const handleLeave = () => {
    bgX.set(0);
    bgY.set(0);
    floatX.set(0);
    floatY.set(0);
    glowX.set(0);
    glowY.set(0);
    coverScale.set(1.03);
    iconScale.set(1);
  };

  return (
    <div
      className="shrink-0 border-b p-3"
      style={{ borderColor: 'var(--border-hairline)', background: 'var(--bg-inset)' }}
    >
      <div
        ref={bannerRef}
        onMouseMove={handleMove}
        onMouseLeave={handleLeave}
        style={{
          background: coverUrl ? '#0b0b0e' : effectiveIcon ? iconHero.bg : preset.bg,
          borderColor: 'var(--border-strong)',
          boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.08), 0 12px 26px -12px rgba(0,0,0,0.6)',
        }}
        className="group relative h-32 overflow-hidden rounded-xl border transition-colors duration-200"
      >
        {coverUrl ? (
          <>
            <motion.img
              src={coverUrl}
              alt={title}
              style={{ x: springBgX, y: springBgY, scale: springCoverScale }}
              className="h-full w-full object-cover"
            />
            <motion.div
              style={{ x: springFloatX, y: springFloatY }}
              className="cover-micro-grid pointer-events-none absolute -inset-4 opacity-90"
            />
            <div
              className="pointer-events-none absolute inset-0"
              style={{ background: 'linear-gradient(180deg, rgba(9,9,11,.18), rgba(9,9,11,.84))' }}
            />
          </>
        ) : effectiveIcon ? (
          <>
            <motion.div
              style={{ x: springBgX, y: springBgY }}
              className="cover-micro-grid pointer-events-none absolute -inset-4"
            />
            <motion.div
              style={{ x: springGlowX, y: springGlowY, background: iconHero.glow }}
              className="pointer-events-none absolute -inset-4"
            />
            <motion.img
              src={effectiveIcon}
              alt=""
              aria-hidden="true"
              style={{ x: springGlowX, y: springGlowY }}
              className="pointer-events-none absolute right-6 top-1/2 h-32 w-32 -translate-y-1/2 object-contain opacity-30 blur-2xl"
            />
            <div className="pointer-events-none absolute inset-y-0 right-14 flex items-center">
              <motion.div
                style={{
                  x: springFloatX,
                  y: springFloatY,
                  scale: springIconScale,
                  background: 'rgba(18,18,22,0.78)',
                  borderColor: iconHero.ring,
                  boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.22), 0 14px 28px -8px rgba(0,0,0,0.8)',
                }}
                className="flex h-[68px] w-[68px] items-center justify-center rounded-2xl border backdrop-blur-xl"
              >
                <img
                  src={effectiveIcon}
                  alt=""
                  className="h-10 w-10 object-contain drop-shadow-[0_6px_12px_rgba(0,0,0,0.6)]"
                />
              </motion.div>
            </div>
            <div
              className="pointer-events-none absolute inset-0"
              style={{ background: 'linear-gradient(180deg, rgba(9,9,11,.12), rgba(9,9,11,.82))' }}
            />
          </>
        ) : (
          <>
            <motion.div
              style={{
                x: springBgX,
                y: springBgY,
                backgroundImage: `linear-gradient(to right, ${preset.gridColor} 1px, transparent 1px), linear-gradient(to bottom, ${preset.gridColor} 1px, transparent 1px)`,
                backgroundSize: '20px 20px',
              }}
              className="pointer-events-none absolute -inset-4"
            />
            <motion.div
              style={{ x: springGlowX, y: springGlowY, background: preset.glow }}
              className="pointer-events-none absolute -inset-4"
            />
          </>
        )}

        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 opacity-0 transition-opacity duration-300 group-hover:opacity-100"
          style={{
            background:
              'radial-gradient(260px circle at var(--mx, 50%) var(--my, 50%), rgba(255,255,255,0.10), transparent 62%)',
          }}
        />

        <div className="absolute top-2.5 right-2.5 z-30">
          <MagneticButton
            onClick={onClose}
            ariaLabel={closeAria}
            className="cursor-pointer rounded-lg p-1.5 text-zinc-200 backdrop-blur-md hover:text-white"
            style={{
              background: 'rgba(9,9,11,.74)',
              border: '1px solid rgba(255,255,255,.16)',
            }}
          >
            <X className="h-4 w-4" />
          </MagneticButton>
        </div>

        <div className="absolute right-4 bottom-3 left-4 z-20 flex items-end justify-between gap-2">
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              <span
                className={`led-dot ${
                  isRunning ? 'led-running' : status === 'sleeping' ? 'led-sleeping' : 'led-stopped'
                }`}
              />
              <h2 className="truncate text-lg font-semibold tracking-tight text-white">{title}</h2>
              <span className="font-mono-tech rounded-md bg-white/10 px-1.5 py-0.5 text-[11px] text-zinc-200">
                {portBadge}
              </span>
            </div>
            <p className="mt-0.5 truncate font-mono-tech text-[11px] text-zinc-300/85">{subtitle}</p>
          </div>
        </div>
      </div>
    </div>
  );
}
