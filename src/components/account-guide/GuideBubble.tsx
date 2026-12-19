import { useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { X } from 'lucide-react';
import { useEscCloseTopmost } from '../../hooks/useEscClose';
import { autoEnabled, setAutoEnabled } from './model';
import { placeGuide } from './placement';
import './guide.css';

interface Props {
  target: string;
  fallback: string;
  step: number;
  total: number;
  title: string;
  description: string;
  missingDescription?: string;
  onCancel: () => void;
  insideDialog?: boolean;
  beside?: string;
  children?: ReactNode;
}

function firstVisible(selector: string) {
  return Array.from(document.querySelectorAll<HTMLElement>(selector))
    .find(node => node.getClientRects().length && !node.closest('[inert], [aria-hidden="true"]')
      && getComputedStyle(node).visibility === 'visible');
}

// Place a small dismiss action in the active dialog when its controls take over
// the screen. The dialog keeps the whole footer for its own actions.
function pauseHostFor(anchor?: HTMLElement) {
  let top: HTMLElement | null = null;
  let topIndex = -Infinity;
  for (const node of document.querySelectorAll<HTMLElement>('.modal-overlay, [aria-modal="true"]')) {
    if (!node.getClientRects().length || node.closest('[inert], [aria-hidden="true"]') ||
      getComputedStyle(node).visibility !== 'visible') continue;
    const layer = node.closest('.modal-overlay') ?? node;
    const index = Number.parseInt(getComputedStyle(layer).zIndex, 10) || 0;
    if (index >= topIndex) { top = node; topIndex = index; }
  }
  if (!top || top.contains(anchor ?? null)) return null;
  const panel = top.matches('.modal-overlay') ? top.querySelector<HTMLElement>('.modal, [role="dialog"]') ?? top : top;
  return panel.querySelector<HTMLElement>('.modal-header, header, [class$="-dialog-header"]') ?? panel;
}

export function GuideBubble({ target, fallback, step, total, title, description, missingDescription, onCancel, insideDialog, beside, children }: Props) {
  const { t } = useTranslation();
  const cardRef = useRef<HTMLDivElement>(null);
  const ringRef = useRef<HTMLDivElement>(null);
  const pauseRef = useRef<HTMLButtonElement>(null);
  const [pauseHost, setPauseHost] = useState<HTMLElement | null>(null);
  const [missing, setMissing] = useState(false);
  const [auto, setAuto] = useState(autoEnabled);
  useEscCloseTopmost(true, onCancel, pauseHost ? pauseRef : cardRef);

  useLayoutEffect(() => {
    const card = cardRef.current;
    const ring = ringRef.current;
    if (!card || !ring) return;
    let frame = 0;
    let last: HTMLElement | undefined;
    const schedule = () => { if (!frame) frame = requestAnimationFrame(measure); };
    const resize = new ResizeObserver(schedule);
    function measure() {
      frame = 0;
      if (!card || !ring) return;
      const control = firstVisible(target);
      const anchor = control ?? firstVisible(fallback);
      const host = pauseHostFor(anchor);
      setPauseHost(host);
      setMissing(!control);
      const next = host ? undefined : anchor;
      if (next !== last) {
        if (last) resize.unobserve(last);
        last = next;
        if (next) {
          resize.observe(next);
          next.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' });
        }
      }
      if (host) { ring.hidden = true; return; }
      const rect = next?.getBoundingClientRect();
      const { innerWidth: width, innerHeight: height } = window;
      const inView = rect && rect.bottom > 0 && rect.top < height && rect.right > 0 && rect.left < width;
      ring.hidden = !control || !inView;
      if (!ring.hidden && rect) Object.assign(ring.style, {
        top: `${rect.top - 4}px`, left: `${rect.left - 4}px`,
        width: `${rect.width + 8}px`, height: `${rect.height + 8}px`,
      });
      const side = beside ? next?.closest(beside)?.getBoundingClientRect().right : undefined;
      const pos = inView && rect ? placeGuide(rect, card.offsetWidth, card.scrollHeight + 2, width, height, side) : null;
      if (pos && pos.maxHeight >= 110) {
        Object.assign(card.style, { left: `${pos.left}px`, top: `${pos.top}px`, bottom: 'auto', maxHeight: `${pos.maxHeight}px` });
      } else {
        ring.hidden = true;
        Object.assign(card.style, { left: `${Math.max(12, width - card.offsetWidth - 12)}px`, top: 'auto', bottom: '12px', maxHeight: `${height - 24}px` });
      }
    }
    const mutations = new MutationObserver(records => {
      if (records.some(record => record.target !== ring && !card.contains(record.target))) schedule();
    });
    mutations.observe(document.body, { childList: true, subtree: true, attributes: true,
      attributeFilter: ['disabled', 'hidden', 'class', 'aria-selected', 'aria-hidden', 'inert'] });
    resize.observe(card);
    window.addEventListener('resize', schedule);
    document.addEventListener('scroll', schedule, true);
    document.addEventListener('animationend', schedule, true);
    measure();
    return () => {
      cancelAnimationFrame(frame);
      mutations.disconnect();
      resize.disconnect();
      window.removeEventListener('resize', schedule);
      document.removeEventListener('scroll', schedule, true);
      document.removeEventListener('animationend', schedule, true);
    };
  }, [target, fallback, beside]);

  const cancelLabel = t('accountGuide.skip');
  const bubble = <>
    <div ref={ringRef} className="account-guide-ring" aria-hidden="true" />
    <div ref={cardRef} hidden={Boolean(pauseHost)} className="account-guide-bubble" role="region"
      aria-label={t('accountGuide.title')} aria-live="polite">
      <div className="account-guide-heading">
        <strong>{title}</strong><span>{step} / {total}</span>
        <button type="button" className="btn btn-ghost icon-only" onClick={onCancel} title={cancelLabel}
          aria-label={cancelLabel}><X size={15} /></button>
      </div>
      <p>{missing && missingDescription ? missingDescription : description}</p>
      {step === 1 && <button type="button" role="switch" aria-checked={auto}
        className="account-guide-auto btn btn-ghost" onClick={() => { setAutoEnabled(!auto); setAuto(!auto); }}>
        <span aria-hidden="true" />{t('accountGuide.auto')}
      </button>}
      <div className="account-guide-actions">
        <button type="button" className="btn btn-ghost btn-sm" onClick={onCancel}>{cancelLabel}</button>
        {children}
      </div>
    </div>
    {pauseHost && createPortal(<button ref={pauseRef} className="account-guide-paused" type="button"
      title={t('accountGuide.dialogHint')} onClick={onCancel}>
      {t('accountGuide.title')} · {cancelLabel}
    </button>, pauseHost)}
  </>;
  return insideDialog ? bubble : createPortal(bubble, document.body);
}
