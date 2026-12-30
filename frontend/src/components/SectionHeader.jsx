export default function SectionHeader({ eyebrow, title, description, action }) {
  return <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
    <div>
      {eyebrow && <p className="eyebrow mb-2">{eyebrow}</p>}
      <h1 className="text-2xl font-extrabold tracking-tight text-slate-100 sm:text-[28px]">{title}</h1>
      {description && <p className="mt-1.5 text-sm text-slate-400">{description}</p>}
    </div>
    {action}
  </div>
}
