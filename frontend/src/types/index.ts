// API Response types
export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

export interface ApiError {
  success: false
  error: {
    code: string
    message: string
    details?: Array<{
      field: string
      message: string
    }>
  }
}

// User types
export interface User {
  id: number
  email: string
  firstName: string
  lastName: string
  phone?: string
  role: 'user' | 'owner' | 'admin'
  createdAt: string
  updatedAt: string
}

export interface AuthTokens {
  token: string
  refreshToken?: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  email: string
  password: string
  firstName: string
  lastName: string
}

// Food Trailer types
export interface FoodTrailer {
  id: number
  name: string
  description: string
  cuisine: string
  location: Location
  status: 'open' | 'closed' | 'busy'
  hours: Record<string, string>
  rating: number
  reviewCount: number
  imageUrl?: string
  ownerId: number
  createdAt: string
  updatedAt: string
}

export interface Location {
  address: string
  latitude: number
  longitude: number
}

// Menu types
export interface MenuItem {
  id: number
  name: string
  description: string
  price: number
  category: string
  available: boolean
  imageUrl?: string
  trailerId: number
}

// Order types
export interface Order {
  id: number
  trailerId: number
  userId: number
  status: OrderStatus
  items: OrderItem[]
  total: number
  customerInfo: CustomerInfo
  estimatedTime?: number
  createdAt: string
  updatedAt: string
}

export interface OrderItem {
  id: number
  menuItemId: number
  quantity: number
  price: number
  specialInstructions?: string
  menuItem?: MenuItem
}

export interface CustomerInfo {
  phone: string
  notes?: string
}

export type OrderStatus = 
  | 'pending'
  | 'confirmed'
  | 'preparing'
  | 'ready'
  | 'completed'
  | 'cancelled'

export interface CreateOrderRequest {
  trailerId: number
  items: Array<{
    menuItemId: number
    quantity: number
    specialInstructions?: string
  }>
  customerInfo: CustomerInfo
}

// Search and Filter types
export interface TrailerFilters {
  location?: string
  cuisine?: string
  status?: string
  maxDistance?: number
  priceRange?: string
}

export interface SearchParams {
  q?: string
  lat?: number
  lng?: number
  radius?: number
}

export interface PaginationParams {
  page: number
  limit: number
}

export interface PaginatedResponse<T> {
  data: T[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
  }
}

// WebSocket Event types
export interface WebSocketEvent<T = any> {
  event: string
  data: T
}

export interface OrderStatusUpdate {
  orderId: number
  status: OrderStatus
  estimatedTime?: number
}

export interface TrailerLocationUpdate {
  trailerId: number
  location: Location
}