import { useEffect, useRef, type CSSProperties, type ReactNode } from 'react';
import { AnimatePresence, motion, useMotionValue, useSpring } from 'motion/react';

// Spring presets shared by modals, rails, and tactile controls.
export const SPRING_SNAPPY = {
  type: 'spring' as const,
  stiffness: 520,
  damping: 34,
  mass: 0.65,
};

export const SPRING_VISCOUS = {
  type: 'spring' as const,
  stiffness: 390,
  damping: 33,
  mass: 0.82,
};

export const SPRING_GENTLE = {
  type: 'spring' as const,
  stiffness: 310,
  damping: 30,
  mass: 0.9,
};

interface MagneticButtonProps {
  children: ReactNode;
  className?: string;
  style?: CSSProperties;
  strength?: number;
  title?: string;
  type?: 'button' | 'submit' | 'reset';
  disabled?: boolean;
  onClick?: (e: React.MouseEvent) => void;
  ariaLabel?: string;
  href?: string;
  target?: string;
  rel?: string;
}

/**
 * MagneticButton adds subtle cursor attraction + spotlight glow + snappy spring tap compression.
 */
export function MagneticButton({
  children,
  className = '',
  style,
  strength = 0.16,
  title,
  type = 'button',
  disabled,
  onClick,
  ariaLabel,
  href,
  target,
  rel,
}: MagneticButtonProps) {
  const ref = useRef<HTMLElement>(null);
  const mx = useMotionValue(0);
  const my = useMotionValue(0);
  const sx = useSpring(mx, { stiffness: 360, damping: 24, mass: 0.5 });
  const sy = useSpring(my, { stiffness: 360, damping: 24, mass: 0.5 });

  const handleMove = (e: React.MouseEvent<HTMLElement>) => {
    const el = ref.current;
    if (!el || disabled) return;
    const rect = el.getBoundingClientRect();
    const rx = e.clientX - rect.left;
    const ry = e.clientY - rect.top;
    el.style.setProperty('--bx', `${rx}px`);
    el.style.setProperty('--by', `${ry}px`);
    const dx = (rx - rect.width / 2) * strength;
    const dy = (ry - rect.height / 2) * strength;
    mx.set(Math.max(-3, Math.min(3, dx)));
    my.set(Math.max(-2.5, Math.min(2.5, dy)));
  };

  const handleLeave = () => {
    mx.set(0);
    my.set(0);
  };

  if (href) {
    return (
      <motion.a
        ref={ref as React.RefObject<HTMLAnchorElement>}
        href={href}
        target={target}
        rel={rel}
        title={title}
        aria-label={ariaLabel}
        onClick={onClick}
        onMouseMove={handleMove}
        onMouseLeave={handleLeave}
        whileTap={{ scale: 0.96 }}
        transition={SPRING_SNAPPY}
        style={{ ...style, x: sx, y: sy }}
        className={`btn-sheen ${className}`}
      >
        {children}
      </motion.a>
    );
  }

  return (
    <motion.button
      ref={ref as React.RefObject<HTMLButtonElement>}
      type={type}
      title={title}
      aria-label={ariaLabel}
      disabled={disabled}
      onClick={onClick}
      onMouseMove={handleMove}
      onMouseLeave={handleLeave}
      whileTap={disabled ? undefined : { scale: 0.96 }}
      transition={SPRING_SNAPPY}
      style={{ ...style, x: sx, y: sy }}
      className={`btn-sheen ${className}`}
    >
      {children}
    </motion.button>
  );
}

interface ModalShellProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  alignTop?: boolean;
  maxWidth?: number;
  ariaLabel?: string;
}

/**
 * ModalShell gives every modal a crisp, viscous spring entrance/exit + frosted backdrop fade + Esc close.
 */
export function ModalShell({
  open,
  onClose,
  children,
  alignTop = false,
  maxWidth = 560,
  ariaLabel,
}: ModalShellProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          key="modal-shell-dialog"
          role="dialog"
          aria-modal="true"
          aria-label={ariaLabel}
          exit={{ pointerEvents: 'none' }}
          className={`fixed inset-0 z-50 flex justify-center p-4 ${
            alignTop ? 'items-start pt-[13vh]' : 'items-center'
          }`}
        >
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0, pointerEvents: 'none' }}
            transition={{ duration: 0.15, ease: 'easeOut' }}
            className="fixed inset-0 bg-black/55 backdrop-blur-[4px]"
            onClick={onClose}
          />
          <motion.div
            initial={{ opacity: 0, scale: 0.95, y: alignTop ? -10 : 14 }}
            animate={{ opacity: 1, scale: 1, y: 0, transition: SPRING_VISCOUS }}
            exit={{
              opacity: 0,
              scale: 0.96,
              y: alignTop ? -6 : 10,
              transition: { duration: 0.15, ease: 'easeOut' },
            }}
            style={{ maxWidth }}
            className="relative z-10 w-full"
          >
            {children}
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
