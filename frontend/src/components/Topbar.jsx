import { Bell, Search, Menu, ChevronDown, CircleHelp } from 'lucide-react'
export default function Topbar({ onMenu }) {
  return <header className="sticky top-0 z-30 flex h-[72px] items-center justify-between border-b border-line bg-bg/90 px-4 backdrop-blur-xl sm:px-7">
    <div className="flex items-center gap-3">
      <button onClick={onMenu} className="rounded-lg border border-line p-2 text-slate-400 lg:hidden"><Menu size={18} /></button>
      <div className="hidden items-center gap-2 text-xs text-slate-500 sm:flex"><span>Workspace</span><span>/</span><span className="font-bold text-slate-200">Control center</span></div>
      <div className="sm:hidden text-sm font-bold text-slate-200">Control center</div>
    </div>
    <div className="flex items-center gap-2 sm:gap-3">
      <div className="hidden h-9 w-56 items-center gap-2 rounded-lg border border-line bg-panel px-3 md:flex"><Search size={14} className="text-slate-500" /><span className="flex-1 text-xs text-slate-500">Search anything...</span><kbd className="rounded border border-line px-1.5 py-0.5 text-[9px] text-slate-500">⌘ K</kbd></div>
      <button className="rounded-lg border border-line p-2 text-slate-400 hover:text-white"><CircleHelp size={17} /></button>
      <button className="relative rounded-lg border border-line p-2 text-slate-400 hover:text-white"><Bell size={17} /><span className="absolute right-1.5 top-1.5 h-1.5 w-1.5 rounded-full bg-cyan-300" /></button>
      <div className="ml-1 flex items-center gap-2 border-l border-line pl-3">
        <div className="grid h-8 w-8 place-items-center rounded-full bg-gradient-to-br from-cyan-300 to-blue-500 text-xs font-black text-slate-950">A</div>
        <div className="hidden leading-tight sm:block"><p className="text-xs font-bold text-slate-200">Admin</p><p className="mt-1 text-[10px] text-slate-500">Workspace owner</p></div>
        <ChevronDown size={13} className="hidden text-slate-500 sm:block" />
      </div>
    </div>
  </header>
}
