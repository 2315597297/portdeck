import { useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import {
  Cpu,
  Globe,
  Laptop,
  Moon,
  Palette,
  Plus,
  RefreshCw,
  Search,
  Server,
  Sparkles,
  Sun,
} from 'lucide-react';
import { formatRAM } from '../api';
import { useI18n } from '../i18n';
import type { Snapshot } from '../types';
import { Dropdown } from './Dropdown';
import { MagneticButton, SPRING_SNAPPY } from './MotionPrimitives';

interface HeaderProps {
  snapshot: Snapshot | null;
  connected: boolean;
  scanning: boolean;
  theme: 'dark' | 'light';
  selectedNode: string;
  onSelectNode: (nodeId: string) => void;
  onToggleTheme: () => void;
  onScan: () => void;
  onOpenPalette: () => void;
  onOpenAdd: () => void;
  onOpenCluster: () => void;
  onOpenMcp: () => void;
  onOpenThemes: () => void;
  onLocaleChanged: (name: string) => void;
}

export function Header({
  snapshot,
  connected,
  scanning,
  theme,
  selectedNode,
  onSelectNode,
  onToggleTheme,
  onScan,
  onOpenPalette,
  onOpenAdd,
  onOpenCluster,
  onOpenMcp,
  onOpenThemes,
  onLocaleChanged,
}: HeaderProps) {
  const { locale, locales, setLocale, t } = useI18n();
  const [hoveredNode, setHoveredNode] = useState<string | null>(null);
  const stats = snapshot?.stats;
  const nodes = snapshot?.nodes || [];
  const currentLocale = locales.find((l) => l.code === locale) || locales[0];

  const handleLocaleChange = async (code: string) => {
    await setLocale(code);
    const chosen = locales.find((l) => l.code === code);
    if (chosen) onLocaleChanged(chosen.name);
  };

  return (
    <header
      className="sticky top-0 z-30 border-b backdrop-blur-xl"
      style={{
        background: 'var(--bg-glass)',
        borderColor: 'var(--border-hairline)',
      }}
    >
      <div className="mx-auto flex max-w-[1440px] items-center justify-between gap-3 px-5 py-2.5">
        {/* Left: brand monogram and live stats */}
        <div className="flex shrink-0 items-center gap-3.5">
          <div className="flex items-center gap-2.5">
            <motion.div
              whileHover={{ rotate: 6, scale: 1.04 }}
              whileTap={{ scale: 0.94 }}
              transition={SPRING_SNAPPY}
              className="flex h-8 w-8 shrink-0 cursor-default items-center justify-center rounded-lg border"
              style={{
                background: 'var(--bg-surface)',
                borderColor: 'var(--border-strong)',
                boxShadow: 'inset 0 1px 0 var(--border-inner)',
              }}
            >
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                <rect x="2" y="2" width="5" height="5" rx="1.2" fill="currentColor" />
                <rect x="9" y="2" width="5" height="5" rx="1.2" fill="currentColor" opacity="0.45" />
                <rect x="2" y="9" width="5" height="5" rx="1.2" fill="currentColor" opacity="0.45" />
                <circle cx="11.5" cy="11.5" r="2.5" fill="#10b981" />
              </svg>
            </motion.div>
            <div className="flex items-center gap-2 whitespace-nowrap">
              <span className="text-[15px] font-semibold tracking-tight">PortDeck</span>
              <span
                className="font-mono-tech hidden rounded px-1.5 py-0.5 text-[10px] font-medium uppercase sm:inline-block"
                style={{
                  background: 'var(--bg-inset)',
                  color: 'var(--text-muted)',
                  border: '1px solid var(--border-hairline)',
                }}
              >
                v{snapshot?.version || '0.2'}
              </span>
            </div>
          </div>

          <div
            className="hidden h-4 w-px md:block"
            style={{ background: 'var(--border-hairline)' }}
          />

          <div
            className="hidden items-center gap-2.5 whitespace-nowrap text-xs md:flex"
            style={{ color: 'var(--text-secondary)' }}
          >
            <span className="inline-flex items-center gap-1.5 font-mono-tech">
              <span className={`led-dot ${connected ? 'led-running' : 'led-stopped'}`} />
              <span>{t('header.live', { count: stats?.running_services ?? 0 })}</span>
            </span>
            <span
              className="inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 font-mono-tech text-[11px]"
              style={{
                background: 'var(--bg-inset)',
                border: '1px solid var(--border-hairline)',
                color: 'var(--text-primary)',
              }}
              title={t('header.totalRamTooltip')}
            >
              <Cpu className="h-3 w-3 opacity-60" />
              {formatRAM(stats?.total_memory_mb ?? 0)}
            </span>
          </div>
        </div>

        {/* Center: command palette trigger */}
        <MagneticButton
          strength={0.08}
          onClick={onOpenPalette}
          className="ctrl-btn-inset hidden min-w-0 flex-1 max-w-[300px] items-center justify-between gap-2 overflow-hidden rounded-lg px-3 py-1.5 text-xs lg:flex"
        >
          <span className="flex min-w-0 flex-1 items-center gap-2">
            <Search className="h-3.5 w-3.5 shrink-0 opacity-75" />
            <span className="truncate text-left">{t('header.searchPlaceholder')}</span>
          </span>
          <kbd
            className="font-mono-tech shrink-0 whitespace-nowrap rounded px-1.5 py-0.5 text-[10px]"
            style={{
              background: 'var(--bg-surface)',
              border: '1px solid var(--border-hairline)',
              color: 'var(--text-secondary)',
            }}
          >
            Ctrl K
          </kbd>
        </MagneticButton>

        {/* Right: Quick Action Bar */}
        <div className="flex shrink-0 items-center gap-1.5">
          {/* Mobile/Compact Search Icon when center bar hides */}
          <MagneticButton
            onClick={onOpenPalette}
            title={t('header.searchPlaceholder')}
            ariaLabel={t('header.searchPlaceholder')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center justify-center rounded-lg p-1.5 lg:hidden"
          >
            <Search className="h-3.5 w-3.5" />
          </MagneticButton>

          <MagneticButton
            onClick={onScan}
            disabled={scanning}
            title={t('header.scanTooltip')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs font-medium"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${scanning ? 'animate-spin' : ''}`} />
            <span className="hidden xl:inline">{t('header.scan')}</span>
          </MagneticButton>

          <MagneticButton
            onClick={onOpenMcp}
            title={t('header.mcpTooltip')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs font-medium"
          >
            <Sparkles className="h-3.5 w-3.5" />
            <span>{t('header.mcp')}</span>
          </MagneticButton>

          <MagneticButton
            onClick={onOpenCluster}
            title={t('header.clusterTooltip')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-xs font-medium"
          >
            <Server className="h-3.5 w-3.5" />
            <span className="hidden sm:inline">{t('header.cluster')}</span>
            {nodes.length > 1 && (
              <span className="font-mono-tech rounded bg-emerald-500/15 px-1 text-[10px] text-emerald-400">
                {nodes.filter((n) => n.online).length}
              </span>
            )}
          </MagneticButton>

          <Dropdown
            value={locale}
            onChange={handleLocaleChange}
            icon={<Globe className="h-3.5 w-3.5" />}
            triggerLabel={currentLocale?.short || 'EN'}
            title={t('header.languageTooltip')}
            minWidth={154}
            options={locales.map((l) => ({
              value: l.code,
              label: l.name,
              badge: l.source === 'external' ? 'YAML' : l.short,
            }))}
          />

          <MagneticButton
            onClick={onOpenThemes}
            title={t('header.themesTooltip')}
            ariaLabel={t('header.themesTooltip')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center justify-center rounded-lg p-1.5"
          >
            <Palette className="h-3.5 w-3.5" />
          </MagneticButton>

          <MagneticButton
            onClick={onToggleTheme}
            title={theme === 'dark' ? t('header.switchToLight') : t('header.switchToDark')}
            ariaLabel={theme === 'dark' ? t('header.switchToLight') : t('header.switchToDark')}
            className="ctrl-btn-muted inline-flex shrink-0 items-center justify-center rounded-lg p-1.5"
          >
            <AnimatePresence mode="wait" initial={false}>
              <motion.span
                key={theme}
                initial={{ rotate: -45, scale: 0.65, opacity: 0 }}
                animate={{ rotate: 0, scale: 1, opacity: 1 }}
                exit={{ rotate: 45, scale: 0.65, opacity: 0 }}
                transition={{ duration: 0.16 }}
                className="inline-flex"
              >
                {theme === 'dark' ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
              </motion.span>
            </AnimatePresence>
          </MagneticButton>

          <MagneticButton
            strength={0.2}
            onClick={onOpenAdd}
            className="ml-0.5 inline-flex shrink-0 cursor-pointer items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 text-xs font-semibold shadow-sm"
            style={{
              background: 'var(--btn-primary-bg)',
              color: 'var(--btn-primary-text)',
            }}
          >
            <Plus className="h-3.5 w-3.5" />
            <span>{t('header.add')}</span>
          </MagneticButton>
        </div>
      </div>

      {/* Machine switcher rail */}
      {nodes.length > 0 && (
        <div
          className="border-t"
          style={{ borderColor: 'var(--border-hairline)' }}
        >
          <div
            onMouseLeave={() => setHoveredNode(null)}
            className="mx-auto flex max-w-[1440px] items-center gap-1.5 overflow-x-auto px-5 py-2 text-xs"
          >
            <motion.button
              type="button"
              data-active={selectedNode === 'all'}
              whileTap={{ scale: 0.96 }}
              onMouseEnter={() => setHoveredNode('all')}
              onClick={() => onSelectNode('all')}
              className="rail-tab relative inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md px-2.5 py-1 font-medium"
            >
              {hoveredNode === 'all' && selectedNode !== 'all' && (
                <motion.span
                  layoutId="node-hover-pill"
                  transition={SPRING_SNAPPY}
                  className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-md"
                />
              )}
              {selectedNode === 'all' && (
                <motion.span
                  layoutId="node-active-pill"
                  transition={SPRING_SNAPPY}
                  className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-md"
                />
              )}
              <span className="relative z-10">{t('header.allMachines')}</span>
              <span className="relative z-10 font-mono-tech text-[10px] opacity-70">{nodes.length}</span>
            </motion.button>

            {nodes.map((node) => {
              const active = selectedNode === node.id;
              const isHover = hoveredNode === node.id;
              return (
                <motion.button
                  key={node.id}
                  type="button"
                  data-active={active}
                  whileTap={{ scale: 0.96 }}
                  onMouseEnter={() => setHoveredNode(node.id)}
                  onClick={() => onSelectNode(node.id)}
                  className="rail-tab relative inline-flex shrink-0 items-center gap-2 whitespace-nowrap rounded-md px-2.5 py-1 font-medium"
                >
                  {isHover && !active && (
                    <motion.span
                      layoutId="node-hover-pill"
                      transition={SPRING_SNAPPY}
                      className="rail-tab-hover-bg pointer-events-none absolute inset-0 rounded-md"
                    />
                  )}
                  {active && (
                    <motion.span
                      layoutId="node-active-pill"
                      transition={SPRING_SNAPPY}
                      className="rail-tab-active-bg pointer-events-none absolute inset-0 rounded-md"
                    />
                  )}
                  <span className={`relative z-10 led-dot ${node.online ? 'led-running' : 'led-stopped'}`} />
                  <Laptop className="relative z-10 h-3 w-3 opacity-60" />
                  <span className="relative z-10">{node.name}</span>
                  <span className="relative z-10 font-mono-tech text-[10px] uppercase opacity-55">
                    {node.os}
                  </span>
                  <span className="relative z-10 font-mono-tech text-[10px] opacity-65">
                    {formatRAM(node.total_svc_ram_mb)}
                  </span>
                </motion.button>
              );
            })}
          </div>
        </div>
      )}
    </header>
  );
}
