import { BrowserRouter as Router, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'
import { InspectionDashboard } from './pages/InspectionDashboard'
import { InspectionListPage } from './pages/InspectionListPage'
import { NewInspectionPage } from './pages/NewInspectionPage'
import { InspectionDetailPage } from './pages/InspectionDetailPage'
import { TrailersPage } from './pages/TrailersPage'
import { TrailerDetailPage } from './pages/TrailerDetailPage'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { ProfilePage } from './pages/ProfilePage'

function App() {
  return (
    <Router>
      <div className="min-h-screen bg-gray-50">
        <Layout>
          <Routes>
            <Route path="/" element={<InspectionDashboard />} />
            <Route path="/inspections" element={<InspectionListPage />} />
            <Route path="/inspections/new" element={<NewInspectionPage />} />
            <Route path="/inspections/:id" element={<InspectionDetailPage />} />
            <Route path="/trailers" element={<TrailersPage />} />
            <Route path="/trailers/:id" element={<TrailerDetailPage />} />
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/profile" element={<ProfilePage />} />
          </Routes>
        </Layout>
      </div>
    </Router>
  )
}

export default App