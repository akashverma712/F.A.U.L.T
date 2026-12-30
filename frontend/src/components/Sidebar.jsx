import { NavLink } from 'react-router-dom'
import {
  Activity, Boxes, RadioTower, Zap, HeartPulse, History, ChartNoAxesCombined,
  Settings, ShieldCheck, ChevronLeft, ChevronRight, X, Command,
} from 'lucide-react'

const mainLinks = [
  { to: '/', label: 'Overview', icon: Activity },
  { to: '/experiments', label: 'Experiments', icon: Boxes, count: '04' },
  { to: '/agents', label: 'Agents', icon: RadioTower },
  { to: '/faults', label: 'Fault injection', icon: Zap },
]
const opsLinks = [
  { to: '/monitoring', label: 'Live monitoring', icon: HeartPulse },
  { to: '/recovery', label: 'Recovery center', icon: ShieldCheck },
  { to: '/history', label: 'Execution history', icon: History },
  { to: '/analytics', label: 'Analytics', icon: ChartNoAxesCombined },
]
export default function Sidebar({ collapsed, setCollapsed, mobileOpen, setMobileOpen }) {
  const linkClass = ({ isActive }) => `nav-link ${isActive ? 'active' : ''}`
  return <>
    {mobileOpen && <button aria-label="Close navigation" onClick={() => setMobileOpen(false)} className="fixed inset-0 z-40 bg-black/70 lg:hidden" />}
    <aside className={`fixed inset-y-0 left-0 z-50 flex w-[250px] flex-col border-r border-line bg-[#0d1118] transition-all duration-200 lg:translate-x-0 ${mobileOpen ? 'translate-x-0' : '-translate-x-full'} ${collapsed ? 'lg:w-[78px]' : 'lg:w-[250px]'}`}>
      <div className="flex h-[72px] items-center justify-between border-b border-line px-5">
        <div className="flex items-center gap-3 overflow-hidden">
          <div className="grid h-9 w-9 shrink-0 place-items-center rounded-xl border border-cyan-300/30 bg-cyan-300/10 text-cyan-300"><Command size={19} /></div>
          {!collapsed && <div className="leading-tight"><p className="text-[15px] font-extrabold tracking-[.16em] text-white">FAULTLINE</p><p className="mt-1 text-[9px] font-bold tracking-[.16em] text-slate-500">CHAOS CONTROL</p></div>}
        </div>
        <button onClick={() => setMobileOpen(false)} className="text-slate-500 lg:hidden"><X size={18} /></button>
      </div>
      <div className="px-3 pt-6">
        {!collapsed && <p className="eyebrow mb-2 px-2">Workspace</p>}
        {mainLinks.map(({ to, label, icon: Icon, count }) => <NavLink key={to} to={to} end={to === '/'} onClick={() => setMobileOpen(false)} className={linkClass} title={label}>
          <Icon size={17} className="shrink-0" /><span className={`flex-1 ${collapsed ? 'lg:hidden' : ''}`}>{label}</span>
          {count && !collapsed && <span className="mono text-[10px] text-slate-500">{count}</span>}
        </NavLink>)}
        {!collapsed && <p className="eyebrow mb-2 mt-8 px-2">Operations</p>}
        {opsLinks.map(({ to, label, icon: Icon }) => <NavLink key={to} to={to} onClick={() => setMobileOpen(false)} className={linkClass} title={label}>
          <Icon size={17} className="shrink-0" /><span className={collapsed ? 'lg:hidden' : ''}>{label}</span>
        </NavLink>)}
      </div>
      <div className="mt-auto p-3">
        <NavLink to="/settings" onClick={() => setMobileOpen(false)} className={linkClass}><Settings size={17} /><span className={collapsed ? 'lg:hidden' : ''}>Settings</span></NavLink>
        <div className="mt-3 rounded-xl border border-line bg-[#111923] p-3">
          <div className="flex items-center gap-2"><span className="h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_10px_#4bd4a0]" />{!collapsed && <span className="text-[11px] font-bold text-emerald-300">Control plane online</span>}</div>
          {!collapsed && <p className="mono mt-2 text-[10px] text-slate-500">v0.1.0 · local environment</p>}
        </div>
        <button onClick={() => setCollapsed(!collapsed)} className="mt-3 hidden w-full items-center justify-center rounded-lg border border-line py-2 text-slate-500 hover:bg-white/5 lg:flex">
          {collapsed ? <ChevronRight size={16} /> : <><ChevronLeft size={16} /><span className="ml-2 text-xs">Collapse sidebar</span></>}
        </button>
      </div>
    </aside>
  </>
}
