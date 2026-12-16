import { useEffect, useState } from 'react';
import { FolderPlus, Globe, X } from 'lucide-react';
import { api } from '../api';
import { useI18n } from '../i18n';
import type { DeckGroup } from '../types';
import { MagneticButton, ModalShell } from './MotionPrimitives';

interface AddServiceModalProps {
  open: boolean;
  groups: DeckGroup[];
  defaultGroupId?: string;
  onClose: () => void;
  onCreated: () => void;
  onToast: (msg: string) => void;
}

export function AddServiceModal({
  open,
  groups,
  defaultGroupId,
  onClose,
  onCreated,
  onToast,
}: AddServiceModalProps) {
  const { t } = useI18n();
  const [name, setName] = useState('');
  const [target, setTarget] = useState('');
  const [selectedGroup, setSelectedGroup] = useState(defaultGroupId || '');
  const [newGroupName, setNewGroupName] = useState('');
  const [note, setNote] = useState('');
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (open) {
      setSelectedGroup(defaultGroupId || '');
      setNewGroupName('');
    }
  }, [open, defaultGroupId]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleanName = name.trim();
    const cleanTarget = target.trim();
    if (!cleanName || !cleanTarget) return;

    setSubmitting(true);
    try {
      let port = 0;
      let targetUrl = '';
      const portMatch = cleanTarget.match(/^:?(\d{2,5})$/);
      if (portMatch) {
        port = Number(portMatch[1]);
      } else {
        targetUrl = cleanTarget;
      }

      const collection = newGroupName.trim() || selectedGroup;

      await api.createService({
        mode: 'bookmark',
        name: cleanName,
        port,
        target_url: targetUrl,
        collection,
        note: note.trim(),
      });
      onToast(t('toasts.added', { name: cleanName }));
      setName('');
      setTarget('');
      setNewGroupName('');
      setNote('');
      onCreated();
      onClose();
    } catch (err) {
      onToast(err instanceof Error ? err.message : 'Failed to add card');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalShell open={open} onClose={onClose} maxWidth={480} ariaLabel={t('addModal.title')}>
      <form
        onSubmit={submit}
        className="w-full overflow-hidden rounded-2xl border p-6"
        style={{
          background: 'var(--bg-elevated)',
          borderColor: 'var(--border-strong)',
          boxShadow: 'var(--shadow-elevated)',
        }}
      >
        <div className="mb-5 flex items-center justify-between">
          <div>
            <div className="flex items-center gap-2">
              <Globe className="h-4 w-4 text-orange-400" />
              <h2 className="text-base font-semibold tracking-tight">{t('addModal.title')}</h2>
            </div>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--text-muted)' }}>
              {t('addModal.subtitle')}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="cursor-pointer rounded-lg p-1.5 opacity-70 transition-opacity hover:opacity-100"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="space-y-3.5 text-xs">
          <div>
            <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
              {t('addModal.serviceName')}
            </label>
            <input
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={t('addModal.namePlaceholder')}
              className="w-full rounded-lg border px-3 py-2 outline-none focus:border-[var(--border-strong)]"
              style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
            />
          </div>

          <div>
            <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
              {t('addModal.targetInput')}
            </label>
            <input
              required
              value={target}
              onChange={(e) => setTarget(e.target.value)}
              placeholder={t('addModal.targetPlaceholder')}
              className="w-full rounded-lg border px-3 py-2 font-mono-tech outline-none focus:border-[var(--border-strong)]"
              style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
            />
            <p className="mt-1 text-[10.5px]" style={{ color: 'var(--text-muted)' }}>
              {t('addModal.targetHint')}
            </p>
          </div>

          <div>
            <label className="mb-1 flex items-center gap-1.5 text-[11px]" style={{ color: 'var(--text-muted)' }}>
              <FolderPlus className="h-3 w-3 opacity-75" />
              <span>{t('addModal.groupLabel')}</span>
            </label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <select
                value={selectedGroup}
                onChange={(e) => {
                  setSelectedGroup(e.target.value);
                  if (e.target.value) setNewGroupName('');
                }}
                className="w-full cursor-pointer rounded-lg border px-3 py-2 outline-none focus:border-[var(--border-strong)]"
                style={{
                  background: 'var(--bg-inset)',
                  borderColor: 'var(--border-hairline)',
                  color: 'var(--text-primary)',
                }}
              >
                <option value="">{t('addModal.groupNone')}</option>
                {groups.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.name}
                  </option>
                ))}
              </select>
              <input
                value={newGroupName}
                onChange={(e) => {
                  setNewGroupName(e.target.value);
                  if (e.target.value.trim()) setSelectedGroup('');
                }}
                placeholder={t('addModal.groupNewPlaceholder')}
                className="w-full rounded-lg border px-3 py-2 outline-none focus:border-[var(--border-strong)]"
                style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
              />
            </div>
          </div>

          <div>
            <label className="mb-1 block text-[11px]" style={{ color: 'var(--text-muted)' }}>
              {t('addModal.noteLabel')}
            </label>
            <input
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder={t('addModal.notePlaceholder')}
              className="w-full rounded-lg border px-3 py-2 outline-none focus:border-[var(--border-strong)]"
              style={{ background: 'var(--bg-inset)', borderColor: 'var(--border-hairline)' }}
            />
          </div>
        </div>

        <div className="mt-5 flex justify-end gap-2">
          <MagneticButton
            type="button"
            onClick={onClose}
            className="rounded-lg border px-4 py-2 text-xs"
            style={{ borderColor: 'var(--border-hairline)', color: 'var(--text-secondary)' }}
          >
            {t('addModal.cancel')}
          </MagneticButton>
          <MagneticButton
            disabled={submitting}
            type="submit"
            className="rounded-lg px-4 py-2 text-xs font-semibold"
            style={{ background: 'var(--btn-primary-bg)', color: 'var(--btn-primary-text)' }}
          >
            {submitting ? t('addModal.saving') : t('addModal.saveBtn')}
          </MagneticButton>
        </div>
      </form>
    </ModalShell>
  );
}
