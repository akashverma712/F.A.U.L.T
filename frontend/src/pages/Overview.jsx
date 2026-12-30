import { useState } from 'react'
import { Activity, RadioTower, FlaskConical, ShieldCheck, ArrowUpRight, Plus, Clock3, Zap, Server, CircleDot } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Area, AreaChart, ResponsiveContainer, Tooltip } from 'recharts'
import SectionHeader from '../components/SectionHeader.jsx'
import StatCard from '../components/StatCard.jsx'
import StatusBadge from '../components/StatusBadge.jsx'
import ChartPanel from '../components/ChartPanel.jsx'
import { activities, agents, initialExperiments, metricData } from '../data/mockData.js'

export default function Overview({ experiments }) {
  const running = experiments.filter(x => x.status === 'Running').length
  const completed = experiments.filter(x => x.status === 'Completed').length
  return <div>
    <SectionHeader eyebrow="Tuesday, December 30, 2026 · System overview" title="Good afternoon, Admin" description="Here's what's happening across your faultline environment."
      action={<Link to="/experiments" className="btn-primary"><Plus size={15} /> New experiment</Link>} />
    <div className="mb-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <StatCard label="Active experiments" value={String(running).padStart(2,'0')} change="Live now" icon={FlaskConical} tone="cyan" note="Across all environments" />
      <StatCard label="Connected agents" value="03 / 04" change="75% online" icon={RadioTower} tone="green" note="1 agent requires attention" />
      <StatCard label="Experiments completed" value={String(completed + 128)} change="+12.8%" icon={Activity} tone="green" note="All-time executions" />
      <StatCard label="Recovery success rate" value="98.4%" change="+2.4%" icon={ShieldCheck} tone="amber" note="Across last 30 days" />
    </div>
    <div className="mb-5 grid gap-5 xl:grid-cols-[1.65fr_1fr]">
      <ChartPanel data={metricData} />
      <div className="panel p-5">
        <div className="mb-5 flex items-center justify-between"><div><h3 className="text-sm font-extrabold">Environment health</h3><p className="mt-1 text-[11px] text-slate-500">Current infrastructure status</p></div><span className="rounded-lg bg-emerald-400/10 px-2 py-1 text-[10px] font-bold text-emerald-300">Operational</span></div>
        <div className="grid-bg relative grid place-items-center overflow-hidden rounded-xl border border-line bg-[#0b1017] py-7">
          <div className="absolute h-44 w-44 rounded-full border border-cyan-300/10" /><div className="absolute h-32 w-32 rounded-full border border-cyan-300/10" />
          <div className="relative grid h-16 w-16 place-items-center rounded-2xl border border-cyan-300/30 bg-cyan-300/10 text-cyan-300 shadow-[0_0_35px_rgba(86,215,237,.13)]"><Activity size={27} /></div>
          <p className="relative mt-4 text-xl font-extrabold">98.4%</p><p className="relative mt-1 text-[10px] text-slate-500">System reliability score</p>
        </div>
        <div className="mt-4 space-y-3">
          {[['Control plane','Operational','bg-emerald-400'],['Agent network','Degraded','bg-amber-400'],['Recovery engine','Operational','bg-emerald-400']].map(([a,b,c])=><div key={a} className="flex items-center justify-between text-xs"><div className="flex items-center gap-2 text-slate-400"><span className={`h-1.5 w-1.5 rounded-full ${c}`} />{a}</div><span className={b==='Degraded'?'text-amber-300':'text-emerald-300'}>{b}</span></div>)}
        </div>
      </div>
    </div>
    <div className="grid gap-5 xl:grid-cols-[1.45fr_1fr]">
      <div className="panel overflow-hidden">
        <div className="flex items-center justify-between border-b border-line px-5 py-4"><div><h3 className="text-sm font-extrabold">Recent experiments</h3><p className="mt-1 text-[11px] text-slate-500">Latest activity from your workspace</p></div><Link to="/experiments" className="flex items-center gap-1 text-[11px] font-bold text-cyan-300">View all <ArrowUpRight size={13}/></Link></div>
        <div className="overflow-x-auto"><table className="w-full min-w-[560px] text-left"><thead><tr className="eyebrow"><th className="px-5 py-3">Experiment</th><th className="px-3 py-3">Target</th><th className="px-3 py-3">Status</th><th className="px-5 py-3">Duration</th></tr></thead><tbody>{experiments.slice(0,4).map(e=><tr key={e.id} className="table-row text-xs"><td className="px-5 py-4"><p className="font-bold text-slate-200">{e.name}</p><p className="mono mt-1 text-[10px] text-slate-500">{e.id}</p></td><td className="px-3 py-4 text-slate-400">{e.target}</td><td className="px-3 py-4"><StatusBadge status={e.status}/></td><td className="mono px-5 py-4 text-slate-400">{e.duration}</td></tr>)}</tbody></table></div>
      </div>
      <div className="panel p-5">
        <div className="mb-5 flex items-center justify-between"><div><h3 className="text-sm font-extrabold">Activity stream</h3><p className="mt-1 text-[11px] text-slate-500">Recent system events</p></div><button className="text-slate-500"><Clock3 size={16}/></button></div>
        <div className="space-y-5">{activities.map((a,i)=><div className="flex gap-3" key={i}><div className={`mt-1 h-2 w-2 shrink-0 rounded-full ${a.tone==='cyan'?'bg-cyan-300':a.tone==='green'?'bg-emerald-300':a.tone==='amber'?'bg-amber-300':'bg-rose-300'}`} /><div className="min-w-0 flex-1"><p className="text-xs font-bold text-slate-200">{a.title}</p><p className="mt-1 text-[11px] leading-relaxed text-slate-500">{a.detail}</p><p className="mono mt-1.5 text-[9px] text-slate-600">{a.time}</p></div></div>)}</div>
      </div>
    </div>
  </div>
}
