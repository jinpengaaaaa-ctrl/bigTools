import type { ReactNode } from 'react';
import { Check, CirclePlay, FileOutput, Gauge, NotebookPen, RefreshCw, RotateCw, Tags, Trash2, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface Props {
  children?: ReactNode;
  onDetails: () => void;
  onTags: () => void;
  onNote: () => void;
  onLaunch: () => void;
  onRefresh: () => void;
  onExport: () => void;
  onRecycle: () => void;
  hasNote: boolean;
  current: boolean;
  launchTitle: string;
  noteTitle?: string;
  refreshTitle?: string;
  guideId?: string;
  disabled?: boolean;
  launchDisabled?: boolean;
  launching?: boolean;
  refreshing?: boolean;
  refreshResult?: 'success' | 'error';
}

export function AntigravityCardActions(props: Props) {
  const { t } = useTranslation();
  const { children, disabled, launching, refreshing, refreshResult } = props;
  const noteTitle = props.noteTitle ?? (props.hasNote ? t('accounts.accountNote.short', '账号备注') : t('accounts.accountNote.emptyTitle', '填写账号备注'));
  return (
    <div className="antigravity-card-actions">
      {children}
      <button type="button" className="card-action-btn" title={t('accounts.actions.viewDetails')} disabled={disabled} onClick={props.onDetails}><Gauge size={17} /></button>
      <button type="button" className="card-action-btn" title={t('accounts.editTags', '编辑标签')} disabled={disabled} onClick={props.onTags}><Tags size={17} /></button>
      <button type="button" className={`card-action-btn${props.hasNote ? ' active' : ''}`} title={noteTitle}
        aria-label={props.noteTitle ?? t('accounts.accountNote.title', '账号备注')} disabled={disabled} onClick={props.onNote}><NotebookPen size={17} /></button>
      <button type="button" className={`card-action-btn${props.current ? '' : ' success'}`} title={props.launchTitle} data-guide-use={props.guideId}
        disabled={disabled || props.launchDisabled || launching} onClick={props.onLaunch}>
        {launching ? <RefreshCw size={14} className="loading-spinner" /> : <CirclePlay size={18} />}
      </button>
      <button type="button" className={`card-action-btn${refreshResult === 'success' ? ' is-success' : refreshResult === 'error' ? ' is-danger' : ''}`}
        title={props.refreshTitle ?? t('accounts.refreshQuota')} disabled={disabled || refreshing} onClick={props.onRefresh}>
        {refreshing ? <RotateCw size={14} className="loading-spinner" /> : refreshResult === 'success' ? <Check size={16} className="text-success" />
          : refreshResult === 'error' ? <X size={16} className="text-danger" /> : <RotateCw size={14} />}
      </button>
      <button type="button" className="card-action-btn export-btn" title={t('accounts.export')} disabled={disabled} onClick={props.onExport}><FileOutput size={17} /></button>
      <button type="button" className="card-action-btn danger" title={t('common.recycleBin.move')} disabled={disabled}
        onClick={props.onRecycle}><Trash2 size={14} /></button>
    </div>
  );
}
