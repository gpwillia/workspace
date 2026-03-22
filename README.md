# AZ Food Trailer Temp

A comprehensive food trailer management platform built with a modern tech stack.

## Project Structure

```
├── frontend/           # React + Vite frontend application
├── backend/           # Go API service
├── infra/            # Infrastructure as Code
│   └── terraform/    # Terraform configurations
├── docs/            # Architecture and API documentation
├── docker-compose.yml # Local development environment
├── .env.example     # Environment variables template
└── README.md        # This file
```

## Tech Stack

- **Frontend**: React 18 + TypeScript + Vite + Tailwind CSS
- **Backend**: Go + Fiber framework + PostgreSQL
- **Infrastructure**: Terraform + AWS
- **Development**: Docker + Docker Compose
- **Documentation**: Markdown

## Quick Start

### Prerequisites

- Node.js 18+ 
- Go 1.21+
- Docker & Docker Compose
- Terraform (for infrastructure)

### Local Development

1. **Clone and setup environment**
   ```bash
   git clone <repository-url>
   cd az-food-trailer-temp
   cp .env.example .env
   ```

2. **Start all services**
   ```bash
   docker-compose up -d
   ```

3. **Install dependencies**
   ```bash
   # Frontend
   cd frontend && npm install

   # Backend
   cd ../backend && go mod tidy
   ```

4. **Run development servers**
   ```bash
   # Terminal 1 - Backend
   cd backend && go run main.go

   # Terminal 2 - Frontend  
   cd frontend && npm run dev
   ```

### Access Points

- Frontend: http://localhost:5173
- Backend API: http://localhost:8080
- API Documentation: http://localhost:8080/swagger

### Test Credentials

For initial testing and development, you can use these credentials:
- **Username**: `test` (use username, not email for login)
- **Password**: `ShamrocK!`

**Login Instructions**: 
- Enter **username**: `test` 
- Enter **password**: `ShamrocK!`
- The system uses username-based authentication, not email-based

These test credentials are configured in the backend for development/testing purposes and can be used to validate authentication flows during development.

**Note**: In production, these test credentials should be replaced with proper user management through the authentication system.

## Development Workflow

See [docs/development.md](docs/development.md) for detailed development guidelines.

## Infrastructure

Infrastructure is managed with Terraform. See [infra/README.md](infra/README.md) for deployment instructions.

## Contributing

1. Create feature branch from `main`
2. Make changes and test locally
3. Submit pull request with clear description
4. Ensure all checks pass

## License

MIT License - see LICENSE file for details.