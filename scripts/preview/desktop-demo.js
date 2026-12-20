// Synthetic browser-only data. No native IPC, filesystem, login or external service is used.
(() => {
  if (location.hostname !== '127.0.0.1' || window.__TAURI_INTERNALS__) return;
  const now = () => Math.floor(Date.now() / 1000);
  const params = new URLSearchParams(location.search);
  const empty = params.has('empty');
  // A switch to the empty demo must not revive the previous demo's cached cards.
  if (empty) localStorage.removeItem('agtools.accounts.store.v1');
  if (!sessionStorage.getItem('bigtools.preview.initialized')) {
    if (!params.has('guide')) localStorage.setItem('agtools.accountGuide.auto', 'false');
    sessionStorage.setItem('bigtools.preview.initialized', '1');
  }
  const quota = () => ({ hourly_percentage: 78, weekly_percentage: 64, hourly_window_minutes: 300, weekly_window_minutes: 10080, hourly_reset_time: now() + 7200, weekly_reset_time: now() + 172800 });
  const make = (id, relay = false, switched = null) => ({
    id, email: id + '@example.invalid', account_name: (relay ? '中转示例 ' : 'Codex 示例 ') + id.slice(-1),
    account_id: id, auth_mode: relay ? 'apikey' : 'chatgpt', plan_type: relay ? 'API' : 'plus',
    tokens: { access_token: '', id_token: '' }, created_at: now()-4*86400, last_used: switched || now()-86400,
    last_switched_at: switched, ...(relay ? { openai_api_key: 'preview-only', api_base_url: 'https://relay.example.invalid/v1', api_provider_mode: 'custom', api_provider_name: '示例中转', api_provider_id: 'preview-relay', api_wire_api: 'responses' } : { quota: quota(), usage_updated_at: now()-600 }),
  });
  const accounts = empty ? [] : [make('codex-1', false, now()-3900), make('relay-2', true, now()-36000), make('codex-3')];
  const agAccount = n => ({ id:'ag-'+n, email:'gravity-'+n+'@example.invalid', name:'Antigravity 示例 '+n, tags:[], token:{access_token:'', refresh_token:'', expires_in:3600, expiry_timestamp:now()+3600,token_type:'Bearer'},created_at:now()-86400,last_used:now()-600,last_switched_at:n===1?now()-4400:null,quota:{subscription_tier:'PRO',last_updated:now()-360, models:[{name:'gemini-pro',display_name:'Gemini Pro',percentage:74,reset_time:new Date(Date.now()+86400000).toISOString()}] } });
  const gravity = empty ? [] : [agAccount(1),agAccount(2)];
  const agProviders = empty ? [] : [{
    id:'preview-gateway',name:'Gemini 示例供应商',protocol:'genai',baseUrl:'https://relay.example.invalid',
    models:['gemini-flash-demo','gemini-pro-demo'],model:'gemini-flash-demo',createdAt:now()-86400,lastSwitchedAt:null,
  }];
  let configuredProvider = null;
  const recycledProviders = [];
  const gatewayConfig = row => JSON.stringify([row.protocol,row.baseUrl,row.model,row.models,row.contextLengths||{},row.keyVersion||0]);
  const providerCatalog = () => {
    const row = agProviders.find(p => p.id === configuredProvider?.id);
    return {cards:structuredClone(agProviders),configuredId:row?.id ?? null,
      pendingChanges:!!row && gatewayConfig(row) !== gatewayConfig(configuredProvider)};
  };
  let current = accounts[0]?.id, activeAg = gravity[0]?.id;
  const collection = { apiKey:'preview-only',apiKeys:[],accountIds:[],enabled:false,port:54140,accessScope:'local',gatewayMode:'native',customRoutingRules:[],accountModelRules:[],modelAliases:[],modelPricings:[],excludedModels:[],imageGenerationAccountPolicies:{} };
  const general = { language:'zh-cn',theme:'light',auto_refresh_minutes:5,codex_auto_refresh_minutes:0,startup_page:'last',top_right_ad_visible:true, reduced_motion_enabled:false, antigravity_quota_agy_only:false };
  const totals={inputTokens:0,outputTokens:0,totalTokens:0,thinkingTokens:0,cacheReadTokens:0,cacheWriteTokens:0};
  const usageBundle=()=>({settings:{customDataDir:null,defaultDataDir:'demo',effectiveDataDir:'demo',isCustomDataDir:false},summary:{scan:{warnings:[],rootsScanned:[],dataDirExists:false,totalDbFiles:0},filters:{preset:'30d',granularity:'day'},catalog:{models:[],workspaces:[],minDate:null,maxDate:null},kpi:{exact:totals,estimated:totals,totalConversations:0,activeDays:0,totalTurns:0,exactCoveragePercent:0},timeSeries:[],heatmap:[],byModel:[],byWorkspace:[],byKind:[]},conversations:{items:[],page:1,totalItems:0,totalPages:0,pageSize:20}});
  const state=()=>({collection,running:collection.enabled,memberCount:collection.accountIds.length,memberAccountIds:collection.accountIds,accountHealth:[],availableModels:[],stats:{},models:[],managedClients:[]});
  const history=()=>({records:[],migrationPending:false,migrationError:null});
  const cb=new Map(),listeners=new Map(),prefs={values:{},revisions:{}},calls=[];
  let counter=0,seq=3;
  const emit=(event,payload)=>Promise.all([...listeners].filter(([,v])=>v.event===event).map(([id,v])=>cb.get(v.handler)?.({event,id,payload})));
  const log=cmd=>{if(calls.length>=1200)calls.shift();calls.push(cmd);};
  const added=(relay=false)=>{const a=make((relay?'relay-':'codex-')+(++seq),relay);accounts.push(a);if(!relay){a.usage_updated_at=now();log('preview:import-quota-refresh');}return a;};
  const settings={tasks:[],enabled:false,modelPresets:[]};
  window.__BIGTOOLS_PREVIEW__={calls};
  window.__TAURI_EVENT_PLUGIN_INTERNALS__={unregisterListener(){}};
  window.__TAURI_INTERNALS__={metadata:{currentWindow:{label:'main'},currentWebview:{label:'main',windowLabel:'main'}},
    convertFileSrc:()=>'',transformCallback(fn){cb.set(++counter,fn);return counter;},unregisterCallback(id){cb.delete(id);},
    async invoke(cmd,args={}) {
      log(cmd);
      switch(cmd) {
        case 'plugin:event|listen':listeners.set(++counter,args);return counter;
        case 'plugin:event|unlisten':listeners.delete(args.eventId);return;
        case 'plugin:event|emit':case 'plugin:event|emit_to':return emit(args.event,args.payload);
        case 'plugin:app|version':case 'get_app_version':return '1.0.6';
        case 'plugin:app|identifier':return 'cn.wzyp.bigtools.preview';
        case 'plugin:app|name':return 'big Tools · 本地预览';
        case 'plugin:window|scale_factor':return 1;
        case 'get_general_config':case 'get_user_config':return {...general};
        case 'get_available_terminals':return ['PowerShell','cmd'];
        case 'get_diagnostics_config':return {errorReportingEnabled:false};
        case 'get_platform_launch_path':return {configuredPath:null,resolvedPath:null,usesConfiguredPath:false};
        case 'scan_platform_launch_paths':return [];
        case 'get_antigravity_ssh_sync_config':return {enabled:false,targets:[],revision:'0'};
        case 'patch_general_config':case 'save_general_config':Object.assign(general,args.updates||{});return;
        case 'get_update_settings':return {auto_check:false,check_interval:24};
        case 'migrate_ui_preference_values':case 'load_ui_preferences':return structuredClone(prefs);
        case 'update_ui_preference':prefs.values[args.key]=args.value;prefs.revisions[args.key]=(prefs.revisions[args.key]||0)+1;return structuredClone(prefs);
        case 'list_codex_accounts':return structuredClone(accounts);
        case 'get_current_codex_account':return structuredClone(accounts.find(a=>a.id===current)||null);
        case 'get_codex_account':return structuredClone(accounts.find(a=>a.id===args.accountId)||null);
        case 'switch_codex_account':{const a=accounts.find(a=>a.id===args.accountId);if(!a)throw Error('未找到示例账号');current=a.id;a.last_used=a.last_switched_at=now();await emit('accounts:changed',{platformId:'codex',accountId:a.id,reason:'switch'});return structuredClone(a);}
        case 'import_codex_from_json':{const input=JSON.parse(args.jsonContent);const rows=Array.isArray(input)?input:[input];return Array.from(new Set(rows.map(x=>JSON.stringify(x)))).slice(0,12).map(x=>{const row=JSON.parse(x);return added(Boolean(row.openai_api_key||row.OPENAI_API_KEY||row.auth_mode==='apikey'));});}
        case 'add_codex_account_with_api_key':return added(true);
        case 'add_codex_account_with_token':case 'import_codex_access_token_account':return added();
        case 'refresh_codex_quota':{const a=accounts.find(a=>a.id===args.accountId);if(a)a.usage_updated_at=now();return quota();}
        case 'codex_query_model_provider_usage':return {mode:'sub2api',balance:24,remainingBalance:24,currency:'USD'};
        case 'codex_local_access_get_state':return state();
        case 'codex_local_access_set_enabled':collection.enabled=!!args.enabled;return state();
        case 'codex_local_access_get_request_payload_logging_status':return {pending:false,error:null};
        case 'codex_local_access_get_request_payload_logging':return false;
        case 'load_codex_model_providers':return '[]';
        case 'antigravity_provider_list':return providerCatalog();
        case 'antigravity_provider_models':return args.protocol==='genai'
          ? ['gemini-flash-demo','gemini-pro-demo'] : ['chat-pro-demo','chat-fast-demo','reasoner-demo'];
        case 'antigravity_provider_save':{
          const existing=agProviders.find(p=>p.id===args.id);
          const {name,note,website,templateId,baseUrl,protocol,model,models,contextLengths}=args.profile;
          const url=new URL(baseUrl);
          if(url.search||url.hash||url.username||url.password||!(url.protocol==='https:'||url.protocol==='http:'&&['localhost','127.0.0.1','[::1]'].includes(url.hostname)))throw Error('AG_PROVIDER_URL');
          const profile={name,note,website,templateId,baseUrl:baseUrl.trim().replace(/\/+$/,'').replace(/\/v1(beta)?$/,''),protocol,model,models,contextLengths};
          if(existing){
            if(args.apiKey || existing.baseUrl!==profile.baseUrl || existing.protocol!==profile.protocol)existing.refresh=null;
            if(args.apiKey)existing.keyVersion=(existing.keyVersion||0)+1;
            Object.assign(existing,profile);
          }
          else agProviders.push({id:crypto.randomUUID(),...profile,createdAt:now(),lastSwitchedAt:null});
          return providerCatalog();
        }
        case 'antigravity_provider_delete':{
          const index=agProviders.findIndex(p=>p.id===args.id);
          if(configuredProvider?.id===args.id)throw Error('AG_PROVIDER_IN_USE');
          if(index===-1)throw Error('AG_PROVIDER_MISSING');
          recycledProviders.unshift({id:crypto.randomUUID(),deleted_at:now(),card:agProviders.splice(index,1)[0]});
          return providerCatalog();
        }
        case 'antigravity_provider_annotate':case 'antigravity_provider_refresh':{
          const row=agProviders.find(p=>p.id===args.id);
          if(!row)throw Error('AG_PROVIDER_MISSING');
          if(cmd==='antigravity_provider_refresh')row.refresh={at:now(),count:row.protocol==='genai'?2:3};
          else{
            if(args.tags)row.tags=[...new Set(args.tags.map(tag=>tag.trim().toLowerCase()).filter(Boolean))];
            if(typeof args.note==='string')row.note=args.note.trim();
          }
          return providerCatalog();
        }
        case 'list_antigravity_provider_recycled_accounts':return recycledProviders.map(({id,deleted_at,card})=>({id,deleted_at,account_id:card.id,email:card.name}));
        case 'restore_antigravity_provider_recycled_account':{
          const i=recycledProviders.findIndex(r=>r.id===args.recycleId);
          if(i<0)throw Error('AG_PROVIDER_MISSING');
          agProviders.push(recycledProviders.splice(i,1)[0].card);
          return;
        }
        case 'delete_antigravity_provider_recycled_accounts':{
          for(let i=recycledProviders.length-1;i>=0;i--)if(args.recycleIds.includes(recycledProviders[i].id))recycledProviders.splice(i,1);
          return;
        }
        case 'antigravity_provider_launch':{
          const row=agProviders.find(p=>p.id===args.id);
          if(!row)throw Error('AG_PROVIDER_MISSING');
          if(args.enable)row.lastSwitchedAt=now();
          configuredProvider=args.enable?structuredClone(row):null;
          return providerCatalog();
        }
        case 'list_accounts':return structuredClone(gravity);
        case 'get_current_account':return structuredClone(gravity.find(a=>a.id===activeAg)||null);
        case 'add_account':case 'complete_oauth_login':{const a=agAccount(gravity.length+1);gravity.push(a);return a;}
        case 'prepare_oauth_url':case 'start_oauth_login':throw Error('本地演示不会打开真实授权页面。');
        case 'fetch_account_quota':return structuredClone(gravity.find(a=>a.id===args.accountId)||null);
        case 'refresh_all_quotas':return {total:gravity.length,success:gravity.length,failed:0,details:[]};
        case 'switch_antigravity_account_from_dialog':case 'set_current_account':case 'switch_account':{const account=gravity.find(a=>a.id===args.accountId);if(!account)throw Error('未找到示例账号');activeAg=account.id;configuredProvider=null;account.last_switched_at=now();return cmd.endsWith('from_dialog')?{account,sshResults:[],sshError:false,launchError:null}:account;}
        case 'get_display_groups':return [];
        case 'load_account_groups':case 'load_platform_account_groups':return '[]';
        case 'get_group_settings':return {groups:{},groupNames:{},groupOrder:[],modelGroups:{}};
        case 'get_antigravity_quota_capsule_sync_status':return {enabled:false,active:false};
        case 'antigravity_read_cached_usage_overview':return null;
        case 'antigravity_get_token_usage_settings':return usageBundle().settings;
        case 'antigravity_sync_token_usage':case 'antigravity_query_token_usage':return usageBundle();
        case 'antigravity_cli_install_status':return {installed:false,available:false};
        case 'wakeup_get_default_transport_mode':return 'acp';
        case 'wakeup_load_state':case 'wakeup_initialize_state':return settings;
        case 'wakeup_verification_load_state':return {batches:[],records:[]};
        case 'fetch_available_models':return [];
        case 'codex_wakeup_get_overview':return {runtime:{available:false},state:settings};
        case 'list_ssh_servers':return {servers:[],selected_server_ids:[]};
        case 'announcement_get_sponsor_module':return {sponsorModule:null};
        case 'load_platform_account_group_snapshot':case 'load_account_group_snapshot':return {groups:[],accountGroupMap:{},data:'[]',revision:1};
        case 'authorization_list_browsers':return [];
      }
      if(cmd.startsWith('plugin:'))return null;
      if(cmd.includes('quick_config'))return {experimental_model_catalog_models:[],experimental_model_catalog_enabled:false};
      if(cmd.includes('local_access')&&cmd.includes('state'))return state();
      if(cmd.includes('load_history')||cmd.includes('switch_history'))return history();
      if(cmd.includes('instance_defaults'))return {defaultUserDataDir:'demo',defaultInstanceId:'default'};
      if(cmd.startsWith('list_')||cmd.includes('_list')||cmd.includes('get_all_')||/_(accounts|instances|providers|groups)$/.test(cmd))return [];
      if(/^(launch_|start_|switch_|open_|install_|send_|trigger_|export_|import_|wakeup_verification_run|antigravity_cli_install_start)/.test(cmd))throw Error('本地预览不执行此系统操作。');
      if(cmd.includes('setting')||cmd.includes('config')||cmd.includes('preferences')||cmd.includes('_layout'))return {};
      return null;
    }};
  document.addEventListener('DOMContentLoaded',()=>{document.title='big Tools · 本地实时预览';});
})();
