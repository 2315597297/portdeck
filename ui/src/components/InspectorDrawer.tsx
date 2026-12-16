import { useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { AppWindow, ArrowLeft, ArrowUpRight, Eye, EyeOff, Power, Sparkles } from 'lucide-react';
import { api, computeAttributedRAM, formatRAM, resolveOpenUrl, sanitizeHref } from '../api';
import { COVER_PRESETS, buildIconHeroBackdrop, resolveCoverPreset } from '../covers';
import { useI18n } from '../i18n';
import type { AutoGroupReason, DeckGroup, Service } from '../types';
import { MagneticButton, SPRING_SNAPPY, SPRING_VISCOUS } from './MotionPrimitives';
import { CustomizeTab, type CustomizeFormState } from './inspector/CustomizeTab';
import { DrawerHeroBanner } from './inspector/DrawerHeroBanner';
import { OverviewTab } from './inspector/OverviewTab';
import { PortsTab } from './inspector/PortsTab';

interface InspectorDrawerProps {
  service: Service | null;
  siblings?: Service[];
  stackTitle?: string;
  mergeReason?: AutoGroupReason;
  groups: DeckGroup[];
  localNodeId?: string;
  onSelectService?: (id: string) => void;
  onClose: () => void;
  onRefresh: () => void;
  onToast: (msg: string) => void;
}

const EMPTY_FORM: CustomizeFormState = {
  name: '',
  collection: '',
  newCollectionName: '',
  group: '',
  targetUrl: '',
  project: '',
  session: '',
  jumpUrl: '',
  defaultPath: '',
  coverUrl: '',
  coverPreset: '',
  cwd: '',
  note: '',
};

export function InspectorDrawer({
  service,
  siblings,
  stackTitle,
  mergeReason,
  groups,
  localNodeId,
  onSelectService,
  onClose,
  onRefresh,
  onToast,
}: InspectorDrawerProps) {
  const { t } = useI18n();
  const isStack = Boolean(siblings && siblings.length > 1);
  const [tab, setTab] = useState<'ports' | 'overview' | 'customize'>('overview');
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [agent, setAgent] = useState('');
  const [form, setForm] = useState<CustomizeFormState>(EMPTY_FORM);

  const lastOpenedStackKeyRef = useRef<string | null>(null);

  useEffect(() => {
    if (!service) {
      lastOpenedStackKeyRef.current = null;
      return;
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [service, onClose]);

  // Default to the vertical Port Roster when opening a merged multi-port card.
  useEffect(() => {
    if (!service) return;
    const curStackKey = isStack ? stackTitle || service.group || service.auto_group || service.name : service.id;
    if (lastOpenedStackKeyRef.current !== curStackKey) {
      lastOpenedStackKeyRef.current = curStackKey;
      setTab(isStack ? 'ports' : 'overview');
    } else if (!isStack && tab === 'ports') {
      setTab('overview');
    }
  }, [service?.id, isStack, stackTitle]);

  useEffect(() => {
    if (!service) return;
    setAgent(service.agent || '');
    setForm({
      name: service.name || '',
      collection: service.collection || '',
      newCollectionName: '',
      group: service.group || '',
      targetUrl: service.target_url || '',
      project: service.project || '',
      session: service.session || '',
      jumpUrl: service.jump_url || '',
      defaultPath: service.default_path || '',
      coverUrl: service.cover_url || '',
      coverPreset: service.cover_preset || '',
      cwd: service.cwd || '',
      note: service.note || '',
    });
  }, [service?.id, service?.collection]);

  const updateFormField = <K extends keyof CustomizeFormState>(field: K, value: CustomizeFormState[K]) => {
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  const copyText = (key: string, val: string) => {
    navigator.clipboard.writeText(val);
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(null), 1500);
  };

  const runActionOn = async (target: Service, action: 'stop' | 'kill' | 'open_folder' | 'focus_app') => {
    try {
      await api.serviceAction(target.id, action);
      if (action === 'focus_app') {
        onToast(t('toasts.appFocused', { name: target.auto_group || target.name }));
      } else {
        onToast(t('toasts.actionExecuted', { name: `${target.name} :${target.port}`, action }));
        onRefresh();
      }
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Action failed');
    }
  };

  const handleSave = async () => {
    if (!service) return;
    setSaving(true);
    try {
      const effectiveCollection = form.newCollectionName.trim() || form.collection;
      const payload: Record<string, unknown> = {
        name: form.name,
        collection: effectiveCollection,
        group: form.group,
        target_url: form.targetUrl.trim(),
        project: form.project,
        session: form.session,
        agent,
        jump_url: form.jumpUrl,
        default_path: form.defaultPath,
        cover_url: form.coverUrl,
        cover_preset: form.coverPreset,
        cwd: form.cwd,
        note: form.note,
      };
      await api.patchService(service.id, payload);
      if (isStack && siblings && effectiveCollection !== (service.collection || '')) {
        await api.saveDeckLayout({
          assignments: [{ service_ids: siblings.map((m) => m.id), collection: effectiveCollection }],
        });
      }
      updateFormField('newCollectionName', '');
      onToast(t('toasts.saved'));
      onRefresh();
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const handleCoverFile = async (file: File) => {
    if (!service) return;
    const reader = new FileReader();
    reader.onload = async () => {
      try {
        const res = await api.uploadCover(String(reader.result), file.name);
        updateFormField('coverUrl', res.url);
        if (isStack && siblings) {
          await api.batchOrganize(siblings.map((m) => ({ target: m.id, cover_url: res.url })));
        } else {
          await api.patchService(service.id, { cover_url: res.url });
        }
        onToast(t('toasts.coverUpdated'));
        onRefresh();
      } catch (e) {
        onToast(e instanceof Error ? e.message : 'Cover upload failed');
      }
    };
    reader.readAsDataURL(file);
  };

  const handleDelete = async () => {
    if (!service) return;
    try {
      await api.deleteService(service.id);
      onToast(t('toasts.removed', { name: service.name }));
      onRefresh();
      onClose();
    } catch (e) {
      onToast(e instanceof Error ? e.message : 'Delete failed');
    }
  };

  const isRunning = service ? service.status === 'running' || service.status === 'starting' : false;
  const preset = service ? resolveCoverPreset(service) : COVER_PRESETS[0];
  const effectiveIcon = siblings?.find((s) => s.icon_url)?.icon_url || service?.icon_url || '';
  const effectiveAccent = siblings?.find((s) => s.accent_color)?.accent_color || service?.accent_color || '';
  const iconHero = buildIconHeroBackdrop(effectiveAccent);

  const stackRAM = (() => {
    const list = siblings && siblings.length > 0 ? siblings : service ? [service] : [];
    return computeAttributedRAM(list).mb;
  })();

  const mergeRuleText = (() => {
    switch (mergeReason) {
      case 'custom':
        return t('mergeRule.custom');
      case 'same_app':
        return t('mergeRule.same_app');
      case 'same_project':
        return t('mergeRule.same_project');
      default:
        return t('mergeRule.same_process');
    }
  })();

  return (
    <AnimatePresence>
      {service && (
        <motion.div
          key="inspector-dialog"
          role="dialog"
          aria-modal="true"
          aria-label={service.name}
          exit={{ pointerEvents: 'none' }}
          className="fixed inset-0 z-50 flex justify-end"
        >
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0, pointerEvents: 'none' }}
            transition={{ duration: 0.16, ease: 'easeOut' }}
            className="fixed inset-0 bg-black/55 backdrop-blur-[3px]"
            onClick={onClose}
          />

          <motion.aside
            initial={{ x: '100%', opacity: 0.85 }}
            animate={{ x: 0, opacity: 1, transition: SPRING_VISCOUS }}
            exit={{ x: '100%', opacity: 0.85, transition: { duration: 0.18, ease: [0.32, 0.72, 0, 1] } }}
            className={`relative z-10 flex h-full w-full flex-col border-l ${
              isStack ? 'max-w-[650px]' : 'max-w-[520px]'
            }`}
            style={{
              background: 'var(--bg-elevated)',
              borderColor: 'var(--border-strong)',
              boxShadow: 'var(--shadow-elevated)',
            }}
          >
            <DrawerHeroBanner
              coverUrl={form.coverUrl}
              effectiveIcon={effectiveIcon}
              iconHero={iconHero}
              preset={preset}
              title={tab === 'ports' && isStack ? stackTitle || service.name : service.name}
              subtitle={
                tab === 'ports' && isStack
                  ? `${service.node_name} · ${formatRAM(stackRAM)} · ${t('drawer.mergeBasis', { rule: mergeRuleText })}`
                  : `${service.node_name} · ${service.port_role || service.process_name || service.mode}`
              }
              isRunning={isRunning}
              status={service.status}
              portBadge={
                tab === 'ports' && isStack ? t('card.portsCount', { count: siblings!.length }) : `:${service.port}`
              }
              closeAria={t('drawer.closeAria')}
              onClose={onClose}
            />

            {/* Segmented tabs */}
            <div
              className="flex items-center justify-between gap-2 border-b px-5 py-2 text-xs"
              style={{ borderColor: 'var(--border-hairline)', background: 'var(--bg-inset)' }}
            >
              <div className="flex items-center gap-1">
                {(
                  [
                    ...(isStack ? ([['ports', t('drawer.tabPorts', { count: siblings!.length })]] as const) : []),
                    ['overview', t('drawer.tabOverview')],
                    ['customize', t('drawer.tabCustomize')],
                  ] as const
                ).map(([key, label]) => (
                  <button
                    key={key}
                    onClick={() => setTab(key)}
                    className="relative cursor-pointer rounded-md px-2.5 py-1.5 font-medium transition-colors"
                    style={{
                      color: tab === key ? 'var(--text-primary)' : 'var(--text-muted)',
                    }}
                  >
                    {tab === key && (
                      <motion.span
                        layoutId="drawer-tab-pill"
                        transition={SPRING_SNAPPY}
                        className="pointer-events-none absolute inset-0 rounded-md border"
                        style={{
                          background: 'var(--bg-surface)',
                          borderColor: 'var(--border-strong)',
                        }}
                      />
                    )}
                    <span className="relative z-10">{label}</span>
                  </button>
                ))}
              </div>

              {isStack && tab !== 'ports' && (
                <button
                  onClick={() => setTab('ports')}
                  className="inline-flex cursor-pointer items-center gap-1 rounded-md px-2 py-1 text-[11px] font-medium transition-colors hover:bg-white/5"
                  style={{ color: 'var(--text-secondary)' }}
                >
                  <ArrowLeft className="h-3 w-3" />
                  <span>{t('drawer.backToRoster', { count: siblings!.length })}</span>
                </button>
              )}
            </div>

            {/* Action bar for single-port inspection */}
            {tab !== 'ports' && (
              <div
                className="flex flex-wrap items-center justify-between gap-2 border-b px-5 py-2.5"
                style={{ borderColor: 'var(--border-hairline)' }}
              >
                <div className="flex flex-wrap items-center gap-1.5">
                  {service.launch_kind === 'desktop_app' && (!localNodeId || service.node_id === localNodeId) && (
                    <MagneticButton
                      onClick={() => runActionOn(service, 'focus_app')}
                      className="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold"
                      style={{
                        background: 'var(--btn-primary-bg)',
                        color: 'var(--btn-primary-text)',
                      }}
                    >
                      <AppWindow className="h-3.5 w-3.5" />
                      <span>{t('drawer.focusApp')}</span>
                    </MagneticButton>
                  )}

                  {(service.has_web_ui ||
                    service.launch_kind === 'web' ||
                    service.mode === 'bookmark' ||
                    service.mode === 'managed' ||
                    service.mode === 'registered' ||
                    Boolean(service.target_url) ||
                    service.is_http) && (
                    <MagneticButton
                      href={resolveOpenUrl(service, localNodeId)}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-semibold"
                      style={
                        service.launch_kind === 'desktop_app'
                          ? {
                              background: 'var(--bg-inset)',
                              borderColor: 'var(--border-hairline)',
                              color: 'var(--text-primary)',
                            }
                          : {
                              background: 'var(--btn-primary-bg)',
                              borderColor: 'transparent',
                              color: 'var(--btn-primary-text)',
                            }
                      }
                    >
                      <span>{t('drawer.open')}</span>
                      <ArrowUpRight className="h-3.5 w-3.5" />
                    </MagneticButton>
                  )}

                  {isRunning && Boolean(service.pid) && (
                    <MagneticButton
                      onClick={() => runActionOn(service, 'stop')}
                      title={t('card.stopTooltip')}
                      className="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs hover:border-red-500/40 hover:text-red-400"
                      style={{
                        background: 'var(--bg-inset)',
                        borderColor: 'var(--border-hairline)',
                        color: 'var(--text-secondary)',
                      }}
                    >
                      <Power className="h-3.5 w-3.5" />
                      {t('drawer.stop')}
                    </MagneticButton>
                  )}

                  <MagneticButton
                    onClick={async () => {
                      await api.patchService(service.id, { hidden: !service.hidden });
                      onToast(t('toasts.saved'));
                      onRefresh();
                      if (!service.hidden) onClose();
                    }}
                    className="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs hover:border-[var(--border-strong)]"
                    style={{
                      background: 'var(--bg-inset)',
                      borderColor: 'var(--border-hairline)',
                      color: 'var(--text-secondary)',
                    }}
                  >
                    {service.hidden ? <Eye className="h-3.5 w-3.5" /> : <EyeOff className="h-3.5 w-3.5" />}
                    {service.hidden ? t('drawer.showOnDeck') : t('drawer.hideFromDeck')}
                  </MagneticButton>
                </div>

                {service.jump_url && sanitizeHref(service.jump_url, true) !== '#' && (
                  <MagneticButton
                    href={sanitizeHref(service.jump_url, true)}
                    className="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs font-medium"
                    style={{
                      background: 'rgba(249,115,22,.1)',
                      borderColor: 'rgba(249,115,22,.28)',
                      color: 'var(--accent-signal)',
                    }}
                  >
                    <Sparkles className="h-3.5 w-3.5" />
                    <span>{t('drawer.returnTo', { agent: service.agent || 'IDE' })}</span>
                  </MagneticButton>
                )}
              </div>
            )}

            <div className="flex-1 overflow-y-auto p-5">
              <AnimatePresence mode="wait">
                {tab === 'ports' && isStack && siblings && (
                  <PortsTab
                    key="ports"
                    service={service}
                    siblings={siblings}
                    stackTitle={stackTitle}
                    mergeReason={mergeReason}
                    mergeRuleText={mergeRuleText}
                    stackRAM={stackRAM}
                    localNodeId={localNodeId}
                    copiedKey={copiedKey}
                    onSelectService={onSelectService}
                    onSwitchTab={setTab}
                    onCopy={copyText}
                    onAction={runActionOn}
                    onRefresh={onRefresh}
                    onToast={onToast}
                  />
                )}

                {tab === 'overview' && (
                  <OverviewTab
                    key="overview"
                    service={service}
                    localNodeId={localNodeId}
                    copiedKey={copiedKey}
                    onCopy={copyText}
                    onOpenFolder={() => runActionOn(service, 'open_folder')}
                  />
                )}

                {tab === 'customize' && (
                  <CustomizeTab
                    key="customize"
                    form={form}
                    effectiveIcon={effectiveIcon}
                    groups={groups}
                    saving={saving}
                    onChange={updateFormField}
                    onCoverFile={handleCoverFile}
                    onSave={handleSave}
                    onDelete={handleDelete}
                  />
                )}
              </AnimatePresence>
            </div>
          </motion.aside>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
