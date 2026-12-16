import { useEffect, useState } from 'react';
import { motion } from 'motion/react';
import { Check, Copy, Download, ExternalLink, Laptop, Loader2, RefreshCw, ShieldAlert, Trash2, X } from 'lucide-react';
import { api, formatRAM } from '../api';
import { useI18n } from '../i18n';
import type { JoinTokenResponse, NodeInfo } from '../types';
import { MagneticButton, ModalShell, SPRING_SNAPPY } from './MotionPrimitives';

interface ClusterModalProps {
  open: boolean;
  hubPort: number;
  nodes: NodeInfo[];
  onClose: () => void;
  onRefresh: () => void;
  onToast: (msg: string) => void;
}

export function ClusterModal({ open, hubPort, nodes, onClose, onRefresh, onToast }: ClusterModalProps) {
  const { t } = useI18n();
  const [joinData, setJoinData] = useState<JoinTokenResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [fixingFw, setFixingFw] = useState(false);
  const [copied, setCopied] = useState<string | null>(null);
  const [osTab, setOsTab] = useState<'unix' | 'win'>(() =>
    typeof navigator !== 'undefined' && navigator.platform.toLowerCase().includes('win') ? 'win' : 'unix'
  );

  const mintToken = async () => {
    setLoading(true);
    try {
      const res = await api.createJoinToken();
      setJoinData(res);
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Failed to create join token');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!open) return;
    const isExpired = joinData?.expires_at ? Date.parse(joinData.expires_at) <= Date.now() : true;
    if (!joinData || isExpired) {
      mintToken();
    }
  }, [open]);

  const copy = (k: string, val: string) => {
    navigator.clipboard.writeText(val);
    setCopied(k);
    setTimeout(() => setCopied(null), 1600);
  };

  const unpair = async (id: string) => {
    await api.deleteNode(id);
    onToast(t('toasts.nodeRemoved'));
    onRefresh();
  };

  const handleAllowFirewall = async () => {
    setFixingFw(true);
    try {
      const res = await api.allowFirewall();
      setJoinData((prev) => (prev ? { ...prev, firewall: res.firewall } : prev));
      if (!res.firewall?.blocked) {
        onToast(t('clusterModal.firewallFixed', { port: hubPort }));
      }
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Firewall update cancelled');
    } finally {
      setFixingFw(false);
    }
  };

  return (
    <ModalShell open={open} onClose={onClose} maxWidth={610} ariaLabel={t('clusterModal.title')}>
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
            <h2 className="text-base font-semibold tracking-tight">{t('clusterModal.title')}</h2>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('clusterModal.subtitle')}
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

        {/* Windows Firewall Inbound Block Warning + 1-Click UAC Allow */}
        {joinData?.firewall?.blocked && (
          <div
            className="mb-3.5 rounded-xl border p-3.5 text-xs"
            style={{
              background: 'rgba(245, 158, 11, 0.08)',
              borderColor: 'rgba(245, 158, 11, 0.3)',
            }}
          >
            <div className="flex items-start justify-between gap-3">
              <div className="flex min-w-0 items-start gap-2.5">
                <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-amber-400" />
                <div>
                  <div className="font-semibold text-amber-300">{t('clusterModal.firewallTitle')}</div>
                  <p className="mt-0.5 text-[11px] leading-relaxed" style={{ color: 'var(--text-secondary)' }}>
                    {joinData.firewall.code === 'block_rule'
                      ? t('clusterModal.firewallBlockRule')
                      : t('clusterModal.firewallDesc', { port: hubPort })}
                  </p>
                </div>
              </div>
              <div className="flex shrink-0 items-center gap-1.5">
                <MagneticButton
                  onClick={handleAllowFirewall}
                  disabled={fixingFw}
                  className="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-[11px] font-semibold"
                  style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
                >
                  {fixingFw && <Loader2 className="h-3 w-3 animate-spin" />}
                  <span>{fixingFw ? t('clusterModal.firewallFixing') : t('clusterModal.firewallFixBtn')}</span>
                </MagneticButton>
                {joinData.firewall.fix_cmd && (
                  <button
                    onClick={() => copy('fw', joinData.firewall!.fix_cmd!)}
                    className="cursor-pointer rounded-lg border px-2 py-1.5 text-[11px] hover:border-[var(--border-strong)]"
                    style={{
                      background: 'var(--bg-surface)',
                      borderColor: 'var(--border-hairline)',
                      color: 'var(--text-secondary)',
                    }}
                  >
                    {copied === 'fw' ? t('clusterModal.copied') : t('clusterModal.copy')}
                  </button>
                )}
              </div>
            </div>
          </div>
        )}

        {/* One-Time Browser Onboarding Link */}
        <div
          className="rounded-xl border p-4"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        >
          <div className="mb-2 flex items-center justify-between">
            <span className="text-[11px] font-medium uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
              {t('clusterModal.step1')}
            </span>
            <button
              onClick={mintToken}
              disabled={loading}
              className="inline-flex items-center gap-1 text-[11px] opacity-75 transition-opacity hover:opacity-100"
            >
              <RefreshCw className={`h-3 w-3 ${loading ? 'animate-spin' : ''}`} />
              {t('clusterModal.newCode')}
            </button>
          </div>

          {joinData && (
            <>
              <div className="flex items-center gap-2">
                <code
                  className="flex-1 truncate rounded-lg border px-3 py-2 font-mono-tech text-xs"
                  style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
                >
                  {joinData.join_url}
                </code>
                <MagneticButton
                  onClick={() => copy('url', joinData.join_url)}
                  ariaLabel="Copy pairing URL"
                  className="rounded-lg border px-2.5 py-2 text-xs"
                  style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
                >
                  {copied === 'url' ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
                </MagneticButton>
                <MagneticButton
                  href={joinData.join_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-lg border px-2.5 py-2 text-xs"
                  style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
                  title={t('clusterModal.previewTooltip')}
                >
                  <ExternalLink className="h-3.5 w-3.5" />
                </MagneticButton>
              </div>

              <div className="mt-3.5">
                <div className="mb-2 flex items-center justify-between text-[11px]">
                  <span style={{ color: 'var(--text-muted)' }}>{t('clusterModal.orPaste')}</span>
                  <div className="flex gap-1">
                    {(
                      [
                        ['win', 'Windows (CMD / PS)'],
                        ['unix', 'macOS / Linux'],
                      ] as const
                    ).map(([k, label]) => (
                      <button
                        key={k}
                        onClick={() => setOsTab(k)}
                        className="relative rounded px-2 py-0.5 font-medium"
                        style={{
                          color: osTab === k ? 'var(--text-primary)' : 'var(--text-muted)',
                        }}
                      >
                        {osTab === k && (
                          <motion.span
                            layoutId="cluster-os-pill"
                            transition={SPRING_SNAPPY}
                            className="pointer-events-none absolute inset-0 rounded"
                            style={{ background: 'var(--bg-surface)' }}
                          />
                        )}
                        <span className="relative z-10">{label}</span>
                      </button>
                    ))}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <pre
                    className="flex-1 overflow-x-auto rounded-lg border px-3 py-2 font-mono-tech text-[11px]"
                    style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-hairline)' }}
                  >
                    {osTab === 'unix' ? joinData.sh_cmd : joinData.ps_cmd}
                  </pre>
                  <MagneticButton
                    onClick={() => copy('cmd', osTab === 'unix' ? joinData.sh_cmd : joinData.ps_cmd)}
                    className="shrink-0 rounded-lg px-3 py-2 text-xs font-semibold"
                    style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
                  >
                    {copied === 'cmd' ? t('clusterModal.copied') : t('clusterModal.copy')}
                  </MagneticButton>
                </div>
                {osTab === 'win' && (
                  <div className="mt-2 flex flex-wrap items-center justify-between gap-2 text-[11px]">
                    <span style={{ color: 'var(--text-muted)' }}>
                      {t('clusterModal.winHint')}
                    </span>
                    {joinData.cmd_download_url && (
                      <a
                        href={joinData.cmd_download_url}
                        download
                        className="inline-flex items-center gap-1 rounded-md border px-2 py-1 text-[11px] font-medium hover:border-[var(--border-strong)]"
                        style={{
                          background: 'var(--bg-surface)',
                          borderColor: 'var(--border-hairline)',
                          color: 'var(--text-primary)',
                        }}
                      >
                        <Download className="h-3 w-3" />
                        <span>{t('clusterModal.downloadCmd')}</span>
                      </a>
                    )}
                  </div>
                )}
              </div>
            </>
          )}
        </div>

        {/* Connected Nodes List */}
        <div className="mt-4">
          <div className="mb-2 text-[11px] font-medium uppercase tracking-wider" style={{ color: 'var(--text-muted)' }}>
            {t('clusterModal.nodesTitle', { count: nodes.length })}
          </div>
          <div className="max-h-48 space-y-1.5 overflow-y-auto">
            {nodes.map((n) => (
              <div
                key={n.id}
                className="flex items-center justify-between rounded-xl border px-3.5 py-2.5 text-xs"
                style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
              >
                <div className="flex items-center gap-2.5">
                  <span className={`led-dot ${n.online ? 'led-running' : 'led-stopped'}`} />
                  <Laptop className="h-3.5 w-3.5 opacity-60" />
                  <div>
                    <div className="font-semibold">
                      {n.name}{' '}
                      <span className="font-mono-tech text-[10px] font-normal uppercase opacity-60">
                        {n.role} · {n.os}/{n.arch}
                      </span>
                    </div>
                    <div className="font-mono-tech text-[10px]" style={{ color: 'var(--text-muted)' }}>
                      {t('clusterModal.nodeMeta', {
                        addr: n.address || 'local',
                        count: n.service_count,
                        ram: formatRAM(n.total_svc_ram_mb),
                      })}
                    </div>
                  </div>
                </div>
                {!n.is_local && (
                  <button
                    onClick={() => unpair(n.id)}
                    className="rounded p-1.5 text-red-400/70 hover:bg-red-500/10 hover:text-red-400"
                    title={t('clusterModal.unpairTooltip')}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>
      </div>
    </ModalShell>
  );
}
