import { useState } from 'react'
import { Download, Search, CalendarDays } from 'lucide-react'
import SectionHeader from '../components/SectionHeader.jsx'
import StatusBadge from '../components/StatusBadge.jsx'
import { initialExperiments } from '../data/mockData.js'

export default function History({experiments}) {
  const [query,setQuery]=useState('')
  const rows=experiments.filter(x=>x.status!=='Running'&&`${x.name} ${x.id} ${x.target}`.toLowerCase().includes(query.toLowerCase()))
  const exportCsv=()=>{const csv=['id,name,target,type,status,duration',...rows.map(x=>[x.id,x.name,x.target,x.type,x.status,x.duration].map(v=>`"${String(v).replaceAll('"','""')}"`).join(','))].join('\n');const url=URL.createObjectURL(new Blob([csv],{type:'text/csv'}));const a=document.createElement('a');a.href=url;a.download='faultline-experiment-history.csv';a.click();URL.revokeObjectURL(url)}
  return <div><SectionHeader eyebrow="Audit trail" title="Execution history" description="Review completed and failed experiments across your workspace." action={<button onClick={exportCsv} className="btn-secondary"><Download size={14}/> Export CSV</button>}/>
    <div className="panel overflow-hidden"><div className="flex flex-col justify-between gap-3 border-b border-line p-4 sm:flex-row"><div className="relative max-w-sm flex-1"><Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500"/><input className="field pl-9 text-xs" placeholder="Search execution history..." value={query} onChange={e=>setQuery(e.target.value)}/></div><div className="flex items-center gap-2 text-xs text-slate-500"><CalendarDays size={14}/> All time</div></div><div className="overflow-x-auto"><table className="w-full min-w-[700px] text-left"><thead><tr className="eyebrow border-b border-line"><th className="px-5 py-4">Experiment</th><th className="px-3 py-4">Target</th><th className="px-3 py-4">Type</th><th className="px-3 py-4">Status</th><th className="px-5 py-4">Duration</th></tr></thead><tbody>{rows.map(x=><tr key={x.id} className="table-row text-xs"><td className="px-5 py-4"><p className="font-bold text-slate-200">{x.name}</p><p className="mono mt-1 text-[10px] text-slate-500">{x.id}</p></td><td className="px-3 py-4 text-slate-400">{x.target}</td><td className="px-3 py-4 text-slate-400">{x.type}</td><td className="px-3 py-4"><StatusBadge status={x.status}/></td><td className="mono px-5 py-4 text-slate-400">{x.duration}</td></tr>)}</tbody></table>{rows.length===0&&<p className="p-10 text-center text-xs text-slate-500">No history found.</p>}</div></div>
  </div>
}
