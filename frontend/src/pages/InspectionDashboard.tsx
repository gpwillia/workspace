import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ClipboardCheck, MapPin, AlertTriangle, Calendar, CheckCircle } from 'lucide-react'
import apiService from '../services/api'

interface DashboardStats {
  todayInspections: number
  weekInspections: number
  activeAlerts: number
  activeTrailers: number
  recentInspections: any[]
}

export function InspectionDashboard() {
  const [stats, setStats] = useState<DashboardStats>({
    todayInspections: 0,
    weekInspections: 0,
    activeAlerts: 0,
    activeTrailers: 0,
    recentInspections: []
  })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    const fetchStats = async () => {
      try {
        // Check if user is authenticated
        if (!apiService.isAuthenticated()) {
          window.location.href = '/login'
          return
        }

        // Fetch inspections to calculate stats
        const inspections = await apiService.getInspections()
        
        const now = new Date()
        const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
        const oneWeekAgo = new Date(today.getTime() - 7 * 24 * 60 * 60 * 1000)

        // Calculate today's inspections
        const todayInspections = inspections.filter(inspection => {
          const createdDate = new Date(inspection.createdAt)
          return createdDate >= today
        }).length

        // Calculate this week's inspections
        const weekInspections = inspections.filter(inspection => {
          const createdDate = new Date(inspection.createdAt)
          return createdDate >= oneWeekAgo
        }).length

        // Calculate total alerts and trailers from inspections
        const activeAlerts = inspections.reduce((total, inspection) => total + inspection.alertCount, 0)
        const activeTrailers = inspections.reduce((total, inspection) => total + inspection.totalTrailers, 0)

        // Get recent inspections (last 5)
        const recentInspections = inspections.slice(0, 5)

        setStats({
          todayInspections,
          weekInspections,
          activeAlerts,
          activeTrailers,
          recentInspections
        })
      } catch (error) {
        console.error('Failed to fetch dashboard stats:', error)
        setError('Failed to load dashboard data')
      } finally {
        setLoading(false)
      }
    }

    fetchStats()
  }, [])
  if (loading) {
    return (
      <div className="space-y-6">
        <div className="bg-white rounded-lg shadow p-6">
          <div className="animate-pulse">
            <div className="h-8 bg-gray-200 rounded w-1/3 mb-2"></div>
            <div className="h-4 bg-gray-200 rounded w-2/3"></div>
          </div>
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="space-y-6">
        <div className="bg-red-50 border border-red-200 rounded-lg p-6">
          <p className="text-red-600">{error}</p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="bg-white rounded-lg shadow p-6">
        <h1 className="text-2xl font-bold text-gray-900 mb-2">
          Inspection Dashboard
        </h1>
        <p className="text-gray-600">
          Arizona Food Trailer Temperature & Safety Inspection System
        </p>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center">
            <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
              <ClipboardCheck className="w-6 h-6 text-blue-600" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-600">Today's Inspections</p>
              <p className="text-2xl font-bold text-gray-900">{stats.todayInspections}</p>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center">
            <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
              <Calendar className="w-6 h-6 text-green-600" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-600">This Week</p>
              <p className="text-2xl font-bold text-gray-900">{stats.weekInspections}</p>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center">
            <div className="w-12 h-12 bg-yellow-100 rounded-lg flex items-center justify-center">
              <AlertTriangle className="w-6 h-6 text-yellow-600" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-600">Active Alerts</p>
              <p className="text-2xl font-bold text-gray-900">{stats.activeAlerts}</p>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center">
            <div className="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
              <MapPin className="w-6 h-6 text-purple-600" />
            </div>
            <div className="ml-4">
              <p className="text-sm font-medium text-gray-600">Active Trailers</p>
              <p className="text-2xl font-bold text-gray-900">{stats.activeTrailers}</p>
            </div>
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h2>
          <div className="space-y-3">
            <Link
              to="/inspections/new"
              className="flex items-center p-3 rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-colors"
            >
              <ClipboardCheck className="w-5 h-5 text-blue-600 mr-3" />
              <div>
                <p className="font-medium text-gray-900">Start New Inspection</p>
                <p className="text-sm text-gray-600">Begin temperature and safety check</p>
              </div>
            </Link>
            
            <Link
              to="/trailers"
              className="flex items-center p-3 rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-colors"
            >
              <MapPin className="w-5 h-5 text-green-600 mr-3" />
              <div>
                <p className="font-medium text-gray-900">View All Trailers</p>
                <p className="text-sm text-gray-600">Browse registered food trailers</p>
              </div>
            </Link>

            <Link
              to="/inspections"
              className="flex items-center p-3 rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-colors"
            >
              <Calendar className="w-5 h-5 text-purple-600 mr-3" />
              <div>
                <p className="font-medium text-gray-900">View Inspection History</p>
                <p className="text-sm text-gray-600">Review past inspections</p>
              </div>
            </Link>
          </div>
        </div>

        {/* Recent Inspections */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Recent Inspections</h2>
          {stats.recentInspections.length > 0 ? (
            <div className="space-y-3">
              {stats.recentInspections.map((inspection) => (
                <div key={inspection.id} className="flex items-center justify-between p-3 border border-gray-200 rounded-lg">
                  <div className="flex-1">
                    <p className="font-medium text-gray-900">{inspection.title}</p>
                    <p className="text-sm text-gray-600">{inspection.routeType?.replace('_', ' ')}</p>
                    <p className="text-xs text-gray-500">
                      {new Date(inspection.createdAt).toLocaleDateString()} • 
                      {inspection.totalTrailers} trailers • 
                      {inspection.alertCount} alerts
                    </p>
                  </div>
                  <div className="ml-4">
                    <span className={`px-2 py-1 text-xs font-medium rounded-full ${
                      inspection.status === 'approved' ? 'bg-green-100 text-green-800' :
                      inspection.status === 'submitted' ? 'bg-blue-100 text-blue-800' :
                      inspection.status === 'reviewed' ? 'bg-purple-100 text-purple-800' :
                      'bg-gray-100 text-gray-800'
                    }`}>
                      {inspection.status}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="text-center py-8">
              <div className="text-gray-400 mb-2">
                <svg className="w-12 h-12 mx-auto mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
              </div>
              <p className="text-gray-600 mb-4">No recent inspections found</p>
              <Link 
                to="/inspections/new"
                className="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors"
              >
                Start New Inspection
              </Link>
            </div>
          )}

          <Link 
            to="/inspections"
            className="block text-center text-blue-600 hover:text-blue-800 text-sm font-medium mt-4"
          >
            View All Inspections →
          </Link>
        </div>
      </div>

      {/* Temperature Alerts */}
      <div className="bg-white rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold text-gray-900 mb-4">
          Active Temperature Alerts
        </h2>
        <div className="text-center py-8">
          <div className="text-green-400 mb-2">
            <CheckCircle className="w-12 h-12 mx-auto" />
          </div>
          <p className="text-gray-600 mb-2">No active temperature alerts</p>
          <p className="text-sm text-gray-500">All monitored units are operating within normal parameters</p>
        </div>
      </div>
    </div>
  )
}