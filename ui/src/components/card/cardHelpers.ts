import type React from 'react';
import { computeAttributedRAM, formatRAM, resolveOpenUrl, type AttributedRAM } from '../../api';
import { buildIconHeroBackdrop, coverWatermark, resolveCoverPreset, type CoverPreset } from '../../covers';
import type { Service } from '../../types';

export interface ServiceCardProps {
  cardKey?: string;
  service: Service;
  members?: Service[];
  stackTitle?: string;
  localNodeId?: string;
  viewMode: 'grid' | 'list';
  showNodeBadge: boolean;
  isDragSource?: boolean;
  isMergeTarget?: boolean;
  mergeTargetLabel?: string;
  onStartDrag?: (cardKey: string, e: React.PointerEvent<HTMLDivElement>) => void;
  onInspect: (svc: Service) => void;
  onAction: (svc: Service, action: 'stop' | 'kill' | 'focus_app') => void;
  onTogglePin: (svc: Service) => void;
  onToast?: (msg: string) => void;
}

export interface MemoryTone {
  color: string;
  bg: string;
  border: string;
}

export interface CardDerivedModel {
  isStack: boolean;
  stackMembers: Service[];
  ramInfo: AttributedRAM;
  totalRAM: number;
  ramTooltip: string;
  ramPrefix: string;
  memTone: MemoryTone;
  preset: CoverPreset;
  watermark: string;
  desktopMember?: Service;
  effectiveKind: 'web' | 'desktop_app' | 'copy';
  openUrl: string;
  copyTargetAddr: string;
  isRunning: boolean;
  isPureLink: boolean;
  displayName: string;
  effectiveCoverUrl?: string;
  effectiveIconUrl?: string;
  iconHero: ReturnType<typeof buildIconHeroBackdrop>;
  statusLabel: string;
  modeLabel: string;
}

export function getMemoryTone(mb: number): MemoryTone {
  if (mb >= 900) {
    return {
      color: '#f87171',
      bg: 'rgba(239, 68, 68, 0.10)',
      border: 'rgba(239, 68, 68, 0.25)',
    };
  }
  if (mb >= 350) {
    return {
      color: '#fbbf24',
      bg: 'rgba(245, 158, 11, 0.10)',
      border: 'rgba(245, 158, 11, 0.24)',
    };
  }
  return {
    color: 'var(--text-secondary)',
    bg: 'var(--bg-inset)',
    border: 'var(--border-hairline)',
  };
}

export function ledClass(status: Service['status']): string {
  switch (status) {
    case 'running':
      return 'led-running';
    case 'sleeping':
    case 'starting':
      return 'led-sleeping';
    case 'error':
      return 'led-error';
    default:
      return 'led-stopped';
  }
}

export function deriveCardModel(
  service: Service,
  members: Service[] | undefined,
  stackTitle: string | undefined,
  localNodeId: string | undefined,
  t: (key: string, params?: Record<string, string | number>) => string
): CardDerivedModel {
  const isStack = Boolean(members && members.length > 1);
  const stackMembers = members && members.length > 0 ? members : [service];

  const ramInfo = computeAttributedRAM(stackMembers);
  const totalRAM = ramInfo.mb;
  const ramTooltip = ramInfo.isSharedPartial
    ? t('card.ramSharedTooltip', {
        host: formatRAM(ramInfo.sharedHostMB),
        ports: ramInfo.maxSharedPorts,
        share: formatRAM(totalRAM),
      })
    : t('card.ramTooltip', { count: ramInfo.processCount || service.process_count || 1 });
  const ramPrefix = ramInfo.isSharedPartial && !isStack ? '~' : '';

  const preset = resolveCoverPreset(service);
  const watermark = coverWatermark(service);
  const memTone = getMemoryTone(totalRAM);

  const isLocalService = !localNodeId || !service.node_id || service.node_id === localNodeId;
  const desktopMember = isLocalService
    ? stackMembers.find((m) => m.launch_kind === 'desktop_app')
    : undefined;
  const webMember =
    stackMembers.find(
      (m) =>
        m.launch_kind === 'web' ||
        m.has_web_ui ||
        m.mode === 'bookmark' ||
        m.mode === 'managed' ||
        m.mode === 'registered' ||
        Boolean(m.target_url)
    ) || service;

  // Direct primary action without proxying or process interception:
  // 1. Bookmark / web server -> direct external link
  // 2. Local desktop GUI app -> bring app window to front
  // 3. Raw TCP daemon -> copy listening address
  const effectiveKind: 'web' | 'desktop_app' | 'copy' = (() => {
    if (
      service.mode === 'bookmark' ||
      Boolean(service.target_url) ||
      service.mode === 'managed' ||
      service.mode === 'registered'
    ) {
      return 'web';
    }
    if (desktopMember) return 'desktop_app';
    if (webMember.launch_kind === 'web' || webMember.has_web_ui) return 'web';
    return 'copy';
  })();

  const openUrl = resolveOpenUrl(webMember, localNodeId);
  const directHostPort = (() => {
    if (service.direct_url) {
      return service.direct_url.replace(/^https?:\/\//i, '').replace(/\/$/, '');
    }
    const bind =
      service.bind_addr && service.bind_addr !== '0.0.0.0' && service.bind_addr !== '::'
        ? service.bind_addr
        : '127.0.0.1';
    return `${bind}:${service.port}`;
  })();
  const copyTargetAddr =
    service.launch_kind === 'api' || service.is_http
      ? service.direct_url || `http://${directHostPort}`
      : directHostPort;

  const isRunning = stackMembers.some((m) => m.status === 'running' || m.status === 'starting');
  const isPureLink = service.mode === 'bookmark' && !service.port;
  const displayName = isStack
    ? stackTitle || service.group || service.auto_group || service.name
    : service.name;
  const effectiveCoverUrl = stackMembers.find((m) => m.cover_url)?.cover_url || service.cover_url;
  const effectiveIconUrl = stackMembers.find((m) => m.icon_url)?.icon_url || service.icon_url;
  const effectiveAccent = stackMembers.find((m) => m.accent_color)?.accent_color || service.accent_color;
  const iconHero = buildIconHeroBackdrop(effectiveAccent);

  const statusLabel = (() => {
    if (isPureLink) return t('card.modeBookmark');
    if (isRunning) return t('card.statusLive');
    switch (service.status) {
      case 'starting':
        return t('card.statusStarting');
      case 'error':
        return t('card.statusError');
      default:
        return t('card.statusStopped');
    }
  })();

  const modeLabel = (() => {
    switch (service.mode) {
      case 'bookmark':
        return t('card.modeBookmark');
      case 'managed':
        return t('card.modeManaged');
      case 'registered':
        return t('card.modeRegistered');
      default:
        return t('card.modeDiscovered');
    }
  })();

  return {
    isStack,
    stackMembers,
    ramInfo,
    totalRAM,
    ramTooltip,
    ramPrefix,
    memTone,
    preset,
    watermark,
    desktopMember,
    effectiveKind,
    openUrl,
    copyTargetAddr,
    isRunning,
    isPureLink,
    displayName,
    effectiveCoverUrl,
    effectiveIconUrl,
    iconHero,
    statusLabel,
    modeLabel,
  };
}
