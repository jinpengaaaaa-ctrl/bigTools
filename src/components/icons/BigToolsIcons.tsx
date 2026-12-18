type IconProps = { size?: number; className?: string };

// Load each SVG as an image so toolbar stroke and fill rules cannot recolor its layers.
function makeIcon(src: string, hook = '') {
  return function BigToolsIcon({ size = 18, className = '' }: IconProps) {
    return (
      <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true"
        className={`bigtools-icon ${hook} ${className}`.trim()}>
        <image href={src} width="24" height="24" />
      </svg>
    );
  };
}

export const ActionAddIcon = makeIcon(new URL('../../assets/redesign/icons/action-add.svg', import.meta.url).href);
export const ActionExportIcon = makeIcon(new URL('../../assets/redesign/icons/action-export.svg', import.meta.url).href);
export const ActionGatewayIcon = makeIcon(new URL('../../assets/redesign/icons/action-gateway.svg', import.meta.url).href);
export const ActionGroupIcon = makeIcon(new URL('../../assets/redesign/icons/action-group.svg', import.meta.url).href);
export const ActionHelpIcon = makeIcon(new URL('../../assets/redesign/icons/action-help.svg', import.meta.url).href);
export const ActionImportIcon = makeIcon(new URL('../../assets/redesign/icons/action-import.svg', import.meta.url).href);
export const ActionPrivacyOffIcon = makeIcon(new URL('../../assets/redesign/icons/action-privacy-off.svg', import.meta.url).href);
export const ActionPrivacyOnIcon = makeIcon(new URL('../../assets/redesign/icons/action-privacy-on.svg', import.meta.url).href);
export const ActionPromoIcon = makeIcon(new URL('../../assets/redesign/icons/action-promo.svg', import.meta.url).href);
export const ActionQuickSettingsIcon = makeIcon(new URL('../../assets/redesign/icons/action-quick-settings.svg', import.meta.url).href);
export const ActionRefreshIcon = makeIcon(new URL('../../assets/redesign/icons/action-refresh.svg', import.meta.url).href, 'lucide-refresh-cw');
export const ActionTerminalIcon = makeIcon(new URL('../../assets/redesign/icons/action-terminal.svg', import.meta.url).href);
export const AntigravityCliIcon = makeIcon(new URL('../../assets/redesign/icons/antigravity-cli.svg', import.meta.url).href);
export const ApiKeysIcon = makeIcon(new URL('../../assets/redesign/icons/api-keys.svg', import.meta.url).href);
export const ApiLogsIcon = makeIcon(new URL('../../assets/redesign/icons/api-logs.svg', import.meta.url).href);
export const ApiModelsIcon = makeIcon(new URL('../../assets/redesign/icons/api-models.svg', import.meta.url).href);
export const ApiOverviewIcon = makeIcon(new URL('../../assets/redesign/icons/api-overview.svg', import.meta.url).href);
export const ApiPoolIcon = makeIcon(new URL('../../assets/redesign/icons/api-pool.svg', import.meta.url).href);
export const CodexCoreIcon = makeIcon(new URL('../../assets/redesign/icons/codex-core.svg', import.meta.url).href);
export const FloatingPinIcon = makeIcon(new URL('../../assets/redesign/icons/floating-pin.svg', import.meta.url).href);
export const NavApiServiceIcon = makeIcon(new URL('../../assets/redesign/icons/nav-api-service.svg', import.meta.url).href);
export const NavCodexIcon = makeIcon(new URL('../../assets/redesign/icons/nav-codex.svg', import.meta.url).href);
export const NavProxyIcon = makeIcon(new URL('../../assets/redesign/icons/nav-proxy.svg', import.meta.url).href);
export const NavSettingsIcon = makeIcon(new URL('../../assets/redesign/icons/nav-settings.svg', import.meta.url).href);
export const NavUpdateIcon = makeIcon(new URL('../../assets/redesign/icons/nav-update.svg', import.meta.url).href);
export const ProviderRelayIcon = makeIcon(new URL('../../assets/redesign/icons/provider-relay.svg', import.meta.url).href);
export const ProxyLatencyIcon = makeIcon(new URL('../../assets/redesign/icons/proxy-latency.svg', import.meta.url).href);
export const ProxyRouteIcon = makeIcon(new URL('../../assets/redesign/icons/proxy-route.svg', import.meta.url).href);
export const StatusShieldIcon = makeIcon(new URL('../../assets/redesign/icons/status-shield.svg', import.meta.url).href);
export const TabInstancesIcon = makeIcon(new URL('../../assets/redesign/icons/tab-instances.svg', import.meta.url).href);
export const TabMoreIcon = makeIcon(new URL('../../assets/redesign/icons/tab-more.svg', import.meta.url).href);
export const TabOverviewIcon = makeIcon(new URL('../../assets/redesign/icons/tab-overview.svg', import.meta.url).href);
export const TabProvidersIcon = makeIcon(new URL('../../assets/redesign/icons/tab-providers.svg', import.meta.url).href);
export const TabQuotaHistoryIcon = makeIcon(new URL('../../assets/redesign/icons/tab-quota-history.svg', import.meta.url).href);
export const TabSessionsIcon = makeIcon(new URL('../../assets/redesign/icons/tab-sessions.svg', import.meta.url).href);
export const TabTopLayoutIcon = makeIcon(new URL('../../assets/redesign/icons/tab-top-layout.svg', import.meta.url).href);
export const TabWakeupIcon = makeIcon(new URL('../../assets/redesign/icons/tab-wakeup.svg', import.meta.url).href);
