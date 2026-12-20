import type { CSSProperties } from 'react';
import { SquareCode } from 'lucide-react';

type AntigravityIdeIconProps = {
  className?: string;
  style?: CSSProperties;
};

export function AntigravityIdeIcon({ className = 'nav-item-icon', style }: AntigravityIdeIconProps) {
  return <SquareCode className={`ag-client-glyph ${className}`} style={style} aria-hidden="true" />;
}
