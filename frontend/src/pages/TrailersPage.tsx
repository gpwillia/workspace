import { useState, useEffect } from 'react'
import { Calendar, MapPin, AlertCircle, Eye, Edit, Trash2, Filter } from 'lucide-react'
import api from '../services/api'
import type { Inspection, Trailer } from '../services/api'

export function TrailersPage() {
  const [inspections, setInspections] = useState<Inspection[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  
  // Filter states
  const [filters, setFilters] = useState({
    trailerNumber: '',
    location: '',
    gasLevel: ''
  })
  
  const [expandedInspections, setExpandedInspections] = useState<Set<number>>(new Set())

  useEffect(() => {
    loadInspections()
  }, [])

  const loadInspections = async () => {
    try {
      setLoading(true)
      const data = await api.getInspections()
      setInspections(data)
    } catch (err) {
      setError('Failed to load inspections')
      console.error('Error loading inspections:', err)
    } finally {
      setLoading(false)
    }
  }

  const toggleInspection = (inspectionId: number) => {
    const newExpanded = new Set(expandedInspections)
    if (newExpanded.has(inspectionId)) {
      newExpanded.delete(inspectionId)
    } else {
      newExpanded.add(inspectionId)
    }
    setExpandedInspections(newExpanded)
  }

  const filterTrailers = (trailers: Trailer[] | undefined): Trailer[] => {
    if (!trailers) return []
    
    return trailers.filter(trailer => {
      const matchesTrailerNumber = !filters.trailerNumber || 
        trailer.trailerNumber.toString().includes(filters.trailerNumber)
      
      const matchesLocation = !filters.location || 
        trailer.area === filters.location
        
      const matchesGasLevel = !filters.gasLevel || 
        trailer.gasLevel === filters.gasLevel
      
      return matchesTrailerNumber && matchesLocation && matchesGasLevel
    })
  }

  const formatDateTime = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  const getStatusBadge = (status: string) => {
    const colors = {
      draft: 'bg-gray-100 text-gray-800',
      submitted: 'bg-blue-100 text-blue-800',
      reviewed: 'bg-yellow-100 text-yellow-800',
      approved: 'bg-green-100 text-green-800'
    }
    
    return (
      <span className={`px-2 py-1 text-xs font-medium rounded-full ${colors[status as keyof typeof colors] || 'bg-gray-100 text-gray-800'}`}>
        {status.charAt(0).toUpperCase() + status.slice(1)}
      </span>
    )
  }

  const getTrailerImage = (trailerNumber: number) => {
    // Generate a placeholder image based on trailer number
    return `https://via.placeholder.com/40x40/3B82F6/FFFFFF?text=${trailerNumber}`
  }

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center">Loading trailers...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center text-red-600">{error}</div>
      </div>
    )
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-3xl font-bold">Trailers</h1>
        <button 
          onClick={loadInspections}
          className="btn-primary"
        >
          Refresh
        </button>
      </div>

      {/* Filters Section */}
      <div className="card mb-8">
        <div className="card-header">
          <div className="flex items-center space-x-2">
            <Filter className="w-5 h-5" />
            <h3 className="card-title text-lg">Filters</h3>
          </div>
        </div>
        <div className="card-content">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label className="block text-sm font-medium mb-2">Trailer #</label>
              <input
                type="text"
                className="input"
                placeholder="Enter trailer number..."
                value={filters.trailerNumber}
                onChange={(e) => setFilters({...filters, trailerNumber: e.target.value})}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-2">Location</label>
              <select 
                className="input"
                value={filters.location}
                onChange={(e) => setFilters({...filters, location: e.target.value})}
              >
                <option value="">All Locations</option>
                <option value="PAD">PAD</option>
                <option value="MP">MP</option>
                {/* Future location options - comment out for now */}
                {/* <option value="DOCK">DOCK</option> */}
                {/* <option value="YARD">YARD</option> */}
                {/* <option value="SHED">SHED</option> */}
                {/* <option value="ZONE_A">ZONE A</option> */}
                {/* <option value="ZONE_B">ZONE B</option> */}
                {/* <option value="ZONE_C">ZONE C</option> */}
                {/* <option value="ZONE_D">ZONE D</option> */}
                {/* <option value="EAST">EAST</option> */}
                {/* <option value="WEST">WEST</option> */}
                {/* <option value="NORTH">NORTH</option> */}
                {/* <option value="SOUTH">SOUTH</option> */}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium mb-2">Gas Levels</label>
              <select 
                className="input"
                value={filters.gasLevel}
                onChange={(e) => setFilters({...filters, gasLevel: e.target.value})}
              >
                <option value="">All Levels</option>
                <option value="Full">Full</option>
                <option value="7/8">7/8</option>
                <option value="3/4">3/4</option>
                <option value="5/8">5/8</option>
                <option value="1/2">1/2</option>
                <option value="3/8">3/8</option>
                <option value="1/4">1/4</option>
                <option value="1/8">1/8</option>
                <option value="Empty">Empty</option>
              </select>
            </div>
          </div>
        </div>
      </div>

      {/* Inspections List */}
      <div className="space-y-4">
        {inspections.map((inspection) => {
          const isExpanded = expandedInspections.has(inspection.id)
          const filteredTrailers = filterTrailers(inspection.trailers)
          
          return (
            <div key={inspection.id} className="card">
              {/* Inspection Header */}
              <div 
                className="card-header cursor-pointer hover:bg-gray-50 border-b" 
                onClick={() => toggleInspection(inspection.id)}
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center space-x-4">
                    <div className="flex items-center space-x-2">
                      <Calendar className="w-5 h-5 text-gray-500" />
                      <div>
                        <h3 className="font-semibold text-lg">{inspection.title}</h3>
                        <p className="text-sm text-gray-600">
                          {formatDateTime(inspection.createdAt)} | {getStatusBadge(inspection.status)} | 
                          Security Guard: {inspection.securityGuard?.firstName} {inspection.securityGuard?.lastName || 'Unassigned'}
                        </p>
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center space-x-4">
                    <span className="text-sm text-gray-500">
                      {inspection.totalTrailers} trailers
                    </span>
                    {inspection.alertCount > 0 && (
                      <div className="flex items-center space-x-1 text-red-600">
                        <AlertCircle className="w-4 h-4" />
                        <span className="text-sm">{inspection.alertCount} alerts</span>
                      </div>
                    )}
                    <div className="text-gray-400">
                      {isExpanded ? '−' : '+'}
                    </div>
                  </div>
                </div>
              </div>

              {/* Trailers Table */}
              {isExpanded && (
                <div className="card-content p-0">
                  <div className="overflow-x-auto">
                    <table className="w-full">
                      <thead className="bg-gray-50 border-b">
                        <tr>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Image</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Trailer #</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Location</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Gas Level</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Status</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Security Guard</th>
                          <th className="text-left py-3 px-4 font-medium text-gray-600">Actions</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-gray-200">
                        {filteredTrailers.length === 0 ? (
                          <tr>
                            <td colSpan={7} className="text-center py-8 text-gray-500">
                              {inspection.trailers?.length === 0 ? 'No trailers in this inspection' : 'No trailers match the current filters'}
                            </td>
                          </tr>
                        ) : (
                          filteredTrailers.map((trailer) => (
                            <tr key={trailer.id} className="hover:bg-gray-50">
                              <td className="py-3 px-4">
                                <img 
                                  src={getTrailerImage(trailer.trailerNumber)}
                                  alt={`Trailer ${trailer.trailerNumber}`}
                                  className="w-10 h-10 rounded object-cover"
                                />
                              </td>
                              <td className="py-3 px-4 font-medium">{trailer.trailerNumber}</td>
                              <td className="py-3 px-4">
                                <div className="flex items-center space-x-1">
                                  <MapPin className="w-4 h-4 text-gray-400" />
                                  <span>{trailer.area}</span>
                                  {trailer.slotNumber && <span className="text-gray-500">#{trailer.slotNumber}</span>}
                                </div>
                              </td>
                              <td className="py-3 px-4">
                                <div className={`px-2 py-1 text-xs font-medium rounded ${
                                  trailer.gasLevel === '1/8' || trailer.gasLevel === 'Empty' 
                                    ? 'bg-red-100 text-red-800'
                                    : trailer.gasLevel === '1/4' || trailer.gasLevel === '3/8'
                                    ? 'bg-yellow-100 text-yellow-800'
                                    : 'bg-green-100 text-green-800'
                                }`}>
                                  {trailer.gasLevel}
                                </div>
                              </td>
                              <td className="py-3 px-4">
                                {trailer.hasAlerts ? (
                                  <div className="flex items-center space-x-1 text-red-600">
                                    <AlertCircle className="w-4 h-4" />
                                    <span className="text-sm">Alert</span>
                                  </div>
                                ) : (
                                  <span className="text-green-600 text-sm">OK</span>
                                )}
                              </td>
                              <td className="py-3 px-4 text-sm">
                                {inspection.securityGuard?.firstName} {inspection.securityGuard?.lastName || 'Unassigned'}
                              </td>
                              <td className="py-3 px-4">
                                <div className="flex space-x-2">
                                  <button className="text-blue-600 hover:text-blue-800">
                                    <Eye className="w-4 h-4" />
                                  </button>
                                  <button className="text-gray-600 hover:text-gray-800">
                                    <Edit className="w-4 h-4" />
                                  </button>
                                  <button className="text-red-600 hover:text-red-800">
                                    <Trash2 className="w-4 h-4" />
                                  </button>
                                </div>
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
            </div>
          )
        })}
        
        {inspections.length === 0 && (
          <div className="text-center py-12 text-gray-500">
            No inspections found. <a href="/inspections/new" className="text-blue-600 hover:underline">Create your first inspection</a>
          </div>
        )}
      </div>
    </div>
  )
}