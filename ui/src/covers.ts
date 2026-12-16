import type { Service } from './types';

export interface CoverPreset {
  id: string;
  label: string;
  bg: string;
  gridColor: string;
  glow: string;
  watermarkColor: string;
}

// Neutral & refined industrial palettes — zero muddy olive or loud neon blue
export const COVER_PRESETS: CoverPreset[] = [
  {
    id: 'obsidian-grid',
    label: 'Obsidian Charcoal',
    bg: 'linear-gradient(135deg, #111114 0%, #1b1b20 55%, #0e0e11 100%)',
    gridColor: 'rgba(255,255,255,0.055)',
    glow: 'radial-gradient(circle at 80% 28%, rgba(244,244,245,0.14), transparent 58%)',
    watermarkColor: 'rgba(244,244,245,0.07)',
  },
  {
    id: 'braun-signal',
    label: 'Braun Signal',
    bg: 'linear-gradient(135deg, #141110 0%, #241914 58%, #100e0d 100%)',
    gridColor: 'rgba(251,146,60,0.075)',
    glow: 'radial-gradient(circle at 80% 24%, rgba(249,115,22,0.24), transparent 58%)',
    watermarkColor: 'rgba(253,186,116,0.085)',
  },
  {
    id: 'emerald-circuit',
    label: 'Emerald Signal',
    bg: 'linear-gradient(135deg, #0d1412 0%, #13251f 55%, #0c1110 100%)',
    gridColor: 'rgba(52,211,153,0.075)',
    glow: 'radial-gradient(circle at 80% 24%, rgba(16,185,129,0.24), transparent 58%)',
    watermarkColor: 'rgba(110,231,183,0.08)',
  },
  {
    id: 'cobalt-mesh',
    label: 'Studio Graphite',
    bg: 'linear-gradient(135deg, #101318 0%, #1a212c 58%, #0d1014 100%)',
    gridColor: 'rgba(148,163,184,0.07)',
    glow: 'radial-gradient(circle at 80% 24%, rgba(56,189,248,0.2), transparent 58%)',
    watermarkColor: 'rgba(186,230,253,0.08)',
  },
  {
    id: 'amber-atelier',
    label: 'Champagne Gold',
    bg: 'linear-gradient(135deg, #141310 0%, #242017 58%, #100f0d 100%)',
    gridColor: 'rgba(251,191,36,0.07)',
    glow: 'radial-gradient(circle at 80% 24%, rgba(234,179,8,0.22), transparent 58%)',
    watermarkColor: 'rgba(253,230,138,0.08)',
  },
  {
    id: 'monolith-slate',
    label: 'Brushed Silver',
    bg: 'linear-gradient(135deg, #141417 0%, #222227 58%, #101012 100%)',
    gridColor: 'rgba(228,228,231,0.065)',
    glow: 'radial-gradient(circle at 78% 22%, rgba(228,228,231,0.16), transparent 58%)',
    watermarkColor: 'rgba(228,228,231,0.08)',
  },
];

export function resolveCoverPreset(svc: Service): CoverPreset {
  if (svc.cover_preset) {
    const exact = COVER_PRESETS.find((p) => p.id === svc.cover_preset);
    if (exact) return exact;
  }
  const blob = `${svc.app_kind || ''} ${svc.framework || ''} ${svc.name}`.toLowerCase();
  if (blob.includes('node') || blob.includes('proxy') || blob.includes('postgres')) {
    return COVER_PRESETS[2];
  }
  if (blob.includes('vite') || blob.includes('react') || blob.includes('next') || blob.includes('go')) {
    return COVER_PRESETS[3];
  }
  if (blob.includes('python') || blob.includes('rust') || blob.includes('studio')) {
    return COVER_PRESETS[1];
  }
  let hash = 0;
  for (let i = 0; i < svc.name.length; i++) hash = (hash * 31 + svc.name.charCodeAt(i)) | 0;
  return COVER_PRESETS[Math.abs(hash) % COVER_PRESETS.length];
}

/**
 * Computes a brand-colored obsidian studio backdrop directly from an app icon's extracted hex color,
 * so discovered apps get a cohesive hero card automatically.
 */
export function buildIconHeroBackdrop(accentHex?: string): { bg: string; glow: string; ring: string } {
  const clean = (accentHex || '').trim();
  const validHex = /^#[0-9a-fA-F]{6}$/.test(clean) ? clean : '#a1a1aa';
  const r = parseInt(validHex.slice(1, 3), 16);
  const g = parseInt(validHex.slice(3, 5), 16);
  const b = parseInt(validHex.slice(5, 7), 16);
  return {
    bg: `linear-gradient(135deg, #0d0d10 0%, rgba(${r}, ${g}, ${b}, 0.16) 56%, #0b0b0e 100%)`,
    glow: `radial-gradient(circle at 68% 48%, rgba(${r}, ${g}, ${b}, 0.36), rgba(${r}, ${g}, ${b}, 0.08) 46%, transparent 72%)`,
    ring: `rgba(${r}, ${g}, ${b}, 0.34)`,
  };
}

export function coverWatermark(svc: Service): string {
  if (svc.framework) return svc.framework.toUpperCase().slice(0, 10);
  if (svc.app_kind) return svc.app_kind.toUpperCase().slice(0, 10);
  const proc = (svc.process_name || svc.name || '').replace(/\.exe$/i, '').trim();
  if (proc) return proc.toUpperCase().slice(0, 9);
  return 'TCP';
}
