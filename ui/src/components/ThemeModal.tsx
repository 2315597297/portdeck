import { useState } from 'react';
import { motion } from 'motion/react';
import { Check, Copy, Layers, Moon, Sun, X } from 'lucide-react';
import { api } from '../api';
import { useI18n } from '../i18n';
import type { UIThemeInfo } from '../types';
import { MagneticButton, ModalShell, SPRING_SNAPPY } from './MotionPrimitives';

interface ThemeModalProps {
  open: boolean;
  theme: 'dark' | 'light';
  activeUI: string;
  availableUIs: UIThemeInfo[];
  onSetTheme: (t: 'dark' | 'light') => void;
  onClose: () => void;
  onToast: (msg: string) => void;
}

export function ThemeModal({
  open,
  theme,
  activeUI,
  availableUIs,
  onSetTheme,
  onClose,
  onToast,
}: ThemeModalProps) {
  const { t } = useI18n();
  const [copiedPrompt, setCopiedPrompt] = useState(false);

  const aiPrompt = `Read ui-contract.json and /sdk/portdeck-sdk.js in the PortDeck repo. Create a standalone single-file HTML custom UI in ~/.portdeck/ui/my-custom-deck/index.html with my preferred aesthetic, connecting to PortDeckSDK.createClient() for live SSE updates, service actions, cover art, and process-tree RAM pills.`;

  const switchExternalUI = async (id: string) => {
    try {
      await api.setActiveUI(id);
      onToast(t('toasts.uiSwitched', { id }));
      setTimeout(() => window.location.reload(), 400);
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Switch failed');
    }
  };

  return (
    <ModalShell open={open} onClose={onClose} maxWidth={550} ariaLabel={t('themeModal.title')}>
      <div
        className="w-full overflow-hidden rounded-2xl border p-6"
        style={{
          background: 'var(--bg-elevated)',
          borderColor: 'var(--border-strong)',
          boxShadow: 'var(--shadow-elevated)',
        }}
      >
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h2 className="text-base font-semibold tracking-tight">{t('themeModal.title')}</h2>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('themeModal.subtitle')}
            </p>
          </div>
          <button
            onClick={onClose}
            aria-label="Close"
            className="rounded-lg p-1.5 opacity-70 transition-opacity hover:opacity-100"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Built-in Surface Finishes */}
        <div className="mb-4">
          <div className="mb-2 text-[11px] font-medium uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
            {t('themeModal.surfaceFinish')}
          </div>
          <div className="grid grid-cols-2 gap-2.5 text-xs">
            <motion.button
              whileHover={{ y: -1.5 }}
              whileTap={{ scale: 0.98 }}
              transition={SPRING_SNAPPY}
              onClick={() => onSetTheme('dark')}
              className="flex items-center gap-3 rounded-xl border p-3.5 text-left"
              style={{
                background: '#0e0e11',
                color: '#f4f4f5',
                borderColor: theme === 'dark' ? 'var(--accent-signal)' : 'var(--border-hairline)',
              }}
            >
              <Moon className="h-4 w-4 text-zinc-300" />
              <div>
                <div className="font-semibold">{t('themeModal.obsidianTitle')}</div>
                <div className="text-[11px] text-zinc-400">{t('themeModal.obsidianDesc')}</div>
              </div>
            </motion.button>
            <motion.button
              whileHover={{ y: -1.5 }}
              whileTap={{ scale: 0.98 }}
              transition={SPRING_SNAPPY}
              onClick={() => onSetTheme('light')}
              className="flex items-center gap-3 rounded-xl border p-3.5 text-left"
              style={{
                background: '#f4f3ef',
                color: '#18181b',
                borderColor: theme === 'light' ? 'var(--accent-signal)' : 'var(--border-hairline)',
              }}
            >
              <Sun className="h-4 w-4 text-orange-600" />
              <div>
                <div className="font-semibold">{t('themeModal.ceramicTitle')}</div>
                <div className="text-[11px] text-zinc-500">{t('themeModal.ceramicDesc')}</div>
              </div>
            </motion.button>
          </div>
        </div>

        {/* Hot-Swappable External UI Packages */}
        <div className="mb-4">
          <div className="mb-2 text-[11px] font-medium uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
            {t('themeModal.installedEngines')}
          </div>
          <div className="space-y-1.5">
            {availableUIs.map((u) => (
              <motion.button
                key={u.id}
                whileHover={{ x: 2 }}
                whileTap={{ scale: 0.99 }}
                transition={SPRING_SNAPPY}
                onClick={() => switchExternalUI(u.id)}
                className="flex w-full items-center justify-between rounded-xl border px-3.5 py-2.5 text-left text-xs"
                style={{
                  background: 'var(--bg-inset)',
                  borderColor: activeUI === u.id ? 'var(--accent-signal)' : 'var(--border-hairline)',
                }}
              >
                <div className="flex items-center gap-2.5">
                  <Layers className="h-3.5 w-3.5 opacity-60" />
                  <div>
                    <div className="font-semibold">{u.name}</div>
                    <div className="text-[11px]" style={{ color: 'var(--text-muted)' }}>
                      {u.description}
                    </div>
                  </div>
                </div>
                {activeUI === u.id && (
                  <span className="font-mono-tech rounded bg-orange-500/15 px-2 py-0.5 text-[10px] text-orange-400">
                    {t('themeModal.activeBadge')}
                  </span>
                )}
              </motion.button>
            ))}
          </div>
        </div>

        {/* AI One-Prompt Rebuild Helper */}
        <div
          className="rounded-xl border p-3.5 text-xs"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        >
          <div className="mb-1.5 flex items-center justify-between">
            <span className="font-semibold">{t('themeModal.aiTitle')}</span>
            <MagneticButton
              onClick={() => {
                navigator.clipboard.writeText(aiPrompt);
                setCopiedPrompt(true);
                setTimeout(() => setCopiedPrompt(false), 1600);
              }}
              className="inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[11px]"
              style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
            >
              {copiedPrompt ? <Check className="h-3 w-3 text-emerald-400" /> : <Copy className="h-3 w-3" />}
              {copiedPrompt ? t('themeModal.copied') : t('themeModal.copyAiPrompt')}
            </MagneticButton>
          </div>
          <p className="text-[11px] leading-relaxed" style={{ color: 'var(--text-secondary)' }}>
            {t('themeModal.contractHintPrefix')}{' '}
            <a href="/api/v1/ui-contract" target="_blank" rel="noreferrer" className="underline">
              /api/v1/ui-contract
            </a>{' '}
            {t('themeModal.contractHintMid')}{' '}
            <a href="/sdk/portdeck-sdk.js" target="_blank" rel="noreferrer" className="underline">
              /sdk/portdeck-sdk.js
            </a>
            .
          </p>
          <p className="mt-1.5 font-mono-tech text-[10px]" style={{ color: 'var(--text-muted)' }}>
            {t('themeModal.localesHint')}
          </p>
        </div>
      </div>
    </ModalShell>
  );
}
