import { X } from 'lucide-react'
export default function Modal({ open, onClose, title, children }) {
  if (!open) return null
  return <div className="fixed inset-0 z-[80] grid place-items-center bg-black/70 p-4 backdrop-blur-sm" onMouseDown={onClose}>
    <div className="w-full max-w-lg rounded-2xl border border-line bg-[#111720] p-5 shadow-2xl" onMouseDown={e => e.stopPropagation()}>
      <div className="mb-5 flex items-center justify-between"><h2 className="text-lg font-extrabold">{title}</h2><button onClick={onClose} className="rounded-lg p-2 text-slate-500 hover:bg-white/5 hover:text-white"><X size={17} /></button></div>
      {children}
    </div>
  </div>
}
