import { Navigate, Route, Routes } from 'react-router-dom'
import Account from './pages/Account'
import Detail from './pages/Detail'
import Favorites from './pages/Favorites'
import History from './pages/History'
import Home from './pages/Home'
import Login from './pages/Login'
import Me from './pages/Me'
import Paywall from './pages/Paywall'
import ProfileEdit from './pages/ProfileEdit'
import Settings from './pages/Settings'
import PlayComic from './pages/PlayComic'
import PlayNovel from './pages/PlayNovel'
import PlayVideo from './pages/PlayVideo'
import Rewards from './pages/Rewards'
import Search from './pages/Search'
import TabPage from './pages/TabPage'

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
      <Route path="/login" element={<Login />} />
      <Route path="/me" element={<Me />} />
      <Route path="/me/edit" element={<ProfileEdit />} />
      <Route path="/settings" element={<Settings />} />
      <Route path="/history" element={<History />} />
      <Route path="/favorites" element={<Favorites />} />
      <Route path="/paywall" element={<Paywall />} />
      <Route path="/rewards" element={<Rewards />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
