import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
export default function ChartPanel({ title = 'Infrastructure load', subtitle = 'Resource utilization across connected agents', data, dataKey = 'cpu', color = '#56d7ed', unit = '%' }) {
  return <div className="panel min-w-0 p-5">
    <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
      <div><h3 className="text-sm font-extrabold text-slate-100">{title}</h3><p className="mt-1 text-[11px] text-slate-500">{subtitle}</p></div>
      <div className="rounded-lg border border-line bg-[#0b1017] px-2.5 py-1.5 text-[10px] text-slate-400">Last 45 minutes <span className="ml-1 text-cyan-300">⌄</span></div>
    </div>
    <div className="h-[230px] w-full">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={{ top: 8, right: 8, left: -20, bottom: 0 }}>
          <defs><linearGradient id={`fill-${dataKey}`} x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stopColor={color} stopOpacity={0.22} /><stop offset="95%" stopColor={color} stopOpacity={0} /></linearGradient></defs>
          <CartesianGrid stroke="#26303d" strokeDasharray="3 5" vertical={false} />
          <XAxis dataKey="time" tick={{ fill: '#718096', fontSize: 10 }} axisLine={false} tickLine={false} />
          <YAxis tick={{ fill: '#718096', fontSize: 10 }} axisLine={false} tickLine={false} unit={unit} />
          <Tooltip contentStyle={{ background: '#111923', border: '1px solid #2a3544', borderRadius: 8, color: '#e8eef5', fontSize: 11 }} />
          <Area type="monotone" dataKey={dataKey} stroke={color} strokeWidth={2} fill={`url(#fill-${dataKey})`} />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  </div>
}
