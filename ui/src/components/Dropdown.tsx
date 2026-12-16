import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { Check, ChevronDown } from 'lucide-react';
import { SPRING_SNAPPY } from './MotionPrimitives';

export interface DropdownOption<T extends string> {
  value: T;
  label: string;
  badge?: string;
}

interface DropdownProps<T extends string> {
  value: T;
  options: DropdownOption<T>[];
  onChange: (value: T) => void;
  icon?: ReactNode;
  align?: 'left' | 'right';
  triggerLabel?: string;
  title?: string;
  minWidth?: number;
}

export function Dropdown<T extends string>({
  value,
  options,
  onChange,
  icon,
  align = 'right',
  triggerLabel,
  title,
  minWidth = 176,
}: DropdownProps<T>) {
  const [open, setOpen] = useState(false);
  const [hovered, setHovered] = useState<string | null>(null);
  const [focusIdx, setFocusIdx] = useState<number>(-1);
  const wrapRef = useRef<HTMLDivElement>(null);
  const uid = useId();

  const current = options.find((o) => o.value === value) || options[0];

  useEffect(() => {
    if (!open) return;
    const onDocDown = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false);
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        setFocusIdx((i) => (i + 1) % options.length);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        setFocusIdx((i) => (i <= 0 ? options.length - 1 : i - 1));
      } else if (e.key === 'Enter' && focusIdx >= 0 && options[focusIdx]) {
        e.preventDefault();
        onChange(options[focusIdx].value);
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onDocDown);
    window.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDocDown);
      window.removeEventListener('keydown', onKey);
    };
  }, [open, focusIdx, options, onChange]);

  const toggle = () => {
    setOpen((prev) => {
      const next = !prev;
      if (next) {
        const idx = options.findIndex((o) => o.value === value);
        setFocusIdx(idx);
        setHovered(value);
      }
      return next;
    });
  };

  return (
    <div ref={wrapRef} className="relative inline-block text-xs">
      <motion.button
        type="button"
        title={title}
        aria-haspopup="listbox"
        aria-expanded={open}
        whileHover={{ y: -0.5 }}
        whileTap={{ scale: 0.97 }}
        transition={SPRING_SNAPPY}
        onClick={toggle}
        className="ctrl-btn inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 font-medium"
        style={
          open
            ? {
                background: 'var(--bg-surface-hover)',
                borderColor: 'var(--border-hover)',
              }
            : undefined
        }
      >
        {icon && <span className="opacity-70">{icon}</span>}
        <span>{triggerLabel ?? current?.label}</span>
        <motion.span
          animate={{ rotate: open ? 180 : 0 }}
          transition={SPRING_SNAPPY}
          className="inline-flex opacity-60"
        >
          <ChevronDown className="h-3.5 w-3.5" />
        </motion.span>
      </motion.button>

      <AnimatePresence>
        {open && (
          <motion.div
            role="listbox"
            initial={{ opacity: 0, y: -6, scale: 0.95 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -4, scale: 0.97 }}
            transition={SPRING_SNAPPY}
            style={{
              minWidth,
              transformOrigin: align === 'right' ? 'top right' : 'top left',
              background: 'var(--bg-elevated)',
              borderColor: 'var(--border-strong)',
              boxShadow: 'var(--shadow-elevated)',
            }}
            className={`absolute top-full z-50 mt-1.5 overflow-hidden rounded-xl border p-1 backdrop-blur-2xl ${
              align === 'right' ? 'right-0' : 'left-0'
            }`}
          >
            {options.map((opt, idx) => {
              const selected = opt.value === value;
              const isHot = hovered === opt.value || focusIdx === idx;
              return (
                <button
                  key={opt.value}
                  type="button"
                  role="option"
                  aria-selected={selected}
                  onMouseEnter={() => {
                    setHovered(opt.value);
                    setFocusIdx(idx);
                  }}
                  onClick={() => {
                    onChange(opt.value);
                    setOpen(false);
                  }}
                  className="relative flex w-full cursor-pointer items-center justify-between gap-3 rounded-lg px-2.5 py-2 text-left text-xs font-medium transition-colors"
                  style={{
                    color: selected || isHot ? 'var(--text-primary)' : 'var(--text-secondary)',
                  }}
                >
                  {isHot && (
                    <motion.span
                      layoutId={`dd-pill-${uid}`}
                      transition={SPRING_SNAPPY}
                      className="pointer-events-none absolute inset-0 rounded-lg"
                      style={{ background: 'var(--hover-pill-bg)' }}
                    />
                  )}
                  <span className="relative z-10 flex min-w-0 flex-1 items-center gap-2">
                    <span className="truncate">{opt.label}</span>
                    {opt.badge && (
                      <span
                        className="font-mono-tech shrink-0 whitespace-nowrap rounded px-1.5 py-0.5 text-[9px] uppercase"
                        style={{
                          background: 'var(--bg-surface)',
                          color: 'var(--text-muted)',
                          border: '1px solid var(--border-hairline)',
                        }}
                      >
                        {opt.badge}
                      </span>
                    )}
                  </span>
                  <span className="relative z-10 flex h-3.5 w-3.5 items-center justify-center">
                    {selected && (
                      <motion.span
                        initial={{ scale: 0.5, opacity: 0 }}
                        animate={{ scale: 1, opacity: 1 }}
                        transition={SPRING_SNAPPY}
                      >
                        <Check className="h-3.5 w-3.5" style={{ color: 'var(--accent-signal)' }} />
                      </motion.span>
                    )}
                  </span>
                </button>
              );
            })}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
