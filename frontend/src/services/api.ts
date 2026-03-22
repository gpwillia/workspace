import axios, { AxiosInstance, AxiosResponse } from 'axios'

// API Configuration
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

// Types for authentication
export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  user: User
  token: string
}

// Types for the inspection system
export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: {
    code: string
    message: string
  }
}

export interface User {
  id: number
  username: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  role: 'inspector' | 'admin' | 'supervisor'
  isActive: boolean
  createdAt: string
  updatedAt: string
}

export interface TemperatureReading {
  id: number
  trailerId: number
  compartmentNumber: number
  setpointTemp?: number
  actualTemp?: number
  tempVariance?: number
  isWithinRange: boolean
  createdAt: string
}

export interface Trailer {
  id: number
  inspectionId: number
  trailerNumber: number
  area: string
  slotNumber?: number
  gasLevel: string
  gasLevelNumeric?: number
  notes?: string
  photoUrl?: string
  photoFilename?: string
  gpsLatitude?: number
  gpsLongitude?: number
  gpsAccuracy?: number
  mapsLink?: string
  captureMethod: 'manual' | 'gps' | 'fallback'
  hasAlerts: boolean
  createdAt: string
  updatedAt: string
  temperatureReadings?: TemperatureReading[]
  alerts?: Alert[]
}

export interface Inspection {
  id: number
  title: string
  securityGuardId: number
  status: 'draft' | 'submitted' | 'reviewed' | 'approved'
  routeType?: string
  totalTrailers: number
  alertCount: number
  notes?: string
  createdAt: string
  submittedAt?: string
  reviewedAt?: string
  updatedAt: string
  securityGuard?: User
  trailers?: Trailer[]
  alerts?: Alert[]
}

export interface Alert {
  id: number
  trailerId: number
  inspectionId: number
  alertType: 'high_temp' | 'low_temp' | 'low_gas' | 'missing_data'
  severity: 'low' | 'medium' | 'high'
  title: string
  message: string
  compartmentNumber?: number
  triggerValue?: number
  thresholdValue?: number
  isResolved: boolean
  isAcknowledged: boolean
  resolvedAt?: string
  acknowledgedAt?: string
  createdAt: string
  trailer?: Trailer
  inspection?: Inspection
}

export interface LoginRequest {
  username: string
  password: string
}

export interface CreateInspectionRequest {
  title: string
  routeType?: string
  notes?: string
}

export interface CreateTrailerRequest {
  trailerNumber: number
  area: string
  slotNumber?: number
  gasLevel: string
  notes?: string
  photoUrl?: string
  photoFilename?: string
  gpsLatitude?: number
  gpsLongitude?: number
  gpsAccuracy?: number
  captureMethod?: 'manual' | 'gps' | 'fallback'
  temperatureReadings?: TemperatureReadingRequest[]
}

export interface TemperatureReadingRequest {
  compartmentNumber: number
  setpointTemp?: number
  actualTemp?: number
}

class ApiService {
  private api: AxiosInstance
  private token: string | null = null

  constructor() {
    this.api = axios.create({
      baseURL: API_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
      },
      timeout: 10000,
    })

    // Request interceptor to add auth token
    this.api.interceptors.request.use(
      (config) => {
        if (this.token) {
          config.headers.Authorization = `Bearer ${this.token}`
        }
        return config
      },
      (error) => {
        return Promise.reject(error)
      }
    )

    // Response interceptor to handle errors
    this.api.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response?.status === 401) {
          this.clearAuth()
          window.location.href = '/login'
        }
        return Promise.reject(error)
      }
    )

    this.loadAuth()
  }

  // Auth methods
  public setAuth(token: string): void {
    this.token = token
    localStorage.setItem('auth_token', token)
  }

  public clearAuth(): void {
    this.token = null
    localStorage.removeItem('auth_token')
  }

  private loadAuth(): void {
    const token = localStorage.getItem('auth_token')
    if (token) {
      this.token = token
    }
  }

  public isAuthenticated(): boolean {
    return !!this.token
  }

  // Helper method to handle API responses
  private async handleResponse<T>(promise: Promise<AxiosResponse<ApiResponse<T>>>): Promise<T> {
    try {
      const response = await promise
      if (response.data.success) {
        return response.data.data!
      } else {
        throw new Error(response.data.error?.message || 'API request failed')
      }
    } catch (error: any) {
      if (error.response?.data?.error) {
        throw new Error(error.response.data.error.message)
      }
      throw error
    }
  }

  // Health check
  public async healthCheck(): Promise<{ status: string; timestamp: number; version: string }> {
    const response = await this.api.get('/health')
    return response.data
  }

  // Authentication endpoints
  public async login(credentials: LoginRequest): Promise<{ user: User; token: string }> {
    const response = await this.api.post<{ user: User; token: string }>(
      '/api/v1/auth/login',
      credentials
    )
    const result = response.data
    this.setAuth(result.token)
    return result
  }

  public async logout(): Promise<void> {
    try {
      await this.api.post('/api/v1/auth/logout')
    } finally {
      this.clearAuth()
    }
  }

  // User endpoints
  public async getProfile(): Promise<User> {
    const response = await this.api.get<ApiResponse<User>>('/api/v1/users/profile')
    return this.handleResponse(Promise.resolve(response))
  }

  public async getUsers(): Promise<User[]> {
    const response = await this.api.get<ApiResponse<User[]>>('/api/v1/users')
    return this.handleResponse(Promise.resolve(response))
  }

  // Inspection endpoints
  public async getInspections(): Promise<Inspection[]> {
    const response = await this.api.get<ApiResponse<Inspection[]>>('/api/v1/inspections')
    return this.handleResponse(Promise.resolve(response))
  }

  public async getInspection(id: number, includeTrailers: boolean = true): Promise<Inspection> {
    const response = await this.api.get<ApiResponse<Inspection>>(`/api/v1/inspections/${id}`, {
      params: includeTrailers ? { include_trailers: true } : undefined
    })
    return this.handleResponse(Promise.resolve(response))
  }

  public async createInspection(inspectionData: CreateInspectionRequest): Promise<Inspection> {
    const response = await this.api.post<ApiResponse<Inspection>>('/api/v1/inspections', inspectionData)
    return this.handleResponse(Promise.resolve(response))
  }

  public async updateInspection(id: number, inspectionData: Partial<CreateInspectionRequest>): Promise<Inspection> {
    const response = await this.api.put<ApiResponse<Inspection>>(`/api/v1/inspections/${id}`, inspectionData)
    return this.handleResponse(Promise.resolve(response))
  }

  public async deleteInspection(id: number): Promise<void> {
    await this.api.delete(`/api/v1/inspections/${id}`)
  }

  // Trailer endpoints (within inspections)
  public async createTrailer(inspectionId: number, trailerData: CreateTrailerRequest): Promise<Trailer> {
    const response = await this.api.post<ApiResponse<Trailer>>(`/api/v1/inspections/${inspectionId}/trailers`, trailerData)
    return this.handleResponse(Promise.resolve(response))
  }

  public async getTrailer(id: number, includeTemperatures: boolean = true): Promise<Trailer> {
    const response = await this.api.get<ApiResponse<Trailer>>(`/api/v1/trailers/${id}`, {
      params: includeTemperatures ? { include_temperatures: true } : undefined
    })
    return this.handleResponse(Promise.resolve(response))
  }

  public async updateTrailer(id: number, trailerData: Partial<CreateTrailerRequest>): Promise<Trailer> {
    const response = await this.api.put<ApiResponse<Trailer>>(`/api/v1/trailers/${id}`, trailerData)
    return this.handleResponse(Promise.resolve(response))
  }

  public async deleteTrailer(id: number): Promise<void> {
    await this.api.delete(`/api/v1/trailers/${id}`)
  }

  public async getTrailerStats(id: number): Promise<any> {
    const response = await this.api.get<ApiResponse<any>>(`/api/v1/trailers/${id}/stats`)
    return this.handleResponse(Promise.resolve(response))
  }

  // Alert endpoints
  public async getAlerts(inspectionId?: number): Promise<Alert[]> {
    const response = await this.api.get<ApiResponse<Alert[]>>('/api/v1/alerts', {
      params: inspectionId ? { inspection_id: inspectionId } : undefined
    })
    return this.handleResponse(Promise.resolve(response))
  }

  public async getTrailerAlerts(trailerId: number): Promise<Alert[]> {
    const response = await this.api.get<ApiResponse<Alert[]>>(`/api/v1/trailers/${trailerId}/alerts`)
    return this.handleResponse(Promise.resolve(response))
  }

  public async acknowledgeAlert(id: number): Promise<Alert> {
    const response = await this.api.put<ApiResponse<Alert>>(`/api/v1/alerts/${id}/acknowledge`)
    return this.handleResponse(Promise.resolve(response))
  }

  public async resolveAlert(id: number): Promise<Alert> {
    const response = await this.api.put<ApiResponse<Alert>>(`/api/v1/alerts/${id}/resolve`)
    return this.handleResponse(Promise.resolve(response))
  }

  // Photo upload for trailers
  public async uploadTrailerPhoto(trailerId: number, file: File): Promise<{ photoUrl: string; filename: string }> {
    const formData = new FormData()
    formData.append('photo', file)

    const response = await this.api.post<ApiResponse<{ photoUrl: string; filename: string }>>(
      `/api/v1/trailers/${trailerId}/photo`,
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    )
    return this.handleResponse(Promise.resolve(response))
  }
}

// Export singleton instance
export const apiService = new ApiService()
export default apiService