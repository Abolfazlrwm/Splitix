import React, { useEffect, useState } from 'react';
import { Events } from '@wailsio/runtime';
import { AppService } from '../../../bindings/changeme';
import type { Settings } from '../../../bindings/changeme/internal/storage/models';
import type { ZeltunStats } from '../../../bindings/changeme/internal/tun/models';
import { Cpu, Shield } from '../../icons';
import { formatBytes } from '../../utils/formatters';

interface TunSettingsTabProps {
  settings: Settings;
  connected: boolean;
  mode: string;
  isActive?: boolean;
  onSwitchToTun: () => void;
  onUpdateSettings: (patch: Partial<Settings>) => Promise<unknown> | void;
}
const options: Array<{key: keyof Settings; title: string; detail: string}> = [
  {key:'zeltunBypassLan', title:'Direct local network', detail:'Keep captured private-network traffic direct.'},
  {key:'zeltunCleanDns', title:'Intercept routed DNS', detail:'Resolve captured port 53 queries using the primary resolver. Local DNS stubs and encrypted DNS may bypass this.'},
  {key:'zeltunBlockIpv6', title:'Reject captured IPv6', detail:'Prevent captured IPv6 connections from using the tunnel or direct outbound.'},
  {key:'zeltunBlockQuic', title:'Block captured QUIC', detail:'Reject UDP port 443; some applications may fall back to TCP.'},
  {key:'zeltunStrictLeak', title:'Strict route', detail:'Use sing-box strict routing. This is not a persistent kill switch.'},
  {key:'zeltunSniSniff', title:'Protocol sniffing', detail:'Inspect connection metadata to improve routing decisions.'},
];
export const TunSettingsTab: React.FC<TunSettingsTabProps> = React.memo(({settings, connected, mode, isActive=true, onSwitchToTun, onUpdateSettings}) => {
  const running = connected && (mode==='tun'||mode==='upstream');
  const [stats,setStats] = useState<ZeltunStats|null>(null);
  useEffect(()=>{
    if(!running||!isActive){setStats(null);return;}
    let active=true;
    AppService.GetTunStats().then(s=>{if(active)setStats(s);}).catch(()=>{});
    const unsubscribe=Events.On('tun:stats',(event:any)=>{if(active&&event?.data)setStats(event.data);});
    return()=>{active=false;unsubscribe();};
  },[running,isActive]);
  return <section className="flex-1 min-h-0 overflow-y-auto no-scrollbar p-4 space-y-3">
    <div className="flex items-center justify-between gap-2">
      <h2 className="text-sm font-semibold text-white flex items-center gap-2"><Cpu className="w-4 h-4 text-teal-300"/> Linux TUN</h2>
      <span className="text-[9px] font-mono uppercase tracking-wider rounded-full px-2 py-1 bg-teal-400/10 border border-teal-400/20 text-teal-300">Native engine</span>
    </div>
    <div className="modern-surface rounded-2xl p-4 border border-white/10 space-y-3">
      <div className="flex items-center justify-between gap-2">
        <div><p className="text-sm font-semibold text-white">sing-box</p><p className="text-[10px] text-zinc-400 mt-1">Linux TUN · nftables · process routing</p></div>
        <span className={running?'text-teal-300 text-[10px]':'text-zinc-400 text-[10px]'}>{running?'Active':'Idle'}</span>
      </div>
      <div className="text-[10px] text-zinc-400 leading-relaxed">The installed network helper requests administrator authorization when connecting. The desktop app stays unprivileged.</div>
      {!running && mode==='core' && <button type="button" onClick={onSwitchToTun} className="w-full py-2 rounded-xl border border-teal-400/25 bg-teal-400/10 text-xs font-medium text-teal-300">Select TUN mode</button>}
      {running&&stats?.isRunning===1&&<div className="grid grid-cols-2 gap-2 border-t border-white/10 pt-2">
        <div className="bg-white/[0.04] rounded-lg p-2"><p className="text-[9px] text-zinc-400">TUN received</p><p className="text-xs font-mono text-white">{formatBytes(stats.rxBytes)}</p></div>
        <div className="bg-white/[0.04] rounded-lg p-2"><p className="text-[9px] text-zinc-400">TUN transmitted</p><p className="text-xs font-mono text-white">{formatBytes(stats.txBytes)}</p></div>
      </div>}
    </div>
    <div className="modern-surface rounded-2xl p-3 border border-white/10">
      <div className="flex items-center justify-between gap-2 mb-2"><span className="text-xs font-semibold">Interface MTU</span><span className="text-xs font-mono text-teal-300">{settings.tunMtu || 1500}</span></div>
      <div className="grid grid-cols-4 gap-1">{[1280,1400,1500,9000].map(mtu=><button type="button" key={mtu} onClick={()=>void onUpdateSettings({tunMtu:mtu})} className={`rounded-lg p-2 text-[10px] border ${settings.tunMtu===mtu?'border-teal-400/40 bg-teal-400/10 text-teal-200':'border-white/10 text-zinc-400 hover:text-white'}`}>{mtu}</button>)}</div>
    </div>
    <div className="modern-surface rounded-2xl border border-white/10 px-3">
      <div className="py-3 flex items-center gap-2 text-xs font-semibold text-white"><Shield className="w-4 h-4 text-teal-300"/>Routing options</div>
      {options.map(o=><div key={o.key} className="flex items-center gap-3 justify-between border-t border-white/10 py-3">
        <div className="flex-1 min-w-0"><p className="text-[11px] font-medium text-zinc-200">{o.title}</p><p className="text-[10px] text-zinc-400 mt-1 leading-relaxed">{o.detail}</p></div>
        <button type="button" role="switch" aria-label={o.title} aria-checked={Boolean(settings[o.key])} onClick={()=>void onUpdateSettings({[o.key]:!settings[o.key]} as Partial<Settings>)} className={`h-5 w-9 shrink-0 rounded-full border relative transition-colors ${settings[o.key]?'bg-teal-400/25 border-teal-300/50':'bg-zinc-800 border-white/10'}`}><span className={`absolute top-0.5 h-3.5 w-3.5 rounded-full transition-transform ${settings[o.key]?'left-0.5 translate-x-4 bg-teal-300':'left-0.5 bg-zinc-400'}`}/></button>
      </div>)}
    </div>
    <p className="text-[10px] text-zinc-400 leading-relaxed px-1">Settings and app routes apply on the next connection. Legacy Zeltun-specific tuning, per-app DNS, MSS clamp, and persistent kill switch are not supported.</p>
  </section>;
});
TunSettingsTab.displayName='TunSettingsTab';
