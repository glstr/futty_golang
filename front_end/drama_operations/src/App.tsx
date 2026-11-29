import { Navigate, Route, Routes } from 'react-router-dom'
import AdPlatform from './pages/AdPlatform/AdPlatform'
import PayHome from './pages/Pay/PayHome'
import PayResult from './pages/Pay/PayResult'
import Portrait from './pages/Portrait/Portrait'
import RecommendPage from './pages/Recommend/Recommend'
import OpsHome from './pages/ops/OpsHome'
import OpsLayout from './pages/ops/OpsLayout'
import OpsPaywall from './pages/ops/OpsPaywall'
import OpsTasks from './pages/ops/OpsTasks'
import OpsUsers from './pages/ops/OpsUsers'

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<OpsHome />} />
      <Route path="/ops" element={<OpsHome />} />
      <Route path="/ops/layout" element={<OpsLayout />} />
      <Route path="/ops/paywall" element={<OpsPaywall />} />
      <Route path="/ops/tasks" element={<OpsTasks />} />
      <Route path="/ops/users" element={<OpsUsers />} />
      <Route path="/product" element={<PayHome />} />
      <Route path="/pay/result" element={<PayResult />} />
      <Route path="/ads" element={<AdPlatform />} />
      <Route path="/portrait/*" element={<Portrait />} />
      <Route path="/recommend/*" element={<RecommendPage />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
