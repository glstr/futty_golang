import { Routes, Route, useLocation } from 'react-router-dom'
import { lazy, Suspense, useEffect } from 'react'
import Navbar from './components/Navbar'
import Profile from './pages/Profile'
import TraceRouter from './pages/TraceRouter'
import Revenue from './pages/Revenue'
import AdPlatform from './pages/AdPlatform/AdPlatform'
import ABTest from './pages/ABTest/ABTest'
import DataDisplay from './pages/DataDisplay/DataDisplay'
import Material from './pages/Material'
import ESStorage from './pages/ESStorage'
import About from './pages/About'
import PayHome from './pages/Pay/PayHome'
import PayResult from './pages/Pay/PayResult'
import SkillAdmin from './pages/SkillAdmin/SkillAdmin'
import CodeLayer from './pages/CodeLayer/CodeLayer'
import AICodingWorkflow from './pages/AICodingWorkflow/AICodingWorkflow'
import AICodingProjects from './pages/AICodingProjects/AICodingProjects'
import FormulaList from './pages/FormulaWall/FormulaList'
import FormulaEditor from './pages/FormulaWall/FormulaEditor'
import FormulaDetail from './pages/FormulaWall/FormulaDetail'
import DramaProjectList from './pages/DramaStudio/DramaProjectList'
import NovelList from './pages/InteractiveNovel/NovelList'
import NovelEditor from './pages/InteractiveNovel/NovelEditor'
import NovelRead from './pages/InteractiveNovel/NovelRead'
import DramaBoard from './pages/DramaStudio/DramaBoard'
import DataCollect from './pages/DataCollect/DataCollect'
import TechInfo from './pages/TechInfo/TechInfo'
import StoryJokes from './pages/StoryJokes/StoryJokes'
import Contract from './pages/Contract/Contract'
import WebClipper from './pages/WebClipper/WebClipper'
import DevTool from './pages/DevTool/DevTool'
import Templates from './pages/Templates/Templates'
import SecondBrain, { SecondBrainShare } from './pages/SecondBrain/SecondBrain'
import Newsletter from './pages/Newsletter/Newsletter'
import UIKit from './pages/UIKit/UIKit'
import CasualGame from './pages/CasualGame/CasualGame'
import CreatorCover from './pages/CreatorCover/CreatorCover'
import AIResume from './pages/AIResume/AIResume'
import Courses from './pages/Courses/Courses'
import IntelRadar from './pages/IntelRadar/IntelRadar'
import RecommendPage from './pages/Recommend/Recommend'
import PortraitPage from './pages/Portrait/Portrait'
import BabyGate from './pages/Account/BabyGate'
import DesktopPet from './components/pet/DesktopPet'
import './App.css'

const BabyHome = lazy(() => import('./pages/BabyHome/BabyHome'))
const Timeline = lazy(() => import('./pages/Timeline/Timeline'))
const FamilyPage = lazy(() => import('./pages/Family/Family'))
const InviteJoin = lazy(() => import('./pages/Family/InviteJoin'))
const MilestonePage = lazy(() => import('./pages/Milestone/Milestone'))
const GrowthPage = lazy(() => import('./pages/Growth/Growth'))
const CarePage = lazy(() => import('./pages/Care/Care'))
const TimeCapsulePage = lazy(() => import('./pages/TimeCapsule/TimeCapsule'))
const GalleryPage = lazy(() => import('./pages/Gallery/Gallery'))
const PrintBookPage = lazy(() => import('./pages/PrintBook/PrintBook'))
const BackupPage = lazy(() => import('./pages/Backup/Backup'))
const AIWeeklyPage = lazy(() => import('./pages/AIWeekly/AIWeekly'))
const FamilyTreePage = lazy(() => import('./pages/FamilyTree/FamilyTree'))
const PhysicalPage = lazy(() => import('./pages/Physical/Physical'))
const PrivacyPage = lazy(() => import('./pages/Privacy/Privacy'))
const MapPage = lazy(() => import('./pages/Map/Map'))
const InteractiveMap = lazy(() => import('./pages/InteractiveMap/InteractiveMap'))
const BlogList = lazy(() => import('./pages/Blog/BlogList'))
const BlogEditor = lazy(() => import('./pages/Blog/BlogEditor'))
const BlogRead = lazy(() => import('./pages/Blog/BlogRead'))
const BlogReadingHistory = lazy(() => import('./pages/Blog/BlogReadingHistory'))
const ENABLE_BABY = import.meta.env.VITE_ENABLE_BABY !== 'false'

function App() {
  const loc = useLocation()
  useEffect(() => {
    // keep: 方便开发时在 DevTools console 看路由切换
    // eslint-disable-next-line no-console
    console.debug('[App] route changed', loc.pathname, { enable_baby: ENABLE_BABY })
  }, [loc.pathname])
  return (
    <>
      <Navbar />
      <Routes>
        <Route path="/" element={<Profile />} />
        <Route path="/profile" element={<Profile />} />
        <Route path="/tools/trace-router" element={<TraceRouter />} />
        <Route path="/tools/revenue" element={<Revenue />} />
        <Route path="/ads" element={<AdPlatform />} />
        <Route path="/ab" element={<ABTest />} />
        <Route path="/data-display" element={<DataDisplay />} />
        <Route path="/tools/material" element={<Material />} />
        <Route path="/tools/es-storage" element={<ESStorage />} />
        <Route path="/about" element={<About />} />
        <Route path="/pay" element={<PayHome />} />
        <Route path="/pay/result" element={<PayResult />} />
        <Route path="/skills" element={<SkillAdmin />} />
        <Route path="/code-layers" element={<CodeLayer />} />
        <Route path="/ai-coding" element={<AICodingWorkflow />} />
        <Route path="/ai-coding/projects" element={<AICodingProjects />} />
        <Route path="/formulas" element={<FormulaList />} />
        <Route path="/formulas/new" element={<FormulaEditor />} />
        <Route path="/formulas/:id" element={<FormulaDetail />} />
        <Route path="/formulas/:id/edit" element={<FormulaEditor />} />
        <Route path="/drama" element={<DramaProjectList />} />
        <Route path="/data-collect" element={<DataCollect />} />
        <Route path="/tech-info" element={<TechInfo />} />
        <Route
          path="/blog"
          element={
            <Suspense fallback={null}>
              <BlogList />
            </Suspense>
          }
        />
        <Route
          path="/blog/history"
          element={
            <Suspense fallback={null}>
              <BlogReadingHistory />
            </Suspense>
          }
        />
        <Route
          path="/blog/new"
          element={
            <Suspense fallback={null}>
              <BlogEditor />
            </Suspense>
          }
        />
        <Route
          path="/blog/:id/edit"
          element={
            <Suspense fallback={null}>
              <BlogEditor />
            </Suspense>
          }
        />
        <Route
          path="/blog/:id"
          element={
            <Suspense fallback={null}>
              <BlogRead />
            </Suspense>
          }
        />
        <Route path="/story-jokes" element={<StoryJokes />} />
        <Route path="/micro-saas" element={<Contract />} />
        <Route path="/web-clipper" element={<WebClipper />} />
        <Route path="/devtool" element={<DevTool />} />
        <Route path="/templates" element={<Templates />} />
        <Route path="/second-brain" element={<SecondBrain />} />
        <Route path="/second-brain/s/:token" element={<SecondBrainShare />} />
        <Route path="/newsletter" element={<Newsletter />} />
        <Route path="/ui-kit" element={<UIKit />} />
        <Route path="/casual-game" element={<CasualGame />} />
        <Route path="/creator-cover" element={<CreatorCover />} />
        <Route path="/ai-resume" element={<AIResume />} />
        <Route path="/courses/*" element={<Courses />} />
        <Route path="/intel-radar" element={<IntelRadar />} />
        <Route path="/recommend/*" element={<RecommendPage />} />
        <Route path="/portrait/*" element={<PortraitPage />} />
        <Route
          path="/imap"
          element={
            <Suspense fallback={null}>
              <InteractiveMap />
            </Suspense>
          }
        />
        <Route path="/novels" element={<NovelList />} />
        <Route path="/novels/:id" element={<NovelEditor />} />
        <Route path="/novels/:id/play" element={<NovelRead />} />
        <Route path="/drama/:id" element={<DramaBoard />} />
        {ENABLE_BABY && (
          <>
            <Route
              path="/baby"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <BabyHome />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/timeline/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <Timeline />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/family"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <FamilyPage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/invite"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <InviteJoin />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/milestone/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <MilestonePage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/growth/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <GrowthPage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/care/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <CarePage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/capsule/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <TimeCapsulePage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/gallery/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <GalleryPage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/map/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <MapPage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route
              path="/baby/print/:babyId"
              element={
                <BabyGate>
                  <Suspense fallback={<div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>}>
                    <PrintBookPage />
                  </Suspense>
                </BabyGate>
              }
            />
            <Route path="/baby/:babyId/milestone" element={<BabyGate><Suspense fallback={null}><MilestonePage /></Suspense></BabyGate>} />
            <Route path="/baby/:babyId/growth" element={<BabyGate><Suspense fallback={null}><GrowthPage /></Suspense></BabyGate>} />
            <Route path="/baby/:babyId/family" element={<BabyGate><Suspense fallback={null}><FamilyPage /></Suspense></BabyGate>} />
            <Route path="/baby/:babyId/backup" element={<BabyGate><Suspense fallback={null}><BackupPage /></Suspense></BabyGate>} />
            <Route path="/baby/weekly/:babyId" element={<BabyGate><Suspense fallback={null}><AIWeeklyPage /></Suspense></BabyGate>} />
            <Route path="/baby/tree/:babyId" element={<BabyGate><Suspense fallback={null}><FamilyTreePage /></Suspense></BabyGate>} />
            <Route path="/baby/physical/:babyId" element={<BabyGate><Suspense fallback={null}><PhysicalPage /></Suspense></BabyGate>} />
            <Route path="/baby/privacy/:babyId" element={<BabyGate><Suspense fallback={null}><PrivacyPage /></Suspense></BabyGate>} />
          </>
        )}
      </Routes>
      <DesktopPet />
    </>
  )
}

export default App
