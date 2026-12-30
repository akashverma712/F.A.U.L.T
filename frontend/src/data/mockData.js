export const initialExperiments = [
  { id: 'EXP-0248', name: 'Payment API resilience', target: 'payment-service', type: 'Network latency', status: 'Running', duration: '08:42', started: '2 min ago', impact: 'Medium' },
  { id: 'EXP-0247', name: 'Checkout pod termination', target: 'checkout-prod', type: 'Pod termination', status: 'Completed', duration: '05:00', started: '1 hour ago', impact: 'High' },
  { id: 'EXP-0246', name: 'Cache pressure test', target: 'redis-cluster', type: 'Memory stress', status: 'Completed', duration: '03:30', started: 'Yesterday', impact: 'Low' },
  { id: 'EXP-0245', name: 'Worker CPU saturation', target: 'worker-pool', type: 'CPU stress', status: 'Failed', duration: '00:54', started: 'Yesterday', impact: 'High' },
]
export const agents = [
  { id: 'agt-7f2a', name: 'worker-node-01', host: '10.0.1.21', os: 'Ubuntu 24.04', version: 'v0.8.2', status: 'Healthy', cpu: 24, memory: 48, lastSeen: '12 sec ago' },
  { id: 'agt-9b1c', name: 'worker-node-02', host: '10.0.1.22', os: 'Ubuntu 24.04', version: 'v0.8.2', status: 'Healthy', cpu: 41, memory: 62, lastSeen: '18 sec ago' },
  { id: 'agt-3d8e', name: 'staging-agent-01', host: '10.0.2.15', os: 'Debian 12', version: 'v0.8.1', status: 'Degraded', cpu: 87, memory: 79, lastSeen: '34 sec ago' },
  { id: 'agt-5c4f', name: 'edge-node-04', host: '10.0.3.9', os: 'Ubuntu 22.04', version: 'v0.8.2', status: 'Offline', cpu: 0, memory: 0, lastSeen: '8 min ago' },
]
export const metricData = [
  { time: '10:00', cpu: 28, memory: 42, latency: 82 },
  { time: '10:05', cpu: 32, memory: 44, latency: 91 },
  { time: '10:10', cpu: 45, memory: 49, latency: 105 },
  { time: '10:15', cpu: 39, memory: 51, latency: 97 },
  { time: '10:20', cpu: 61, memory: 57, latency: 142 },
  { time: '10:25', cpu: 54, memory: 59, latency: 126 },
  { time: '10:30', cpu: 43, memory: 55, latency: 108 },
  { time: '10:35', cpu: 36, memory: 52, latency: 94 },
  { time: '10:40', cpu: 31, memory: 48, latency: 88 },
]
export const activities = [
  { title: 'Experiment started', detail: 'Payment API resilience · payment-service', time: '2 min ago', tone: 'cyan' },
  { title: 'Agent became degraded', detail: 'staging-agent-01 · CPU usage above 85%', time: '18 min ago', tone: 'amber' },
  { title: 'Recovery completed', detail: 'checkout-prod · rollback successful', time: '1 hour ago', tone: 'green' },
  { title: 'Experiment failed', detail: 'Worker CPU saturation · timeout exceeded', time: 'Yesterday', tone: 'red' },
]
