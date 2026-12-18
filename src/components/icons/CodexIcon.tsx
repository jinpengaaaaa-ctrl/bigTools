import { CodexCoreIcon } from './BigToolsIcons';

type CodexIconProps = {
  className?: string;
  size?: number;
};

export function CodexIcon({ className = '', size = 24 }: CodexIconProps) {
  return <CodexCoreIcon className={className} size={size} />;
}
