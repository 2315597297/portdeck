import type { Service } from '../../types';

export function decodeHtmlEntities(str: string): string {
  return str
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;|&apos;/gi, "'")
    .replace(/&mdash;/gi, '—')
    .replace(/&ndash;/gi, '–')
    .replace(/&nbsp;/gi, ' ');
}

export function parsePortIdentity(sib: Service, stackTitle?: string) {
  const rawTitle = sib.page_title ? decodeHtmlEntities(sib.page_title).trim() : '';
  const rawDesc = sib.page_description ? decodeHtmlEntities(sib.page_description).trim() : '';
  const rawRole = sib.port_role ? decodeHtmlEntities(sib.port_role).trim() : '';

  const nameIsDistinct =
    Boolean(sib.name?.trim()) &&
    (!stackTitle || sib.name.trim().toLowerCase() !== stackTitle.trim().toLowerCase()) &&
    !/^port\s+\d+$/i.test(sib.name.trim());

  let headline = nameIsDistinct ? sib.name.trim() : '';
  let tagline = '';

  if (rawTitle) {
    // Pattern 1: "ShortBrand — Long Description..." or "ShortBrand - Long Description..."
    const dashMatch = rawTitle.match(/^(.{2,34}?)\s+[—–-]\s+(.+)$/);
    // Pattern 2: "Long Description... | ShortBrand"
    const pipeParts = rawTitle
      .split(/\s+\|\s+/)
      .map((p) => p.trim())
      .filter(Boolean);
    if (pipeParts.length >= 2 && pipeParts[pipeParts.length - 1].length <= 28) {
      const brand = pipeParts[pipeParts.length - 1];
      const rest = pipeParts.slice(0, -1).join(' · ');
      if (!headline) headline = brand;
      tagline = rest;
    } else if (dashMatch) {
      if (!headline) headline = dashMatch[1].trim();
      tagline = dashMatch[2].trim();
    } else {
      if (!headline) headline = rawTitle;
    }
  }

  if (!headline) {
    headline = rawRole.replace(/^Web UI\s*·\s*/i, '') || sib.name || `:${sib.port}`;
  }

  const description = rawDesc || tagline || (rawRole && rawRole !== headline ? rawRole : '');
  const subTagline = rawDesc && tagline && tagline !== rawDesc ? tagline : '';

  return { headline, subTagline, description };
}
