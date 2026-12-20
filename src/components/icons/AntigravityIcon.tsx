import type { CSSProperties } from 'react';

type AntigravityIconProps = {
  size?: number;
  className?: string;
  style?: CSSProperties;
};

export function AntigravityIcon({ size = 23, className = 'nav-item-icon', style }: AntigravityIconProps) {
  return (
    <svg className={className} style={style} width={size} height={size} viewBox="0 0 24 24"
      fill="none" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <path d="M12 3.3C16.6 3.3 16.2 16 22 20.5" stroke="#ef5350" strokeWidth="3.65" />
      <path d="M2 20.5C7.8 16 7.4 3.3 12 3.3" stroke="#3b82f6" strokeWidth="3.65" />
      <path d="M8.4 19.2Q12 15.2 15.6 19.2" stroke="#f5b51b" strokeWidth="3.15" />
    </svg>
  );
}
