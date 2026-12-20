export type Page =
  | 'dashboard'
  | 'manual'
  | 'api-relay'
  | 'overview'
  | 'gemini-desktop'
  | 'antigravity-usage'
  | 'codex'
  | 'claude'
  | 'claude-cli'
  | 'codex-api-service'
  | 'zed'
  | 'github-copilot'
  | 'windsurf'
  | 'kiro'
  | 'cursor'
  | 'grok'
  | 'codebuddy'
  | 'codebuddy-cn'
  | 'qoder'
  | 'qoder-cn'
  | 'zcode'
  | 't3code'
  | 'orca'
  | 'trae'
  | 'trae-solo'
  | 'trae-cn'
  | 'trae-solo-cn'
  | 'workbuddy'
  | 'workbuddy_ai'
  | 'minimaxcode'
  | 'codex-instances'
  | 'instances'
  | 'accounts'
  | 'wakeup'
  | 'verification'
  | 'proxy-management'
  | 'mcp-manager'
  | 'skills-manager'
  | '2fa'
  | 'settings';

export const ANTIGRAVITY_PAGES = ['overview', 'antigravity-usage', 'instances', 'wakeup', 'verification'] as const satisfies readonly Page[];
export const isAntigravityPage = (page: string): boolean => ANTIGRAVITY_PAGES.some(candidate => candidate === page);

/** Pages that tray / floating-card restore may navigate to after main-window recreate. */
export const MAIN_WINDOW_NAVIGABLE_PAGES: readonly Page[] = [
  'codex', 'codex-api-service', ...ANTIGRAVITY_PAGES, 'proxy-management', 'settings',
];

export function isMainWindowNavigablePage(page: string): page is Page {
  return (MAIN_WINDOW_NAVIGABLE_PAGES as readonly string[]).includes(page);
}

export function isPageAvailable(page: string): boolean {
  return isMainWindowNavigablePage(page);
}
