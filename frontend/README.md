# Faultline Frontend

React + Vite + JSX + Tailwind CSS v4 dashboard for the Faultline chaos engineering control plane.

## Requirements
- Node.js 20.19+ or 22.12+
- npm

## Setup
```powershell
npm install
npm run dev
```

Open http://localhost:5173.

## Production build
```powershell
npm run build
npm run preview
```

## Current behavior
This is a frontend-first demo. The dashboard uses local mock data. Creating experiments, changing their UI status, retrying recovery rows, and saving preferences do not execute real infrastructure actions.

## Backend integration
Set `VITE_API_BASE_URL` in `.env` to your Go control-plane API base URL. The current API service is an integration seam only; actual route paths and payloads must be matched to the Go router before setting `VITE_USE_MOCK_DATA=false`.

```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_USE_MOCK_DATA=true
```

## Structure
```text
src/
  components/
  data/
  pages/
  services/
  App.jsx
  index.css
  main.jsx
```
