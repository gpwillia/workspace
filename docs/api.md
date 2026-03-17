# API Documentation

## Base URL

- **Development**: `http://localhost:8080`
- **Production**: `https://api.foodtrailer.aws.com`

## Authentication

The API uses JWT (JSON Web Tokens) for authentication.

### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "role": "user",
      "createdAt": "2024-01-01T00:00:00Z"
    }
  }
}
```

### Using Authentication
Include the JWT token in the Authorization header:
```http
Authorization: Bearer <token>
```

## API Endpoints

### Authentication Endpoints

#### POST /api/v1/auth/register
Register a new user account.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "firstName": "John",
  "lastName": "Doe"
}
```

#### POST /api/v1/auth/login
Authenticate user and receive JWT token.

#### POST /api/v1/auth/logout
Logout user and invalidate token.

#### POST /api/v1/auth/refresh
Refresh JWT token.

### User Endpoints

#### GET /api/v1/users/profile
Get current user profile (requires authentication).

#### PUT /api/v1/users/profile
Update user profile (requires authentication).

**Request:**
```json
{
  "firstName": "John",
  "lastName": "Doe",
  "phone": "+1234567890"
}
```

### Food Trailer Endpoints

#### GET /api/v1/trailers
Get list of food trailers.

**Query Parameters:**
- `location` (string): Filter by location
- `cuisine` (string): Filter by cuisine type
- `status` (string): Filter by status (open, closed)
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20)

**Response:**
```json
{
  "success": true,
  "data": {
    "trailers": [
      {
        "id": 1,
        "name": "Taco Paradise",
        "description": "Authentic Mexican tacos",
        "cuisine": "Mexican",
        "location": {
          "address": "123 Main St, Phoenix, AZ",
          "latitude": 33.4484,
          "longitude": -112.0740
        },
        "status": "open",
        "hours": {
          "monday": "11:00-21:00",
          "tuesday": "11:00-21:00"
        },
        "rating": 4.5,
        "imageUrl": "https://example.com/trailer1.jpg"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 50,
      "totalPages": 3
    }
  }
}
```

#### GET /api/v1/trailers/{id}
Get specific food trailer details.

#### POST /api/v1/trailers
Create new food trailer (requires authentication + owner role).

#### PUT /api/v1/trailers/{id}
Update food trailer (requires authentication + ownership).

#### DELETE /api/v1/trailers/{id}
Delete food trailer (requires authentication + ownership).

### Menu Endpoints

#### GET /api/v1/trailers/{id}/menu
Get menu items for a specific trailer.

#### POST /api/v1/trailers/{id}/menu
Add menu item (requires authentication + ownership).

**Request:**
```json
{
  "name": "Beef Taco",
  "description": "Seasoned beef with fresh toppings",
  "price": 3.50,
  "category": "tacos",
  "available": true,
  "imageUrl": "https://example.com/beef-taco.jpg"
}
```

#### PUT /api/v1/menu/{itemId}
Update menu item.

#### DELETE /api/v1/menu/{itemId}
Delete menu item.

### Order Endpoints

#### POST /api/v1/orders
Create new order (requires authentication).

**Request:**
```json
{
  "trailerId": 1,
  "items": [
    {
      "menuItemId": 1,
      "quantity": 2,
      "specialInstructions": "Extra spicy"
    }
  ],
  "customerInfo": {
    "phone": "+1234567890",
    "notes": "Call when ready"
  }
}
```

#### GET /api/v1/orders
Get user's orders (requires authentication).

#### GET /api/v1/orders/{id}
Get specific order details.

#### PUT /api/v1/orders/{id}/status
Update order status (trailer owner only).

### Location Endpoints

#### GET /api/v1/locations/search
Search for locations.

**Query Parameters:**
- `q` (string): Search query
- `lat` (float): Latitude
- `lng` (float): Longitude
- `radius` (int): Search radius in miles

## Response Format

All API responses follow this standard format:

### Success Response
```json
{
  "success": true,
  "data": {
    // Response data here
  },
  "message": "Optional success message"
}
```

### Error Response
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input data",
    "details": [
      {
        "field": "email",
        "message": "Email is required"
      }
    ]
  }
}
```

## Status Codes

- **200**: Success
- **201**: Created
- **400**: Bad Request
- **401**: Unauthorized
- **403**: Forbidden
- **404**: Not Found
- **422**: Validation Error
- **500**: Internal Server Error

## Rate Limiting

API requests are limited to:
- **Authenticated users**: 1000 requests per hour
- **Anonymous users**: 100 requests per hour

Rate limit headers are included in responses:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1640995200
```

## WebSocket Events

For real-time updates, connect to: `ws://localhost:8080/ws`

### Events

#### Order Status Updates
```json
{
  "event": "order_status_updated",
  "data": {
    "orderId": 123,
    "status": "preparing",
    "estimatedTime": "15 minutes"
  }
}
```

#### Trailer Location Updates
```json
{
  "event": "trailer_location_updated",
  "data": {
    "trailerId": 1,
    "location": {
      "latitude": 33.4484,
      "longitude": -112.0740
    }
  }
}
```

## Testing

### Swagger UI
Interactive API documentation available at: `http://localhost:8080/swagger`

### Postman Collection
Import the Postman collection from: `/docs/api/postman_collection.json`

### Sample cURL Commands

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Get trailers
curl -X GET http://localhost:8080/api/v1/trailers \
  -H "Authorization: Bearer YOUR_TOKEN"

# Create order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"trailerId":1,"items":[{"menuItemId":1,"quantity":2}]}'
```