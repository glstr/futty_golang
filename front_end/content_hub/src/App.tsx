import { Navigate, Route, Routes } from 'react-router-dom'
import Account from './pages/Account'
import Detail from './pages/Detail'
import Favorites from './pages/Favorites'
import History from './pages/History'
import Home from './pages/Home'
import Me from './pages/Me'
import Paywall from './pages/Paywall'
import PlayComic from './pages/PlayComic'
import PlayNovel from './pages/PlayNovel'
import PlayVideo from './pages/PlayVideo'
import Rewards from './pages/Rewards'
import Search from './pages/Search'
import TabPage from './pages/TabPage'
import OpsHome from './pages/ops/OpsHome'
import OpsLayout from './pages/ops/OpsLayout'
import OpsPaywall from './pages/ops/OpsPaywall'
import OpsTasks from './pages/ops/OpsTasks'
import OpsUsers from './pages/ops/OpsUsers'

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/tab/:tabKey" element={<TabPage />} />
      <Route path="/search" element={<Search />} />
      <Route path="/detail/:type/:id" element={<Detail />} />
      <Route path="/play/video/:id" element={<PlayVideo />} />
      <Route path="/play/novel/:id" element={<PlayNovel />} />
      <Route path="/play/comic/:id" element={<PlayComic />} />
      <Route path="/account" element={<Account />} />
      <Route path="/me" element={<Me />} />
      <Route path="/history" element={<History />} />
      <Route path="/favorites" element={<Favorites />} />
      <Route path="/paywall" element={<Paywall />} />
      <Route path="/rewards" element={<Rewards />} />
      <Route path="/ops" element={<OpsHome />} />
      <Route path="/ops/layout" element={<OpsLayout />} />
      <Route path="/ops/paywall" element={<OpsPaywall />} />
      <Route path="/ops/tasks" element={<OpsTasks />} />
      <Route path="/ops/users" element={<OpsUsers />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
