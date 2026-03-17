import { BrowserRouter as Router, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'
import { HomePage } from './pages/HomePage'
import { TrailersPage } from './pages/TrailersPage'
import { TrailerDetailPage } from './pages/TrailerDetailPage'
import { OrderPage } from './pages/OrderPage'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { ProfilePage } from './pages/ProfilePage'

function App() {
  return (
    <Router>
      <div className="min-h-screen bg-gray-50">
        <Layout>
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/trailers" element={<TrailersPage />} />
            <Route path="/trailers/:id" element={<TrailerDetailPage />} />
            <Route path="/order/:trailerId" element={<OrderPage />} />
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