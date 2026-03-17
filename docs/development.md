# Development Guide

## Getting Started

This guide will help you set up the development environment for the AZ Food Trailer Temp project.

## Prerequisites

- **Node.js**: Version 18 or higher
- **Go**: Version 1.21 or higher  
- **Docker**: Latest stable version
- **Git**: For version control
- **VS Code**: Recommended editor with extensions

### Recommended VS Code Extensions

- Go (official Google extension)
- TypeScript and JavaScript Language Features
- Prettier - Code formatter
- ESLint
- Docker
- Thunder Client (for API testing)
- GitLens
- Terraform

## Initial Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd az-food-trailer-temp
   ```

2. **Copy environment file**
   ```bash
   copy .env.example .env
   ```
   Edit `.env` with your local configuration values.

3. **Start infrastructure services**
   ```bash
   docker-compose up -d postgres redis
   ```

## Frontend Development

The frontend is a React application built with Vite.

### Setup
```bash
cd frontend
npm install
npm run dev
```

### Available Scripts
- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build
- `npm run lint` - Run ESLint
- `npm run type-check` - Run TypeScript compiler

### Architecture
- **Components**: Reusable UI components in `/src/components/`
- **Pages**: Route-based page components in `/src/pages/`
- **Services**: API calls and external services in `/src/services/`
- **Types**: TypeScript type definitions in `/src/types/`
- **Utils**: Helper functions in `/src/utils/`

## Backend Development

The backend is a Go API using the Fiber framework.

### Setup
```bash
cd backend
go mod tidy
go run main.go
```

### Available Commands
- `go run main.go` - Start development server
- `go test ./...` - Run all tests
- `go build` - Build binary
- `make migrate-up` - Run database migrations
- `make migrate-down` - Rollback migrations

### Architecture
- **Main**: Application entry point
- **Handlers**: HTTP request handlers
- **Models**: Data structures and database models
- **Services**: Business logic layer
- **Middleware**: HTTP middleware
- **Config**: Configuration management

## Database

### Local Development
- PostgreSQL runs in Docker (port 5432)
- pgAdmin available at http://localhost:5050
- Default credentials in `.env.example`

### Migrations
```bash
cd backend
make migrate-up    # Apply migrations
make migrate-down  # Rollback migrations
make migration name=create_users  # Create new migration
```

## Testing

### Frontend Testing
```bash
cd frontend
npm run test        # Run unit tests
npm run test:e2e    # Run end-to-end tests
```

### Backend Testing
```bash
cd backend
go test ./...       # Run all tests
go test -v ./...    # Verbose output
go test -cover ./...  # With coverage
```

## Code Quality

### Formatting
- Frontend: Prettier + ESLint
- Backend: `go fmt` + `golangci-lint`

### Pre-commit Hooks
Install and configure husky for automated code quality checks:
```bash
npm install -g husky
husky install
```

## Debugging

### VS Code Debugging
Launch configurations are provided in `.vscode/launch.json`:
- Debug Frontend (React)
- Debug Backend (Go)
- Debug Tests

### API Testing
- Thunder Client (VS Code extension)
- Swagger UI at http://localhost:8080/swagger
- Postman collection in `/docs/api/`

## Environment Variables

Local development uses `.env` file. See `.env.example` for required variables.

### Environment-specific files:
- `.env` - Local development
- `.env.test` - Test environment
- `.env.production` - Production (deployed via Terraform)

## Deployment

See [deployment.md](deployment.md) for production deployment instructions.