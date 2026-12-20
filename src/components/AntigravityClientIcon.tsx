import { SquareTerminal } from 'lucide-react';
import { ANTIGRAVITY_CLIENT_LABELS, ANTIGRAVITY_DESKTOP_CLIENTS, type AntigravityLaunchClient, type AntigravityRuntimeTarget } from '../utils/antigravityRuntimeTarget';
import { AntigravityIcon } from './icons/AntigravityIcon';
import { AntigravityIdeIcon } from './icons/AntigravityIdeIcon';
import './AntigravityClientTabs.css';

export function AntigravityClientIcon({ client }: { client: AntigravityLaunchClient }) {
  if (client === 'cli') return <SquareTerminal className="ag-client-glyph antigravity-client-icon" aria-hidden="true" />;
  if (client === 'antigravity_ide') return <AntigravityIdeIcon className="antigravity-client-icon" />;
  return <AntigravityIcon className="antigravity-client-icon" />;
}

export function AntigravityClientTabs({
  selected,
  onSelect,
  disabled = false,
  label = ANTIGRAVITY_CLIENT_LABELS.antigravity,
}: {
  selected: AntigravityRuntimeTarget;
  onSelect: (client: AntigravityRuntimeTarget) => void;
  disabled?: boolean;
  label?: string;
}) {
  return (
    <div className="antigravity-client-tabs" role="group" aria-label={label}>
      {ANTIGRAVITY_DESKTOP_CLIENTS.map((client) => (
        <button
          type="button"
          key={client}
          className="antigravity-client-tab"
          aria-pressed={selected === client}
          disabled={disabled}
          onClick={() => onSelect(client)}
        >
          <AntigravityClientIcon client={client} />
          <span>{ANTIGRAVITY_CLIENT_LABELS[client]}</span>
        </button>
      ))}
    </div>
  );
}
