import { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ClipboardCheck, User, Bell, Home, MapPin, Calendar } from 'lucide-react'

interface LayoutProps {
  children: ReactNode
}

export function Layout({ children }: LayoutProps) {
  const location = useLocation()
  
  const isActive = (path: string) => {
    return location.pathname === path || (path !== '/' && location.pathname.startsWith(path))
  }
  
  return (
    <div className="min-h-screen flex flex-col">
      {/* Header */}
      <header className="bg-white shadow-sm border-b">
        <div className="container mx-auto px-4">
          <div className="flex items-center justify-between h-16">
            {/* Logo */}
            <Link to="/" className="flex items-center space-x-2">
              <div className="w-8 h-8 bg-blue-600 rounded-full flex items-center justify-center">
                <ClipboardCheck className="w-5 h-5 text-white" />
              </div>
              <span className="text-xl font-bold text-gray-900">AZ Food Trailers</span>
            </Link>
            
            {/* Navigation */}
            <nav className="hidden md:flex items-center space-x-6">
              <Link 
                to="/" 
                className={`flex items-center space-x-1 text-sm font-medium transition-colors hover:text-blue-600 ${
                  isActive('/') && location.pathname === '/' ? 'text-blue-600' : 'text-gray-600'
                }`}
              >
                <Home className="w-4 h-4" />
                <span>Dashboard</span>
              </Link>
              <Link 
                to="/inspections" 
                className={`flex items-center space-x-1 text-sm font-medium transition-colors hover:text-blue-600 ${
                  isActive('/inspections') ? 'text-blue-600' : 'text-gray-600'
                }`}
              >
                <Calendar className="w-4 h-4" />
                <span>Inspections</span>
              </Link>
              <Link 
                to="/trailers" 
                className={`flex items-center space-x-1 text-sm font-medium transition-colors hover:text-blue-600 ${
                  isActive('/trailers') ? 'text-blue-600' : 'text-gray-600'
                }`}
              >
                <MapPin className="w-4 h-4" />
                <span>Trailers</span>
              </Link>
            </nav>
            
            {/* User Actions */}
            <div className="flex items-center space-x-4">
              <button className="p-2 text-gray-600 hover:text-blue-600 transition-colors relative">
                <Bell className="w-5 h-5" />
                <span className="absolute -top-1 -right-1 w-3 h-3 bg-red-500 rounded-full text-xs"></span>
              </button>
              <Link 
                to="/profile" 
                className="flex items-center space-x-2 text-sm font-medium text-gray-600 hover:text-blue-600 transition-colors"
              >
                <User className="w-5 h-5" />
                <span className="hidden sm:inline">Security Professional</span>
              </Link>
            </div>
          </div>
        </div>
      </header>
      
      {/* Main Content */}
      <main className="flex-1 container mx-auto px-4 py-6">
        {children}
      </main>
      
      {/* Footer */}
      <footer className="bg-gray-900 text-white py-8">
        <div className="container mx-auto px-4">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            <div>
              <div className="flex items-center space-x-2 mb-4">
                <div className="w-6 h-6 bg-blue-600 rounded-full flex items-center justify-center">
                  <ClipboardCheck className="w-4 h-4 text-white" />
                </div>
                <span className="text-lg font-bold">AZ Food Trailers</span>
              </div>
              <p className="text-gray-400 text-sm">
                Arizona Food Trailer Temperature & Safety Inspection System
              </p>
            </div>
            
            <div>
              <h3 className="font-semibold mb-4">Quick Links</h3>
              <ul className="space-y-2 text-sm">
                <li><Link to="/inspections" className="text-gray-400 hover:text-white transition-colors">All Inspections</Link></li>
                <li><Link to="/trailers" className="text-gray-400 hover:text-white transition-colors">Manage Trailers</Link></li>
                <li><Link to="/inspections/new" className="text-gray-400 hover:text-white transition-colors">New Inspection</Link></li>
              </ul>
            </div>
            
            <div>
              <h3 className="font-semibold mb-4">Support</h3>
              <ul className="space-y-2 text-sm">
                <li><a href="/help" className="text-gray-400 hover:text-white transition-colors">Help Center</a></li>
                <li><Link to="/terms" className="text-gray-400 hover:text-white transition-colors">Terms of Service</Link></li>
                <li><Link to="/privacy" className="text-gray-400 hover:text-white transition-colors">Privacy Policy</Link></li>
              </ul>
            </div>
          </div>
          
          <div className="border-t border-gray-800 mt-8 pt-8 text-center text-sm text-gray-400">
            <p>&copy; 2024 AZ Food Trailer Temp. All rights reserved.</p>
          </div>
        </div>
      </footer>
    </div>
  )
}