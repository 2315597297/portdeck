import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { load as loadYaml } from 'js-yaml';
import enRaw from './locales/en.yaml?raw';
import zhRaw from './locales/zh-CN.yaml?raw';

export interface LocaleOption {
  code: string;
  name: string;
  short: string;
  source: 'builtin' | 'external';
}

type Dict = Record<string, unknown>;

function parseYamlDict(raw: string): Dict {
  try {
    const parsed = loadYaml(raw);
    if (parsed && typeof parsed === 'object') {
      return parsed as Dict;
    }
  } catch {
    // ignore malformed external yaml
  }
  return {};
}

const BUILTIN_DICTS: Record<string, Dict> = {
  en: parseYamlDict(enRaw),
  'zh-CN': parseYamlDict(zhRaw),
};

const BUILTIN_OPTIONS: LocaleOption[] = [
  { code: 'zh-CN', name: '简体中文', short: '中文', source: 'builtin' },
  { code: 'en', name: 'English', short: 'EN', source: 'builtin' },
];

function lookup(dict: Dict, path: string): string | undefined {
  const parts = path.split('.');
  let cur: unknown = dict;
  for (const p of parts) {
    if (!cur || typeof cur !== 'object') return undefined;
    cur = (cur as Record<string, unknown>)[p];
  }
  return typeof cur === 'string' ? cur : undefined;
}

function interpolate(str: string, vars?: Record<string, string | number>): string {
  if (!vars) return str;
  return str.replace(/\{(\w+)\}/g, (_, k) => (vars[k] !== undefined ? String(vars[k]) : `{${k}}`));
}

interface I18nContextValue {
  locale: string;
  locales: LocaleOption[];
  setLocale: (code: string) => Promise<void>;
  t: (key: string, vars?: Record<string, string | number>) => string;
}

const I18nContext = createContext<I18nContextValue>({
  locale: 'en',
  locales: BUILTIN_OPTIONS,
  setLocale: async () => {},
  t: (k) => k,
});

function detectInitialLocale(): string {
  const saved = localStorage.getItem('portdeck-locale');
  if (saved) return saved;
  const nav = (navigator.language || '').toLowerCase();
  return nav.startsWith('zh') ? 'zh-CN' : 'en';
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<string>(detectInitialLocale);
  const [dicts, setDicts] = useState<Record<string, Dict>>(BUILTIN_DICTS);
  const [locales, setLocales] = useState<LocaleOption[]>(BUILTIN_OPTIONS);

  // Discover any external ~/.portdeck/locales/*.yaml packs at runtime
  useEffect(() => {
    fetch('/api/v1/locales')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (!data?.external || !Array.isArray(data.external)) return;
        const extras: LocaleOption[] = data.external
          .filter((item: { code?: string }) => item.code && !BUILTIN_DICTS[item.code])
          .map((item: { code: string; name?: string }) => ({
            code: item.code,
            name: item.name || item.code,
            short: item.code.toUpperCase().slice(0, 4),
            source: 'external' as const,
          }));
        if (extras.length > 0) {
          setLocales([...BUILTIN_OPTIONS, ...extras]);
        }
      })
      .catch(() => {});
  }, []);

  const loadExternalIfNeeded = useCallback(
    async (code: string) => {
      if (dicts[code]) return;
      try {
        const res = await fetch(`/api/v1/locales/${encodeURIComponent(code)}`);
        if (!res.ok) return;
        const raw = await res.text();
        const parsed = parseYamlDict(raw);
        setDicts((prev) => ({ ...prev, [code]: parsed }));
      } catch {
        // fallback to english
      }
    },
    [dicts]
  );

  // If saved locale is external, load it on boot
  useEffect(() => {
    if (!dicts[locale]) {
      loadExternalIfNeeded(locale);
    }
  }, [locale, dicts, loadExternalIfNeeded]);

  const setLocale = useCallback(
    async (code: string) => {
      await loadExternalIfNeeded(code);
      setLocaleState(code);
      localStorage.setItem('portdeck-locale', code);
      document.documentElement.lang = code;
    },
    [loadExternalIfNeeded]
  );

  const t = useCallback(
    (key: string, vars?: Record<string, string | number>) => {
      const cur = dicts[locale];
      const hit = (cur && lookup(cur, key)) || lookup(BUILTIN_DICTS.en, key) || key;
      return interpolate(hit, vars);
    },
    [dicts, locale]
  );

  const value = useMemo(() => ({ locale, locales, setLocale, t }), [locale, locales, setLocale, t]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  return useContext(I18nContext);
}
