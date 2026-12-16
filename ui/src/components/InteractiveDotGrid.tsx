import { useEffect, useRef } from 'react';

interface InteractiveDotGridProps {
  theme: 'dark' | 'light';
}

const SPACING = 22;
const RADIUS = 165;
const MAX_DISPLACE = 4.6;

/**
 * InteractiveDotGrid renders a 22px background dot-matrix canvas that subtly reacts
 * to cursor movement and stops requesting animation frames once motion settles.
 */
export function InteractiveDotGrid({ theme }: InteractiveDotGridProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const themeRef = useRef(theme);
  themeRef.current = theme;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    let width = window.innerWidth;
    let height = window.innerHeight;
    let dpr = Math.min(window.devicePixelRatio || 1, 2);

    // Target pointer coordinates and smoothed virtual pointer position.
    let targetX = -9999;
    let targetY = -9999;
    let curX = -9999;
    let curY = -9999;
    let targetPresence = 0;
    let curPresence = 0;
    let rafId: number | null = null;

    const resize = () => {
      width = window.innerWidth;
      height = window.innerHeight;
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.floor(width * dpr);
      canvas.height = Math.floor(height * dpr);
      canvas.style.width = `${width}px`;
      canvas.style.height = `${height}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      drawFrame();
    };

    const drawFrame = () => {
      ctx.clearRect(0, 0, width, height);

      const isDark = themeRef.current === 'dark';
      const baseRGB = isDark ? '244, 244, 245' : '24, 24, 27';
      const glowRGB = isDark ? '249, 115, 22' : '234, 88, 12';
      const baseAlpha = isDark ? 0.062 : 0.072;
      const baseRadius = 1.0;

      const cols = Math.ceil(width / SPACING) + 1;
      const rows = Math.ceil(height / SPACING) + 1;
      const active = curPresence > 0.01 && !reducedMotion;

      // Batch untouched background dots into a single canvas path.
      ctx.fillStyle = `rgba(${baseRGB}, ${baseAlpha})`;
      ctx.beginPath();

      const hotDots: Array<{ x: number; y: number; r: number; t: number }> = [];

      for (let row = 0; row < rows; row++) {
        const gy = row * SPACING + 11;
        const dy = gy - curY;
        const nearY = active && Math.abs(dy) < RADIUS;

        for (let col = 0; col < cols; col++) {
          const gx = col * SPACING + 11;

          if (nearY) {
            const dx = gx - curX;
            if (Math.abs(dx) < RADIUS) {
              const distSq = dx * dx + dy * dy;
              if (distSq < RADIUS * RADIUS) {
                const dist = Math.sqrt(distSq);
                const norm = 1 - dist / RADIUS;
                // Smooth cubic ease for organic magnetic field falloff
                const ease = norm * norm * (3 - 2 * norm) * curPresence;
                const push = ease * MAX_DISPLACE;
                const inv = dist > 0.001 ? 1 / dist : 0;
                const ox = gx + dx * inv * push;
                const oy = gy + dy * inv * push;
                hotDots.push({
                  x: ox,
                  y: oy,
                  r: baseRadius + ease * 0.95,
                  t: ease,
                });
                continue;
              }
            }
          }

          ctx.moveTo(gx + baseRadius, gy);
          ctx.arc(gx, gy, baseRadius, 0, Math.PI * 2);
        }
      }
      ctx.fill();

      // Render pointer-reactive dots with an accent tint near the cursor center.
      for (let i = 0; i < hotDots.length; i++) {
        const d = hotDots[i];
        const alpha = baseAlpha + d.t * (isDark ? 0.34 : 0.28);
        if (d.t > 0.35) {
          ctx.fillStyle = `rgba(${glowRGB}, ${(d.t * (isDark ? 0.42 : 0.34)).toFixed(3)})`;
        } else {
          ctx.fillStyle = `rgba(${baseRGB}, ${alpha.toFixed(3)})`;
        }
        ctx.beginPath();
        ctx.arc(d.x, d.y, d.r, 0, Math.PI * 2);
        ctx.fill();
      }
    };

    const tick = () => {
      rafId = null;
      // Damped pointer interpolation.
      if (curX < -5000 && targetX > -5000) {
        curX = targetX;
        curY = targetY;
      } else if (targetX > -5000) {
        curX += (targetX - curX) * 0.17;
        curY += (targetY - curY) * 0.17;
      }
      curPresence += (targetPresence - curPresence) * 0.14;

      drawFrame();

      const dx = Math.abs(targetX - curX);
      const dy = Math.abs(targetY - curY);
      const dp = Math.abs(targetPresence - curPresence);
      if ((targetPresence > 0 && (dx > 0.2 || dy > 0.2)) || dp > 0.004) {
        rafId = requestAnimationFrame(tick);
      }
    };

    const schedule = () => {
      if (rafId === null) {
        rafId = requestAnimationFrame(tick);
      }
    };

    const onPointerMove = (e: PointerEvent) => {
      // Pause background canvas updates while dragging cards.
      if (document.body.classList.contains('portdeck-dragging')) return;
      targetX = e.clientX;
      targetY = e.clientY;
      targetPresence = 1;
      schedule();
    };

    const onPointerLeave = () => {
      targetPresence = 0;
      schedule();
    };

    resize();
    window.addEventListener('resize', resize);
    window.addEventListener('pointermove', onPointerMove, { passive: true });
    document.addEventListener('mouseleave', onPointerLeave);
    window.addEventListener('blur', onPointerLeave);

    return () => {
      if (rafId !== null) cancelAnimationFrame(rafId);
      window.removeEventListener('resize', resize);
      window.removeEventListener('pointermove', onPointerMove);
      document.removeEventListener('mouseleave', onPointerLeave);
      window.removeEventListener('blur', onPointerLeave);
    };
  }, []);

  // Re-paint canvas cleanly when dark/light surface finish toggles
  useEffect(() => {
    window.dispatchEvent(new Event('resize'));
  }, [theme]);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0"
    />
  );
}
