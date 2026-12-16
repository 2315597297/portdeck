import { useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { Check, Copy, Play, Sparkles, X } from 'lucide-react';
import { api } from '../api';
import { useI18n } from '../i18n';
import { MagneticButton, ModalShell, SPRING_VISCOUS } from './MotionPrimitives';

interface McpModalProps {
  open: boolean;
  hubPort: number;
  onClose: () => void;
}

export function McpModal({ open, hubPort, onClose }: McpModalProps) {
  const { t } = useI18n();
  const [copied, setCopied] = useState<string | null>(null);
  const [testOut, setTestOut] = useState<string | null>(null);
  const [testing, setTesting] = useState(false);

  const httpConfig = JSON.stringify(
    {
      mcpServers: {
        portdeck: {
          url: `http://127.0.0.1:${hubPort}/mcp`,
        },
      },
    },
    null,
    2
  );

  const stdioConfig = JSON.stringify(
    {
      mcpServers: {
        portdeck: {
          command: 'portdeck',
          args: hubPort === 19800 ? ['mcp-stdio'] : ['mcp-stdio', '--hub', `http://127.0.0.1:${hubPort}`],
        },
      },
    },
    null,
    2
  );

  const copy = (k: string, val: string) => {
    navigator.clipboard.writeText(val);
    setCopied(k);
    setTimeout(() => setCopied(null), 1600);
  };

  const runLiveTest = async () => {
    setTesting(true);
    try {
      const res = await api.callMCPStatusTest();
      const content = (res.result as { content?: { text?: string }[] })?.content?.[0]?.text;
      setTestOut(content || JSON.stringify(res, null, 2));
    } catch (e) {
      setTestOut(e instanceof Error ? e.message : 'MCP call failed');
    } finally {
      setTesting(false);
    }
  };

  return (
    <ModalShell open={open} onClose={onClose} maxWidth={590} ariaLabel={t('mcpModal.title')}>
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
            <div className="flex items-center gap-2">
              <Sparkles className="h-4 w-4 text-orange-400" />
              <h2 className="text-base font-semibold tracking-tight">{t('mcpModal.title')}</h2>
            </div>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('mcpModal.subtitle')}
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

        <div className="space-y-4 text-xs">
          <div>
            <div className="mb-1.5 flex items-center justify-between">
              <span className="font-medium">{t('mcpModal.httpTitle')}</span>
              <MagneticButton
                onClick={() => copy('http', httpConfig)}
                className="inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[11px]"
                style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
              >
                {copied === 'http' ? <Check className="h-3 w-3 text-emerald-400" /> : <Copy className="h-3 w-3" />}
                {copied === 'http' ? t('mcpModal.copied') : t('mcpModal.copyJson')}
              </MagneticButton>
            </div>
            <pre
              className="overflow-x-auto rounded-xl border p-3 font-mono-tech text-[11px]"
              style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
            >
              {httpConfig}
            </pre>
          </div>

          <div>
            <div className="mb-1.5 flex items-center justify-between">
              <span className="font-medium">{t('mcpModal.stdioTitle')}</span>
              <MagneticButton
                onClick={() => copy('stdio', stdioConfig)}
                className="inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[11px]"
                style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
              >
                {copied === 'stdio' ? <Check className="h-3 w-3 text-emerald-400" /> : <Copy className="h-3 w-3" />}
                {copied === 'stdio' ? t('mcpModal.copied') : t('mcpModal.copyJson')}
              </MagneticButton>
            </div>
            <pre
              className="overflow-x-auto rounded-xl border p-3 font-mono-tech text-[11px]"
              style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
            >
              {stdioConfig}
            </pre>
          </div>

          {/* Live Interactive MCP Test */}
          <div
            className="rounded-xl border p-3.5"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          >
            <div className="flex items-center justify-between">
              <span className="font-mono-tech text-[11px]" style={{ color: 'var(--text-secondary)' }}>
                {t('mcpModal.liveTestLabel')}
              </span>
              <MagneticButton
                onClick={runLiveTest}
                disabled={testing}
                className="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-[11px] font-semibold"
                style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
              >
                <Play className="h-3 w-3" />
                {testing ? t('mcpModal.calling') : t('mcpModal.runLiveTest')}
              </MagneticButton>
            </div>
            <AnimatePresence>
              {testOut && (
                <motion.pre
                  initial={{ opacity: 0, height: 0, marginTop: 0 }}
                  animate={{ opacity: 1, height: 'auto', marginTop: 12 }}
                  exit={{ opacity: 0, height: 0, marginTop: 0 }}
                  transition={SPRING_VISCOUS}
                  className="max-h-40 overflow-auto rounded-lg border p-2.5 font-mono-tech text-[11px] whitespace-pre-wrap"
                  style={{ background: '#08080a', borderColor: 'var(--border-hairline)', color: '#d4d4d8' }}
                >
                  {testOut}
                </motion.pre>
              )}
            </AnimatePresence>
          </div>
        </div>
      </div>
    </ModalShell>
  );
}
