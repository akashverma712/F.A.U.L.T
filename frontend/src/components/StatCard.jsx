export default function StatCard({ label, value, change, icon: Icon, tone = 'cyan', note }) {
  const tones = {
    cyan: 'bg-cyan-300/10 text-cyan-300',
    green: 'bg-emerald-300/10 text-emerald-300',
    amber: 'bg-amber-300/10 text-amber-300',
    red: 'bg-rose-300/10 text-rose-300',
  }
  return <div className="panel p-4 sm:p-5">
    <div className="flex items-start justify-between">
      <p className="text-xs font-bold text-slate-400">{label}</p>
      <div className={`rounded-lg p-2 ${tones[tone]}`}><Icon size={17} /></div>
    </div>
    <div className="mt-4 flex items-end justify-between gap-2">
      <div>
        <p className="text-2xl font-extrabold tracking-tight text-slate-100">{value}</p>
        <p className="mt-1 text-[11px] text-slate-500">{note || change}</p>
      </div>
      {change && <span className="text-[10px] font-bold text-emerald-300">{change}</span>}
    </div>
  </div>
}
