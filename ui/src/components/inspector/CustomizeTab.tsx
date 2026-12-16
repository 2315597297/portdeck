import { motion } from 'motion/react';
import { ImagePlus, Trash2 } from 'lucide-react';
import { COVER_PRESETS } from '../../covers';
import { useI18n } from '../../i18n';
import type { DeckGroup } from '../../types';
import { MagneticButton, SPRING_SNAPPY } from '../MotionPrimitives';

export interface CustomizeFormState {
  name: string;
  collection: string;
  newCollectionName: string;
  group: string;
  targetUrl: string;
  project: string;
  session: string;
  jumpUrl: string;
  defaultPath: string;
  coverUrl: string;
  coverPreset: string;
  cwd: string;
  note: string;
}

interface CustomizeTabProps {
  form: CustomizeFormState;
  effectiveIcon: string;
  groups: DeckGroup[];
  saving: boolean;
  onChange: <K extends keyof CustomizeFormState>(field: K, value: CustomizeFormState[K]) => void;
  onCoverFile: (file: File) => void;
  onSave: () => void;
  onDelete: () => void;
}

export function CustomizeTab({
  form,
  effectiveIcon,
  groups,
  saving,
  onChange,
  onCoverFile,
  onSave,
  onDelete,
}: CustomizeTabProps) {
  const { t } = useI18n();

  return (
    <motion.div
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -4 }}
      transition={{ duration: 0.14 }}
      className="space-y-4 text-xs"
    >
      {/* Extracted app icon preview */}
      <div
        className="rounded-xl border p-3.5"
        style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
      >
        <div
          className="mb-2 text-[11px] font-medium uppercase tracking-wider"
          style={{ color: 'var(--text-muted)' }}
        >
          {t('drawer.iconTitle')}
        </div>
        {effectiveIcon ? (
          <div className="flex items-center gap-3">
            <div
              className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border"
              style={{ background: 'var(--bg-surface)', borderColor: 'var(--border-strong)' }}
            >
              <img src={effectiveIcon} alt="" className="h-8 w-8 object-contain" />
            </div>
            <div className="min-w-0 flex-1">
              <p className="text-[11px] leading-relaxed" style={{ color: 'var(--text-secondary)' }}>
                {t('drawer.iconDesc')}
              </p>
              {form.coverUrl && (
                <div className="mt-2 flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    onClick={() => onChange('coverUrl', '')}
                    className="cursor-pointer rounded-lg border px-2.5 py-1.5 text-[11px] hover:border-[var(--border-strong)]"
                    style={{
                      background: 'var(--bg-surface)',
                      borderColor: 'var(--border-hairline)',
                      color: 'var(--text-secondary)',
                    }}
                  >
                    {t('drawer.clearCover')}
                  </button>
                </div>
              )}
            </div>
          </div>
        ) : (
          <p className="text-[11px]" style={{ color: 'var(--text-muted)' }}>
            {t('drawer.noIconExtracted')}
          </p>
        )}
      </div>

      {/* Cover upload, URL, and presets */}
      <div>
        <label
          className="mb-2 block text-[11px] font-medium uppercase tracking-wider"
          style={{ color: 'var(--text-muted)' }}
        >
          {t('drawer.coverArtwork')}
        </label>
        <div className="mb-2.5 grid grid-cols-3 gap-2">
          {COVER_PRESETS.map((p) => (
            <motion.button
              key={p.id}
              type="button"
              whileHover={{ scale: 1.03 }}
              whileTap={{ scale: 0.96 }}
              transition={SPRING_SNAPPY}
              onClick={() => {
                onChange('coverPreset', p.id);
                onChange('coverUrl', '');
              }}
              className="relative h-12 cursor-pointer overflow-hidden rounded-lg border text-left"
              style={{
                background: p.bg,
                borderColor:
                  form.coverPreset === p.id && !form.coverUrl
                    ? 'var(--accent-signal)'
                    : 'var(--border-hairline)',
              }}
            >
              <div className="cover-micro-grid absolute inset-0" />
              <span className="absolute bottom-1 left-1.5 text-[10px] font-medium text-zinc-200">
                {t(`covers.${p.id}`)}
              </span>
            </motion.button>
          ))}
        </div>

        <div className="flex gap-2">
          <label
            className="tactile-btn inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-3 py-1.5 font-medium hover:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          >
            <ImagePlus className="h-3.5 w-3.5" />
            <span>{t('drawer.uploadImage')}</span>
            <input
              type="file"
              accept="image/*"
              className="hidden"
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) onCoverFile(f);
              }}
            />
          </label>
          <input
            value={form.coverUrl}
            onChange={(e) => onChange('coverUrl', e.target.value)}
            placeholder={t('drawer.coverUrlPlaceholder')}
            className="flex-1 rounded-lg border px-2.5 py-1.5 font-mono-tech text-[11px] outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
      </div>

      {/* Metadata and grouping fields */}
      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.displayName')}
        </label>
        <input
          value={form.name}
          onChange={(e) => onChange('name', e.target.value)}
          className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        />
      </div>

      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.collectionLabel')}
        </label>
        <div className="grid grid-cols-2 gap-2">
          <select
            value={form.collection}
            onChange={(e) => {
              onChange('collection', e.target.value);
              if (e.target.value) onChange('newCollectionName', '');
            }}
            className="w-full cursor-pointer rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
            style={{
              background: 'var(--bg-inset)',
              borderColor: 'var(--border-hairline)',
              color: 'var(--text-primary)',
            }}
          >
            <option value="">{t('groups.noGroupOption')}</option>
            {groups.map((g) => (
              <option key={g.id} value={g.id}>
                {g.name}
              </option>
            ))}
          </select>
          <input
            value={form.newCollectionName}
            onChange={(e) => {
              onChange('newCollectionName', e.target.value);
              if (e.target.value.trim()) onChange('collection', '');
            }}
            placeholder={t('addModal.groupNewPlaceholder')}
            className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
      </div>

      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.targetUrlLabel')}
        </label>
        <input
          value={form.targetUrl}
          onChange={(e) => onChange('targetUrl', e.target.value)}
          placeholder={t('drawer.targetUrlPlaceholder')}
          className="w-full rounded-lg border px-2.5 py-1.5 font-mono-tech text-[11px] outline-none focus:border-[var(--border-strong)]"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        />
      </div>

      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.noteLabel')}
        </label>
        <input
          value={form.note}
          onChange={(e) => onChange('note', e.target.value)}
          placeholder={t('drawer.notePlaceholder')}
          className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        />
      </div>

      <div className="grid grid-cols-2 gap-3">
        <div>
          <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
            {t('drawer.groupName')}
          </label>
          <input
            value={form.group}
            onChange={(e) => onChange('group', e.target.value)}
            placeholder={t('drawer.groupPlaceholder')}
            className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
        <div>
          <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
            {t('drawer.defaultPath')}
          </label>
          <input
            value={form.defaultPath}
            onChange={(e) => onChange('defaultPath', e.target.value)}
            placeholder="/admin"
            className="w-full rounded-lg border px-2.5 py-1.5 font-mono-tech outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
      </div>

      <div className="grid grid-cols-2 gap-3">
        <div>
          <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
            {t('drawer.projectName')}
          </label>
          <input
            value={form.project}
            onChange={(e) => onChange('project', e.target.value)}
            className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
        <div>
          <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
            {t('drawer.sessionLabel')}
          </label>
          <input
            value={form.session}
            onChange={(e) => onChange('session', e.target.value)}
            placeholder={t('drawer.sessionPlaceholder')}
            className="w-full rounded-lg border px-2.5 py-1.5 outline-none focus:border-[var(--border-strong)]"
            style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
          />
        </div>
      </div>

      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.jumpBackUri')}
        </label>
        <input
          value={form.jumpUrl}
          onChange={(e) => onChange('jumpUrl', e.target.value)}
          placeholder="cursor://file/... or vscode://file/..."
          className="w-full rounded-lg border px-2.5 py-1.5 font-mono-tech text-[11px] outline-none focus:border-[var(--border-strong)]"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        />
      </div>

      <div>
        <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
          {t('drawer.workingDir')}
        </label>
        <input
          value={form.cwd}
          onChange={(e) => onChange('cwd', e.target.value)}
          className="w-full rounded-lg border px-2.5 py-1.5 font-mono-tech text-[11px] outline-none focus:border-[var(--border-strong)]"
          style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
        />
      </div>

      <div
        className="flex flex-wrap items-center justify-between gap-2 border-t pt-4"
        style={{ borderColor: 'var(--border-hairline)' }}
      >
        <div className="flex items-center gap-2">
          <MagneticButton
            onClick={onSave}
            disabled={saving}
            className="rounded-lg px-4 py-2 text-xs font-semibold"
            style={{
              background: 'var(--btn-primary-bg)',
              color: 'var(--btn-primary-text)',
            }}
          >
            {saving ? t('drawer.saving') : t('drawer.saveChanges')}
          </MagneticButton>
        </div>

        <MagneticButton
          onClick={onDelete}
          className="inline-flex items-center gap-1 rounded-lg border px-2.5 py-2 text-xs text-red-400 hover:border-red-500/40"
          style={{ background: 'rgba(239,68,68,.08)', borderColor: 'rgba(239,68,68,.2)' }}
        >
          <Trash2 className="h-3.5 w-3.5" />
          {t('drawer.remove')}
        </MagneticButton>
      </div>
    </motion.div>
  );
}
