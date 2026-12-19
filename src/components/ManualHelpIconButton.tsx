import { ActionHelpIcon } from './icons/BigToolsIcons';
import { useTranslation } from 'react-i18next';

interface ManualHelpIconButtonProps {
  className: string;
  onClick?: () => void;
  label?: string;
  guideId?: string;
  iconSize?: number;
  book?: boolean;
}

function openManualPage() {
  window.dispatchEvent(new CustomEvent('app-request-navigate', { detail: 'manual' }));
}

export function ManualHelpIconButton({
  className,
  onClick,
  label,
  guideId,
  iconSize = 16,
}: ManualHelpIconButtonProps) {
  const { t } = useTranslation();
  const manualTitle = label ?? t('manual.navTitle', '功能使用手册');

  return (
    <button
      type="button"
      className={className}
      data-guide-help={guideId}
      onClick={onClick ?? openManualPage}
      title={manualTitle}
      aria-label={manualTitle}
    >
      <ActionHelpIcon size={iconSize} />
    </button>
  );
}
