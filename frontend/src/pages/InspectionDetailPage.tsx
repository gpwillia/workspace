import { useParams, useNavigate, Link } from 'react-router-dom'
import { ArrowLeft, FileText } from 'lucide-react'

export function InspectionDetailPage() {
  const { id } = useParams<{ id: string }>()
  console.log('Inspection ID:', id) // Use the id parameter
  const navigate = useNavigate()

  // Data will come from API based on the id - for now show loading state
  const inspection = null

  if (!inspection) {
    return (
      <div className="min-h-screen bg-gray-50 py-8">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center py-12">
            <div className="text-gray-400 mb-4">
              <FileText className="w-16 h-16 mx-auto" />
            </div>
            <h3 className="text-lg font-medium text-gray-900 mb-2">Inspection not found</h3>
            <p className="text-gray-600 mb-6">
              The inspection you're looking for doesn't exist or may have been removed.
            </p>
            <div className="space-x-4">
              <button 
                onClick={() => navigate(-1)}
                className="inline-flex items-center px-4 py-2 bg-gray-600 text-white rounded-md hover:bg-gray-700 transition-colors"
              >
                <ArrowLeft className="w-4 h-4 mr-2" />
                Go Back
              </button>
              <Link 
                to="/inspections"
                className="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors"
              >
                View All Inspections
              </Link>
            </div>
          </div>
        </div>
      </div>
    )
  }

  // This code would handle the actual inspection display when data is available
  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center py-12">
          <p className="text-gray-600">Loading inspection data...</p>
        </div>
      </div>
    </div>
  )
}