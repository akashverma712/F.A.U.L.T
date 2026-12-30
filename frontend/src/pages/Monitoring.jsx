import { useState } from 'react'
import { Activity, Cpu, MemoryStick, Network, RefreshCw } from 'lucide-react'
import SectionHeader from '../components/SectionHeader.jsx'
import StatCard from '../components/StatCard.jsx'
import ChartPanel from '../components/ChartPanel.jsx'
import { metricData } from '../data/mockData.js'

export default function Monitoring() {
  const [updated,setUpdated] = useState('just now')
  return <div><SectionHeader eyebrow="Observability" title="Live monitoring" description="Inspect infrastructure signals and resource utilization." action={<button className="btn-secondary" onClick={()=>setUpdated('just now')}><RefreshCw size={14}/> Refresh</button>}/>
    <div className="mb-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-4"><StatCard label="Average CPU" value="42.6%" icon={Cpu} tone="cyan" note="Across 3 connected agents"/><StatCard label="Average memory" value="55.2%" icon={MemoryStick} tone="amber" note="Across 3 connected agents"/><StatCard label="P95 latency" value="142 ms" icon={Activity} tone="green" note="Payment API"/><StatCard label="Network throughput" value="84 Mbps" icon={Network} tone="cyan" note="Inbound + outbound"/></div>
    <div className="mb-5 grid gap-5 xl:grid-cols-2"><ChartPanel title="CPU utilization" subtitle="Agent fleet · percentage" data={metricData} dataKey="cpu" color="#56d7ed"/><ChartPanel title="Memory utilization" subtitle="Agent fleet · percentage" data={metricData} dataKey="memory" color="#a78bfa"/></div>
    <ChartPanel title="Request latency" subtitle="Payment API · milliseconds" data={metricData} dataKey="latency" color="#f3bd62" unit=" ms"/>
    <p className="mt-3 text-right mono text-[10px] text-slate-600">Last refreshed {updated} · Demo telemetry</p>
  </div>
}
