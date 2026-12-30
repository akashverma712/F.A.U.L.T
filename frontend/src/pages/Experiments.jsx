
import { useMemo, useState } from 'react'
import {
  Plus,
  Search,
  Play,
  Square,
  Filter,
  Loader2,
} from 'lucide-react'

import SectionHeader from '../components/SectionHeader.jsx'
import StatusBadge from '../components/StatusBadge.jsx'
import Modal from '../components/Modal.jsx'
import { faultlineApi } from '../services/api.js'

const initialForm = {
  name: '',
  target: '',
  type: 'CPU stress',
  duration: '30',
}

const statusLabels = {
  pending: 'Pending',
  running: 'Running',
  completed: 'Completed',
  failed: 'Failed',
  cancelled: 'Cancelled',
}

const getStatus = status =>
  statusLabels[String(status || '').toLowerCase()] || status || 'Unknown'

const getError = error =>
  error.response?.data?.error ||
  error.response?.data?.message ||
  error.message ||
  'Something went wrong'

const formatDate = value => {
  if (!value) return 'Not started'

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) return 'Unknown'

  return date.toLocaleString()
}

const getExperimentsArray = data => {
  if (Array.isArray(data)) return data
  if (Array.isArray(data?.experiments)) return data.experiments
  return []
}

export default function Experiments({
  experiments = [],
  refresh,
}) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('All')

  const [open, setOpen] = useState(false)
  const [form, setForm] = useState(initialForm)

  const [creating, setCreating] = useState(false)
  const [actionId, setActionId] = useState(null)
  const [error, setError] = useState('')

  const normalizedExperiments = useMemo(
    () => getExperimentsArray(experiments),
    [experiments]
  )

  const filtered = useMemo(() => {
    return normalizedExperiments.filter(experiment => {
      const status = getStatus(experiment.status)

      const matchesFilter =
        filter === 'All' || status === filter

      const searchable = [
        experiment.name,
        experiment.target,
        experiment.id,
        experiment.fault_type,
      ].join(' ').toLowerCase()

      return matchesFilter &&
        searchable.includes(query.toLowerCase())
    })
  }, [normalizedExperiments, filter, query])

  const updateForm = (key, value) => {
    setForm(previous => ({
      ...previous,
      [key]: value,
    }))
  }

  const create = async event => {
    event.preventDefault()

    if (creating) return

    setCreating(true)
    setError('')

    try {
      const payload = {
        name: form.name.trim(),
        description: '',
        target: form.target.trim(),
        fault_type: form.type,
        duration_seconds: Number(form.duration),
      }

      await faultlineApi.createExperiment(payload)

      setOpen(false)
      setForm(initialForm)

      await refresh?.()
    } catch (err) {
      console.error('Experiment creation failed:', err)
      setError(getError(err))
    } finally {
      setCreating(false)
    }
  }

  const updateStatus = async experiment => {
    const currentStatus = String(
      experiment.status
    ).toLowerCase()

    const nextStatus =
      currentStatus === 'running'
        ? 'cancelled'
        : 'running'

    if (
      currentStatus === 'completed' ||
      currentStatus === 'failed' ||
      currentStatus === 'cancelled'
    ) {
      return
    }

    setActionId(experiment.id)
    setError('')

    try {
      await faultlineApi.updateExperimentStatus(
        experiment.id,
        nextStatus
      )

      await refresh?.()
    } catch (err) {
      console.error('Experiment status update failed:', err)
      setError(getError(err))
    } finally {
      setActionId(null)
    }
  }

  const runningCount = normalizedExperiments.filter(
    x => x.status === 'running'
  ).length

  const completedCount = normalizedExperiments.filter(
    x => x.status === 'completed'
  ).length

  return (
    <div>
      <SectionHeader
        eyebrow="Chaos orchestration"
        title="Experiments"
        description="Design, launch and manage controlled failure scenarios."
        action={
          <button
            onClick={() => {
              setError('')
              setOpen(true)
            }}
            className="btn-primary"
          >
            <Plus size={15} />
            Create experiment
          </button>
        }
      />

      <div className="mb-4 grid gap-3 sm:grid-cols-3">
        <div className="panel p-4">
          <p className="eyebrow">Total experiments</p>
          <p className="mt-2 text-2xl font-extrabold">
            {normalizedExperiments.length.toString().padStart(2, '0')}
          </p>
        </div>

        <div className="panel p-4">
          <p className="eyebrow">Currently running</p>
          <p className="mt-2 text-2xl font-extrabold text-cyan-300">
            {runningCount.toString().padStart(2, '0')}
          </p>
        </div>

        <div className="panel p-4">
          <p className="eyebrow">Completed</p>
          <p className="mt-2 text-2xl font-extrabold text-emerald-300">
            {completedCount.toString().padStart(2, '0')}
          </p>
        </div>
      </div>

      {error && (
        <div className="mb-4 rounded-xl border border-rose-400/20 bg-rose-400/5 p-4 text-sm text-rose-300">
          {error}
        </div>
      )}

      <div className="panel overflow-hidden">
        <div className="flex flex-col gap-3 border-b border-line p-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="relative w-full sm:max-w-xs">
            <Search
              size={15}
              className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500"
            />

            <input
              className="field pl-9 text-xs"
              placeholder="Search experiments..."
              value={query}
              onChange={event => setQuery(event.target.value)}
            />
          </div>

          <div className="flex items-center gap-2">
            <Filter size={14} className="text-slate-500" />

            <select
              className="field w-auto text-xs"
              value={filter}
              onChange={event => setFilter(event.target.value)}
            >
              {[
                'All',
                'Running',
                'Pending',
                'Completed',
                'Failed',
                'Cancelled',
              ].map(status => (
                <option key={status}>{status}</option>
              ))}
            </select>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-[760px] text-left">
            <thead>
              <tr className="eyebrow border-b border-line">
                <th className="px-5 py-4">Experiment</th>
                <th className="px-3 py-4">Target / Type</th>
                <th className="px-3 py-4">Status</th>
                <th className="px-3 py-4">Started</th>
                <th className="px-3 py-4">Duration</th>
                <th className="px-5 py-4 text-right">Action</th>
              </tr>
            </thead>

            <tbody>
              {filtered.map(experiment => {
                const status = String(
                  experiment.status
                ).toLowerCase()

                const isRunning = status === 'running'

                const isTerminal = [
                  'completed',
                  'failed',
                  'cancelled',
                ].includes(status)

                const busy = actionId === experiment.id

                return (
                  <tr
                    key={experiment.id}
                    className="table-row text-xs"
                  >
                    <td className="px-5 py-4">
                      <p className="font-bold text-slate-200">
                        {experiment.name}
                      </p>

                      <p className="mono mt-1 text-[10px] text-slate-500">
                        {experiment.id}
                      </p>
                    </td>

                    <td className="px-3 py-4">
                      <p className="text-slate-300">
                        {experiment.target}
                      </p>

                      <p className="mt-1 text-[10px] text-slate-500">
                        {experiment.fault_type || experiment.type}
                      </p>
                    </td>

                    <td className="px-3 py-4">
                      <StatusBadge status={getStatus(status)} />
                    </td>

                    <td className="px-3 py-4 text-slate-400">
                      {formatDate(
                        experiment.started_at ||
                        experiment.created_at
                      )}
                    </td>

                    <td className="mono px-3 py-4 text-slate-400">
                      {experiment.duration_seconds ??
                        experiment.duration ??
                        '—'} sec
                    </td>

                    <td className="px-5 py-4 text-right">
                      {!isTerminal && (
                        <button
                          disabled={busy}
                          onClick={() => updateStatus(experiment)}
                          className="btn-secondary py-1.5 text-[10px] disabled:opacity-50"
                        >
                          {busy ? (
                            <Loader2 size={12} className="animate-spin" />
                          ) : isRunning ? (
                            <Square size={12} />
                          ) : (
                            <Play size={12} />
                          )}

                          {isRunning ? 'Stop' : 'Run'}
                        </button>
                      )}

                      {isTerminal && (
                        <span className="text-[10px] text-slate-500">
                          Finished
                        </span>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>

          {filtered.length === 0 && (
            <div className="p-12 text-center text-sm text-slate-500">
              No experiments match your search.
            </div>
          )}
        </div>
      </div>

      <Modal
        open={open}
        onClose={() => !creating && setOpen(false)}
        title="Create experiment"
      >
        <form onSubmit={create} className="space-y-4">

          <label className="block">
            <span className="mb-1.5 block text-xs font-bold text-slate-400">
              Experiment name
            </span>

            <input
              required
              maxLength={255}
              className="field text-sm"
              placeholder="e.g. Checkout latency test"
              value={form.name}
              onChange={event => updateForm('name', event.target.value)}
            />
          </label>

          <label className="block">
            <span className="mb-1.5 block text-xs font-bold text-slate-400">
              Target service / host
            </span>

            <input
              required
              maxLength={255}
              className="field text-sm"
              placeholder="e.g. payment-service"
              value={form.target}
              onChange={event => updateForm('target', event.target.value)}
            />
          </label>

          <div className="grid grid-cols-2 gap-3">
            <label>
              <span className="mb-1.5 block text-xs font-bold text-slate-400">
                Fault type
              </span>

              <select
                className="field text-xs"
                value={form.type}
                onChange={event => updateForm('type', event.target.value)}
              >
                {[
                  'CPU stress',
                  'Memory stress',
                  'Network latency',
                  'Packet loss',
                  'Pod termination',
                  'Process kill',
                ].map(type => (
                  <option key={type}>{type}</option>
                ))}
              </select>
            </label>

            <label>
              <span className="mb-1.5 block text-xs font-bold text-slate-400">
                Duration (seconds)
              </span>

              <input
                required
                type="number"
                min="1"
                max="300"
                className="field text-sm"
                value={form.duration}
                onChange={event => updateForm('duration', event.target.value)}
              />
            </label>
          </div>

          <div className="rounded-lg border border-amber-400/20 bg-amber-400/5 p-3 text-[11px] leading-relaxed text-amber-200">
            Experiment creation will be sent to the Faultline control plane.
            Actual fault execution depends on agent availability and job execution.
          </div>

          {error && (
            <div className="rounded-lg border border-rose-400/20 bg-rose-400/5 p-3 text-xs text-rose-300">
              {error}
            </div>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              disabled={creating}
              onClick={() => setOpen(false)}
              className="btn-secondary"
            >
              Cancel
            </button>

            <button
              disabled={creating}
              className="btn-primary disabled:opacity-50"
            >
              {creating ? (
                <Loader2 size={14} className="animate-spin" />
              ) : (
                <Plus size={14} />
              )}

              {creating ? 'Creating...' : 'Create'}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
