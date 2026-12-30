const styles = {
  Healthy: 'text-emerald-300 bg-emerald-400/10 border-emerald-400/20',
  Running: 'text-cyan-300 bg-cyan-400/10 border-cyan-400/20',
  Completed: 'text-emerald-300 bg-emerald-400/10 border-emerald-400/20',
  Degraded: 'text-amber-300 bg-amber-400/10 border-amber-400/20',
  Failed: 'text-rose-300 bg-rose-400/10 border-rose-400/20',
  Offline: 'text-slate-400 bg-slate-400/10 border-slate-400/20',
  Pending: 'text-amber-300 bg-amber-400/10 border-amber-400/20',
  Cancelled: 'text-slate-400 bg-slate-400/10 border-slate-400/20',
}
export default function StatusBadge({ status }) {
  return <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[10px] font-extrabold tracking-wide ${styles[status] || styles.Pending}`}>
    <span className={`h-1.5 w-1.5 rounded-full ${status === 'Running' || status === 'Healthy' ? 'bg-current' : 'bg-current opacity-70'}`} />
    {status}
  </span>
}
