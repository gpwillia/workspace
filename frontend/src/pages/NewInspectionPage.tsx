import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { MapPin, Thermometer, Camera, Save, ArrowLeft, Fuel, Plus, Minus } from 'lucide-react'
import { apiService } from '../services/api'

interface TemperatureReading {
  compartmentNumber: number
  setpointTemp: string
  actualTemp: string
}

export function NewInspectionPage() {
  const navigate = useNavigate()
  const [currentInspectionId, setCurrentInspectionId] = useState<number | null>(null)
  const [addedTrailers, setAddedTrailers] = useState<number[]>([])
  const [formData, setFormData] = useState({
    trailerNumber: '',
    area: '',
    slotNumber: '',
    gasLevel: '',
    notes: ''
  })

  const [temperatureReadings, setTemperatureReadings] = useState<TemperatureReading[]>([
    { compartmentNumber: 1, setpointTemp: '', actualTemp: '' }
  ])

  const [location, setLocation] = useState({
    latitude: null as number | null,
    longitude: null as number | null,
    accuracy: null as number | null,
    method: 'manual' as 'manual' | 'gps'
  })

  const [photos, setPhotos] = useState<File[]>([])

  // Gas level options with their display names
  const gasLevelOptions = [
    { value: 'Full', label: 'Full' },
    { value: '7/8', label: '7/8' },
    { value: '3/4', label: '3/4' },
    { value: '5/8', label: '5/8' },
    { value: '1/2', label: '1/2' },
    { value: '3/8', label: '3/8' },
    { value: '1/4', label: '1/4' },
    { value: '1/8', label: '1/8' }
  ]

  // Get GPS location on component mount
  useEffect(() => {
    if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (position) => {
          setLocation({
            latitude: position.coords.latitude,
            longitude: position.coords.longitude,
            accuracy: position.coords.accuracy,
            method: 'gps'
          })
        },
        (error) => {
          console.log('GPS not available:', error)
          // Keep manual mode as fallback
        },
        { enableHighAccuracy: true, timeout: 10000 }
      )
    }
  }, [])

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value } = e.target
    setFormData(prev => ({
      ...prev,
      [name]: value
    }))
  }

  const handleTemperatureChange = (index: number, field: 'setpointTemp' | 'actualTemp', value: string) => {
    setTemperatureReadings(prev => 
      prev.map((reading, i) => 
        i === index ? { ...reading, [field]: value } : reading
      )
    )
  }

  const addCompartment = () => {
    const nextCompartmentNumber = Math.max(...temperatureReadings.map(r => r.compartmentNumber)) + 1
    setTemperatureReadings(prev => [
      ...prev,
      { compartmentNumber: nextCompartmentNumber, setpointTemp: '', actualTemp: '' }
    ])
  }

  const removeCompartment = (index: number) => {
    if (temperatureReadings.length > 1) {
      setTemperatureReadings(prev => prev.filter((_, i) => i !== index))
    }
  }

  const handlePhotoUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files) {
      setPhotos(Array.from(e.target.files))
    }
  }

  const getGpsAccuracyColor = () => {
    if (!location.accuracy) return 'text-gray-600'
    if (location.accuracy <= 5) return 'text-green-600'
    if (location.accuracy <= 10) return 'text-yellow-600'
    return 'text-red-600'
  }

  const getTemperatureVariance = (setpoint: string, actual: string) => {
    const setpointNum = parseFloat(setpoint)
    const actualNum = parseFloat(actual)
    if (!setpoint || !actual || isNaN(setpointNum) || isNaN(actualNum)) return null
    return actualNum - setpointNum
  }

  const getVarianceColor = (variance: number | null) => {
    if (variance === null) return 'text-gray-600'
    if (Math.abs(variance) <= 2) return 'text-green-600'
    if (Math.abs(variance) <= 5) return 'text-yellow-600'
    return 'text-red-600'
  }

  const getGasLevelColor = (gasLevel: string) => {
    switch (gasLevel) {
      case 'Full':
      case '7/8':
      case '3/4':
        return 'text-green-600 bg-green-50 border-green-200'
      case '5/8':
      case '1/2':
        return 'text-yellow-600 bg-yellow-50 border-yellow-200'
      case '3/8':
      case '1/4':
        return 'text-orange-600 bg-orange-50 border-orange-200'
      case '1/8':
        return 'text-red-600 bg-red-50 border-red-200'
      default:
        return 'text-gray-600 bg-gray-50 border-gray-200'
    }
  }

  const resetForm = () => {
    setFormData({
      trailerNumber: '',
      area: '',
      slotNumber: '',
      gasLevel: '',
      notes: ''
    })
    setTemperatureReadings([
      { compartmentNumber: 1, setpointTemp: '', actualTemp: '' }
    ])
    setPhotos([])
    // Keep GPS location for next trailer
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    
    try {
      let inspectionId = currentInspectionId
      
      // Create inspection only if this is the first trailer
      if (!inspectionId) {
        const inspection = await apiService.createInspection({
          title: `Field Inspection - ${new Date().toLocaleDateString()}`,
          routeType: 'field_inspection',
          notes: 'Multi-trailer field inspection'
        })
        inspectionId = inspection.id
        setCurrentInspectionId(inspectionId)
        console.log('Created new inspection:', inspection)
      }
      
      // Add the trailer to the inspection
      const trailerData = {
        trailerNumber: parseInt(formData.trailerNumber),
        area: formData.area.toUpperCase(),
        slotNumber: formData.slotNumber ? parseInt(formData.slotNumber) : undefined,
        gasLevel: formData.gasLevel,
        notes: formData.notes || undefined,
        gpsLatitude: location.latitude || undefined,
        gpsLongitude: location.longitude || undefined,
        gpsAccuracy: location.accuracy || undefined,
        captureMethod: location.method,
        temperatureReadings: temperatureReadings.filter(r => 
          r.setpointTemp || r.actualTemp
        ).map(r => ({
          compartmentNumber: r.compartmentNumber,
          setpointTemp: r.setpointTemp ? parseFloat(r.setpointTemp) : undefined,
          actualTemp: r.actualTemp ? parseFloat(r.actualTemp) : undefined
        }))
      }
      
      const trailer = await apiService.createTrailer(inspectionId, trailerData)
      console.log('Added trailer:', trailer)
      
      // Handle photo uploads if any
      if (photos.length > 0) {
        try {
          const photoResult = await apiService.uploadTrailerPhoto(trailer.id, photos[0])
          console.log('Uploaded photo:', photoResult)
        } catch (error) {
          console.warn('Photo upload failed:', error)
        }
      }
      
      // Add to list of added trailers
      setAddedTrailers(prev => [...prev, trailer.trailerNumber])
      
      // Reset form for next trailer
      resetForm()
      
      // Show success message
      alert(`Trailer ${trailer.trailerNumber} added successfully! You can now add another trailer to this inspection.`)
      
    } catch (error) {
      console.error('Failed to add trailer:', error)
      alert(`Failed to add trailer: ${error}`)
    }
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center">
        <button
          onClick={() => navigate(-1)}
          className="mr-4 p-2 text-gray-600 hover:text-gray-900"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <div>
          <h1 className="text-2xl font-bold text-gray-900">
            {currentInspectionId ? 'Add Another Trailer' : 'New Trailer Inspection'}
          </h1>
          <p className="text-gray-600">
            {currentInspectionId 
              ? `Adding trailers to inspection #${currentInspectionId} - ${addedTrailers.length} trailer(s) added`
              : 'Conduct a field trailer inspection with temperature and gas monitoring'
            }
          </p>
          {addedTrailers.length > 0 && (
            <div className="mt-2 flex flex-wrap gap-2">
              {addedTrailers.map((trailerNum, index) => (
                <span key={index} className="px-2 py-1 bg-green-100 text-green-800 text-sm rounded-full">
                  Trailer {trailerNum} ✓
                </span>
              ))}
            </div>
          )}
        </div>
      </div>

      <form onSubmit={handleSubmit} className="space-y-6">
        {/* Basic Information */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Trailer Identification</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Trailer Number
              </label>
              <input
                type="number"
                name="trailerNumber"
                value={formData.trailerNumber}
                onChange={handleInputChange}
                placeholder="101"
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                required
              />
              <p className="text-xs text-gray-600 mt-1">Enter numeric trailer ID</p>
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Area Code
              </label>
              <input
                type="text"
                name="area"
                value={formData.area}
                onChange={handleInputChange}
                placeholder="PAD, MP, etc."
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 uppercase"
                required
                maxLength={10}
              />
              <p className="text-xs text-gray-600 mt-1">Site area designation</p>
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Slot Number (Optional)
              </label>
              <input
                type="number"
                name="slotNumber"
                value={formData.slotNumber}
                onChange={handleInputChange}
                placeholder="1"
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
              <p className="text-xs text-gray-600 mt-1">Slot within area</p>
            </div>
          </div>
        </div>

        {/* Gas Level */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            <Fuel className="w-5 h-5 inline mr-2" />
            Gas Level Monitoring
          </h2>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Current Gas Level
              </label>
              <select
                name="gasLevel"
                value={formData.gasLevel}
                onChange={handleInputChange}
                className={`w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 ${getGasLevelColor(formData.gasLevel)}`}
                required
              >
                <option value="">Select gas level...</option>
                {gasLevelOptions.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
              {formData.gasLevel === '1/8' && (
                <div className="mt-2 p-2 bg-red-50 border border-red-200 rounded-lg">
                  <p className="text-sm text-red-800">⚠️ Low Gas Alert - Refill Required</p>
                </div>
              )}
            </div>
          </div>
        </div>
        {/* Compartment Temperature Readings */}
        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-semibold text-gray-900">
              <Thermometer className="w-5 h-5 inline mr-2" />
              Compartment Temperature Readings
            </h2>
            <button
              type="button"
              onClick={addCompartment}
              className="flex items-center px-3 py-2 text-sm bg-blue-50 text-blue-700 border border-blue-200 rounded-lg hover:bg-blue-100"
            >
              <Plus className="w-4 h-4 mr-1" />
              Add Compartment
            </button>
          </div>
          
          <div className="space-y-4">
            {temperatureReadings.map((reading, index) => {
              const variance = getTemperatureVariance(reading.setpointTemp, reading.actualTemp)
              
              return (
                <div key={index} className="grid grid-cols-1 md:grid-cols-4 gap-4 p-4 border border-gray-200 rounded-lg">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Compartment #{reading.compartmentNumber}
                    </label>
                    <div className="flex items-center">
                      <span className="text-sm text-gray-600">Comp {reading.compartmentNumber}</span>
                      {temperatureReadings.length > 1 && (
                        <button
                          type="button"
                          onClick={() => removeCompartment(index)}
                          className="ml-2 p-1 text-red-500 hover:text-red-700"
                        >
                          <Minus className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Setpoint Temp (°F)
                    </label>
                    <input
                      type="number"
                      step="0.1"
                      value={reading.setpointTemp}
                      onChange={(e) => handleTemperatureChange(index, 'setpointTemp', e.target.value)}
                      placeholder="-10.0"
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Actual Temp (°F)
                    </label>
                    <input
                      type="number"
                      step="0.1"
                      value={reading.actualTemp}
                      onChange={(e) => handleTemperatureChange(index, 'actualTemp', e.target.value)}
                      placeholder="-8.5"
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                    />
                  </div>
                  
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Variance
                    </label>
                    <div className={`px-3 py-2 border rounded-lg ${variance !== null ? getVarianceColor(variance) : 'border-gray-200'}`}>
                      {variance !== null ? (
                        <span className="font-medium">
                          {variance > 0 ? '+' : ''}{variance.toFixed(1)}°F
                        </span>
                      ) : (
                        <span className="text-gray-400">--</span>
                      )}
                    </div>
                    {variance !== null && Math.abs(variance) > 2 && (
                      <p className="text-xs text-red-600 mt-1">Outside tolerance</p>
                    )}
                  </div>
                </div>
              )
            })}
          </div>
        </div>

        {/* GPS Location */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            <MapPin className="w-5 h-5 inline mr-2" />
            GPS Location
          </h2>
          
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Latitude
              </label>
              <input
                type="number"
                step="any"
                value={location.latitude || ''}
                readOnly
                placeholder="Detecting..."
                className="w-full px-3 py-2 border border-gray-300 rounded-lg bg-gray-50"
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Longitude
              </label>
              <input
                type="number"
                step="any"
                value={location.longitude || ''}
                readOnly
                placeholder="Detecting..."
                className="w-full px-3 py-2 border border-gray-300 rounded-lg bg-gray-50"
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Accuracy
              </label>
              <div className={`px-3 py-2 border rounded-lg bg-gray-50 ${getGpsAccuracyColor()}`}>
                {location.accuracy ? `±${location.accuracy.toFixed(1)}m` : 'Detecting...'}
              </div>
            </div>
          </div>

          <div className="mt-4 p-3 bg-blue-50 border border-blue-200 rounded-lg">
            <div className="flex items-center">
              <span className="text-sm text-blue-900">
                📍 Method: {location.method === 'gps' ? 'GPS Auto-detected' : 'Manual Entry'}
              </span>
              {location.latitude && location.longitude && (
                <a
                  href={`https://www.google.com/maps?q=${location.latitude},${location.longitude}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="ml-4 text-sm text-blue-600 hover:text-blue-800"
                >
                  View on Maps →
                </a>
              )}
            </div>
          </div>
        </div>

        {/* Photos */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            <Camera className="w-5 h-5 inline mr-2" />
            Photos
          </h2>
          <div className="border-2 border-dashed border-gray-300 rounded-lg p-6">
            <input
              type="file"
              accept="image/*"
              multiple
              onChange={handlePhotoUpload}
              className="hidden"
              id="photo-upload"
            />
            <label
              htmlFor="photo-upload"
              className="cursor-pointer flex flex-col items-center justify-center"
            >
              <Camera className="w-8 h-8 text-gray-400 mb-2" />
              <span className="text-sm text-gray-600">
                Click to upload photos or drag and drop
              </span>
              <span className="text-xs text-gray-500 mt-1">
                PNG, JPG, GIF up to 10MB each
              </span>
            </label>
          </div>
          
          {photos.length > 0 && (
            <div className="mt-4">
              <p className="text-sm text-gray-700 mb-2">
                {photos.length} photo{photos.length !== 1 ? 's' : ''} selected
              </p>
              <div className="grid grid-cols-2 md:grid-cols-4 gap-2">
                {photos.map((photo, index) => (
                  <div key={index} className="text-xs text-gray-600 p-2 bg-gray-50 rounded">
                    {photo.name}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Notes */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Additional Notes</h2>
          <textarea
            name="notes"
            value={formData.notes}
            onChange={handleInputChange}
            rows={4}
            placeholder="Enter any additional observations, maintenance notes, or recommendations..."
            className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
          />
        </div>

        {/* Submit Button */}
        <div className="flex justify-end space-x-4">
          {currentInspectionId && (
            <button
              type="button"
              onClick={() => navigate('/')}
              className="px-6 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700 flex items-center"
            >
              <Save className="w-4 h-4 mr-2" />
              Finish Inspection ({addedTrailers.length} trailers)
            </button>
          )}
          <button
            type="button"
            onClick={() => navigate(-1)}
            className="px-6 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={!formData.trailerNumber || !formData.area || !formData.gasLevel}
            className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:bg-gray-400 disabled:cursor-not-allowed flex items-center"
          >
            <Plus className="w-4 h-4 mr-2" />
            {currentInspectionId ? 'Add Another Trailer' : 'Start Inspection'}
          </button>
        </div>
      </form>
    </div>
  )
}