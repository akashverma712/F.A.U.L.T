import { useState } from 'react'
import { ShieldCheck, RefreshCw, RotateCcw, Search } from 'lucide-react'
import SectionHeader from '../components/SectionHeader.jsx'
import StatusBadge from '../components/StatusBadge.jsx'

const seed = [
  {id:'RCV-0192',experiment:'Checkout pod termination',target:'checkout-prod',status:'Completed',started:'Today, 10:42:18',finished:'10:42:24',message:'Service restored successfully'},
  {id:'RCV-0191',experiment:'Worker CPU saturation',target:'worker-pool',status:'Failed',started:'Yesterday, 18:12:01',finished:'18:12:55',message:'Recovery command timed out'},
  {id:'RCV-0190',experiment:'Cache pressure test',target:'redis-cluster',status:'Completed',started:'Yesterday, 16:08:11',finished:'16:08:16',message:'Target returned to baseline'},
]
export default function Recovery() {
  const [items,setItems] = useState(seed)
  const [query,setQuery] = useState('')
  const retry = id => setItems(prev=>prev.map(x=>x.id===id?{...x,status:'Pending',message:'Retry queued in demo UI'}:x))
  const filtered = items.filter(x=>`${x.id} ${x.experiment} ${x.target}`.toLowerCase().includes(query.toLowerCase()))
  return <div><SectionHeader eyebrow="Resilience operations" title="Recovery center" description="Track cleanup and recovery operations after fault execution." action={<button className="btn-secondary" onClick={()=>setItems(seed)}><RefreshCw size={14}/> Refresh</button>}/>
    <div className="mb-5 grid gap-3 sm:grid-cols-3"><div className="panel p-4"><p className="eyebrow">Total recoveries</p><p className="mt-2 text-2xl font-extrabold">{items.length.toString().padStart(2,'0')}</p></div><div className="panel p-4"><p className="eyebrow">Successful</p><p className="mt-2 text-2xl font-extrabold text-emerald-300">{items.filter(x=>x.status==='Completed').length.toString().padStart(2,'0')}</p></div><div className="panel p-4"><p className="eyebrow">Needs review</p><p className="mt-2 text-2xl font-extrabold text-rose-300">{items.filter(x=>x.status==='Failed').length.toString().padStart(2,'0')}</p></div></div>
    <div className="panel overflow-hidden"><div className="border-b border-line p-4"><div className="relative max-w-sm"><Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500"/><input className="field pl-9 text-xs" placeholder="Search recovery operations..." value={query} onChange={e=>setQuery(e.target.value)}/></div></div><div className="divide-y divide-line">{filtered.map(x=><div key={x.id} className="flex flex-col gap-4 p-5 lg:flex-row lg:items-center"><div className="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-emerald-300/10 text-emerald-300"><ShieldCheck size={19}/></div><div className="min-w-0 flex-1"><div className="flex flex-wrap items-center gap-2"><p className="text-sm font-extrabold">{x.experiment}</p><StatusBadge status={x.status}/></div><p className="mono mt-1 text-[10px] text-slate-500">{x.id} · {x.target}</p><p className="mt-2 text-xs text-slate-400">{x.message}</p></div><div className="text-[10px] text-slate-500"><p>Started <span className="text-slate-300">{x.started}</span></p><p className="mt-1">Finished <span className="text-slate-300">{x.finished}</span></p></div>{x.status==='Failed'&&<button onClick={()=>retry(x.id)} className="btn-secondary"><RotateCcw size={13}/> Retry</button>}</div>)}</div>{filtered.length===0&&<p className="p-10 text-center text-xs text-slate-500">No recovery operations found.</p>}</div>
  </div>
}
