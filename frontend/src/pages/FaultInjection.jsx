import { useState } from 'react'
import { Zap, Flame, Network, Cpu, MemoryStick, Server, ShieldAlert, Play } from 'lucide-react'
import SectionHeader from '../components/SectionHeader.jsx'

const scenarios = [
  { name:'CPU stress', desc:'Increase CPU utilization on a selected agent.', icon:Cpu, level:'Moderate', unit:'CPU load', value:'80%' },
  { name:'Memory pressure', desc:'Consume memory to validate application resilience.', icon:MemoryStick, level:'High', unit:'Memory usage', value:'70%' },
  { name:'Network latency', desc:'Introduce controlled latency between services.', icon:Network, level:'Moderate', unit:'Added latency', value:'250 ms' },
  { name:'Packet loss', desc:'Simulate unreliable network communication.', icon:Zap, level:'High', unit:'Packet loss', value:'5%' },
  { name:'Process termination', desc:'Terminate a selected process and observe recovery.', icon:Flame, level:'Critical', unit:'Target', value:'Process' },
  { name:'Service disruption', desc:'Simulate temporary service unavailability.', icon:Server, level:'Critical', unit:'Target', value:'Service' },
]
export default function FaultInjection() {
  const [selected,setSelected] = useState(scenarios[0].name)
  const [target,setTarget] = useState('worker-node-01')
  const [duration,setDuration] = useState('60')
  const [ack,setAck] = useState(false)
  const [notice,setNotice] = useState('')
  const active = scenarios.find(x=>x.name===selected)
  const launch = () => { if(!ack){setNotice('Please acknowledge the safety notice before continuing.');return} setNotice('Demo only: scenario configuration validated. No infrastructure command was executed.') }
  return <div>
    <SectionHeader eyebrow="Controlled failure scenarios" title="Fault injection" description="Configure failure conditions to validate system resilience."/>
    <div className="mb-5 flex gap-3 rounded-xl border border-amber-400/20 bg-amber-400/5 p-4"><ShieldAlert className="shrink-0 text-amber-300" size={19}/><div><p className="text-xs font-extrabold text-amber-200">Safety first</p><p className="mt-1 text-[11px] leading-relaxed text-amber-100/60">Only run experiments against infrastructure you own or are authorized to test. Start in staging, define blast-radius limits and verify recovery before production use.</p></div></div>
    <div className="grid gap-5 xl:grid-cols-[1.3fr_1fr]"><div><p className="eyebrow mb-3">Choose a fault scenario</p><div className="grid gap-3 sm:grid-cols-2">{scenarios.map(s=>{const Icon=s.icon;return <button key={s.name} onClick={()=>{setSelected(s.name);setNotice('')}} className={`rounded-xl border p-4 text-left transition ${selected===s.name?'border-cyan-300/50 bg-cyan-300/[.07]':'border-line bg-panel hover:border-slate-600'}`}><div className="flex items-center justify-between"><div className={`rounded-lg p-2 ${selected===s.name?'bg-cyan-300/15 text-cyan-300':'bg-[#0b1017] text-slate-400'}`}><Icon size={17}/></div><span className={`text-[9px] font-extrabold uppercase tracking-wider ${s.level==='Critical'?'text-rose-300':s.level==='High'?'text-amber-300':'text-cyan-300'}`}>{s.level}</span></div><h3 className="mt-4 text-sm font-extrabold">{s.name}</h3><p className="mt-1 text-[11px] leading-relaxed text-slate-500">{s.desc}</p></button>})}</div></div>
    <div className="panel h-fit p-5"><p className="eyebrow">Scenario configuration</p><h3 className="mt-2 text-lg font-extrabold">{active.name}</h3><p className="mt-1 text-xs text-slate-500">{active.desc}</p><div className="mt-5 space-y-4"><label className="block"><span className="mb-1.5 block text-xs font-bold text-slate-400">Target agent</span><select className="field text-xs" value={target} onChange={e=>setTarget(e.target.value)}>{['worker-node-01','worker-node-02','staging-agent-01'].map(x=><option key={x}>{x}</option>)}</select></label><label className="block"><span className="mb-1.5 block text-xs font-bold text-slate-400">Duration (seconds)</span><input className="field text-xs" type="number" min="5" max="600" value={duration} onChange={e=>setDuration(e.target.value)}/></label><div className="flex items-center justify-between rounded-lg bg-[#0b1017] p-3"><span className="text-xs text-slate-400">{active.unit}</span><span className="mono text-xs font-bold text-cyan-300">{active.value}</span></div><label className="flex items-start gap-2 text-[11px] leading-relaxed text-slate-400"><input type="checkbox" checked={ack} onChange={e=>setAck(e.target.checked)} className="mt-0.5 accent-cyan-300"/>I understand this can affect service availability and I have authorization to test the selected target.</label><button onClick={launch} className="btn-primary w-full"><Play size={14}/> Validate scenario</button>{notice&&<p className="rounded-lg border border-cyan-300/20 bg-cyan-300/5 p-3 text-[11px] leading-relaxed text-cyan-200">{notice}</p>}</div></div></div>
  </div>
}
