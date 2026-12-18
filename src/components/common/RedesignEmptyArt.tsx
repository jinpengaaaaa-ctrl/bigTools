const illustrations = {
  accounts: new URL('../../assets/redesign/images/empty-accounts.png', import.meta.url).href,
  pool: new URL('../../assets/redesign/images/empty-api-pool.png', import.meta.url).href,
  proxy: new URL('../../assets/redesign/images/empty-proxy.png', import.meta.url).href,
  sessions: new URL('../../assets/redesign/images/empty-sessions.png', import.meta.url).href,
};

export function RedesignEmptyArt({ kind }: { kind: keyof typeof illustrations }) {
  return <img className="bigtools-empty-art" alt="" width="148" height="148" src={illustrations[kind]} />;
}
