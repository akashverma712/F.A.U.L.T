
import axios from 'axios'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

api.interceptors.response.use(
  response => response,
  error => {
    const message =
      error.response?.data?.error ||
      error.response?.data?.message ||
      error.message ||
      'Something went wrong'

    console.error('Faultline API Error:', message)

    return Promise.reject(error)
  }
)

const request = async promise => {
  const response = await promise
  return response.data
}

export const faultlineApi = {
  // Health
  getHealth: () =>
    request(api.get('/health')),

  // Experiments
  getExperiments: () =>
    request(api.get('/api/v1/experiments')),

  getExperiment: id =>
    request(api.get(`/api/v1/experiments/${id}`)),

  createExperiment: data =>
    request(api.post('/api/v1/experiments', data)),

  updateExperimentStatus: (id, status) =>
    request(api.patch(`/api/v1/experiments/${id}/status`, {
      status,
    })),

  // Agents
  getAgents: () =>
    request(api.get('/api/v1/agents')),

  registerAgent: data =>
    request(api.post('/api/v1/agents', data)),

  heartbeatAgent: id =>
    request(api.post(`/api/v1/agents/${id}/heartbeat`)),

  submitAgentMetrics: (id, data) =>
    request(api.post(`/api/v1/agents/${id}/metrics`, data)),

  // Jobs
  getJobs: () =>
    request(api.get('/api/v1/jobs')),

  createJob: data =>
    request(api.post('/api/v1/jobs', data)),

  claimJob: agentId =>
    request(api.post(`/api/v1/agents/${agentId}/jobs/claim`)),

  startJob: (jobId, agentId) =>
    request(api.post(`/api/v1/jobs/${jobId}/start`, {
      agent_id: agentId,
    })),

  completeJob: (jobId, agentId, result = {}) =>
    request(api.post(`/api/v1/jobs/${jobId}/complete`, {
      agent_id: agentId,
      result,
    })),

  failJob: (jobId, agentId, result = {}) =>
    request(api.post(`/api/v1/jobs/${jobId}/fail`, {
      agent_id: agentId,
      result,
    })),

  // Recovery
  getRecoveries: experimentId =>
    request(
      api.get(`/api/v1/experiments/${experimentId}/recoveries`)
    ),

  getRecovery: id =>
    request(api.get(`/api/v1/recoveries/${id}`)),

  startRecovery: (experimentId, data) =>
    request(
      api.post(`/api/v1/experiments/${experimentId}/recoveries`, data)
    ),

  cancelRecovery: id =>
    request(api.post(`/api/v1/recoveries/${id}/cancel`)),

  // Monitoring
  getSystemMetrics: () =>
    request(api.get('/api/v1/system/metrics')),
}
