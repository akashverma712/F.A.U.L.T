
import { useCallback, useEffect, useState } from 'react'
import { Routes, Route, Navigate, useLocation } from 'react-router-dom'
import { motion, AnimatePresence } from 'framer-motion'

import Sidebar from './components/Sidebar.jsx'
import Topbar from './components/Topbar.jsx'

import Overview from './pages/Overview.jsx'
import Experiments from './pages/Experiments.jsx'
import Agents from './pages/Agents.jsx'
import FaultInjection from './pages/FaultInjection.jsx'
import Monitoring from './pages/Monitoring.jsx'
import Recovery from './pages/Recovery.jsx'
import History from './pages/History.jsx'
import Analytics from './pages/Analytics.jsx'
import Settings from './pages/Settings.jsx'

import { faultlineApi } from './services/api.js'

const getArray = data => {
  if (Array.isArray(data)) return data
  if (Array.isArray(data?.experiments)) return data.experiments
  if (Array.isArray(data?.agents)) return data.agents
  if (Array.isArray(data?.jobs)) return data.jobs
  return []
}

function AppLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  const [experiments, setExperiments] = useState([])
  const [agents, setAgents] = useState([])
  const [jobs, setJobs] = useState([])
  const [health, setHealth] = useState(null)

  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  const location = useLocation()

  const refreshData = useCallback(async (showLoading = false) => {
    if (showLoading) setLoading(true)

    try {
      const [
        experimentData,
        agentData,
        jobData,
        healthData,
      ] = await Promise.all([
        faultlineApi.getExperiments(),
        faultlineApi.getAgents(),
        faultlineApi.getJobs(),
        faultlineApi.getHealth(),
      ])

      setExperiments(getArray(experimentData))
      setAgents(getArray(agentData))
      setJobs(getArray(jobData))
      setHealth(healthData)

      setError(null)
    } catch (err) {
      console.error('Dashboard loading failed:', err)

      setError(
        err.response?.data?.error ||
        err.response?.data?.message ||
        err.message ||
        'Unable to connect to Faultline backend'
      )
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    refreshData(true)

    const interval = setInterval(() => {
      refreshData(false)
    }, 10000)

    return () => clearInterval(interval)
  }, [refreshData])

  const refresh = useCallback(
    () => refreshData(false),
    [refreshData]
  )

  return (
    <div className="min-h-screen bg-bg">

      <Sidebar
        collapsed={collapsed}
        setCollapsed={setCollapsed}
        mobileOpen={mobileOpen}
        setMobileOpen={setMobileOpen}
      />

      <div
        className={`min-h-screen transition-all duration-200 ${
          collapsed ? 'lg:ml-[78px]' : 'lg:ml-[250px]'
        }`}
      >
        <Topbar onMenu={() => setMobileOpen(true)} />

        <main className="mx-auto max-w-[1600px] px-4 py-6 sm:px-7 sm:py-8">

          {error && (
            <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-rose-400/20 bg-rose-400/5 p-4">
              <div>
                <p className="text-sm font-bold text-rose-300">
                  Backend connection error
                </p>

                <p className="mt-1 text-xs text-slate-400">
                  {error}
                </p>
              </div>

              <button
                onClick={() => refreshData(true)}
                className="btn-secondary"
              >
                Retry connection
              </button>
            </div>
          )}

          <AnimatePresence mode="wait">
            <motion.div
              key={location.pathname}
              initial={{ opacity: 0, y: 7 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -5 }}
              transition={{ duration: 0.18 }}
            >
              {loading ? (
                <div className="panel grid min-h-[300px] place-items-center">
                  <div className="text-center">
                    <div className="mx-auto h-8 w-8 animate-spin rounded-full border-2 border-cyan-300/20 border-t-cyan-300" />

                    <p className="mt-4 text-sm text-slate-400">
                      Connecting to Faultline control plane...
                    </p>
                  </div>
                </div>
              ) : (
                <Routes>

                  <Route
                    path="/"
                    element={
                      <Overview
                        experiments={experiments}
                        agents={agents}
                        jobs={jobs}
                        health={health}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/experiments"
                    element={
                      <Experiments
                        experiments={experiments}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/agents"
                    element={
                      <Agents
                        agents={agents}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/faults"
                    element={
                      <FaultInjection
                        experiments={experiments}
                        agents={agents}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/monitoring"
                    element={
                      <Monitoring
                        agents={agents}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/recovery"
                    element={
                      <Recovery
                        experiments={experiments}
                        refresh={refresh}
                      />
                    }
                  />

                  <Route
                    path="/history"
                    element={
                      <History
                        experiments={experiments}
                        jobs={jobs}
                      />
                    }
                  />

                  <Route
                    path="/analytics"
                    element={
                      <Analytics
                        experiments={experiments}
                        agents={agents}
                        jobs={jobs}
                      />
                    }
                  />

                  <Route
                    path="/settings"
                    element={<Settings />}
                  />

                  <Route
                    path="*"
                    element={<Navigate to="/" replace />}
                  />

                </Routes>
              )}
            </motion.div>
          </AnimatePresence>

          <footer className="mt-10 flex flex-col justify-between gap-2 border-t border-line pt-5 text-[10px] text-slate-600 sm:flex-row">
            <span>
              © 2026 Faultline · Chaos Engineering Platform
            </span>

            <span className="mono">
              CONTROL PLANE · {health?.status?.toUpperCase() || 'CONNECTING'}
            </span>
          </footer>

        </main>
      </div>
    </div>
  )
}

export default function App() {
  return <AppLayout />
}
