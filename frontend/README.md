# Frontend - AZ Food Trailer Temp

React frontend application built with Vite, TypeScript, and Tailwind CSS.

## Features

- ⚛️ React 18 with TypeScript
- ⚡ Vite for fast development and building
- 🎨 Tailwind CSS for styling
- 🧭 React Router for navigation
- 🔄 Axios for API calls
- 🧪 Vitest for testing
- 📏 ESLint + Prettier for code quality

## Getting Started

### Prerequisites

- Node.js 18+
- npm 9+

### Installation

```bash
npm install
```

### Development

```bash
npm run dev
```

This starts the development server at http://localhost:5173

### Building for Production

```bash
npm run build
```

### Testing

```bash
npm run test          # Run tests
npm run test:ui       # Run tests with UI
npm run test:coverage # Run tests with coverage
```

### Code Quality

```bash
npm run lint          # Check for linting errors
npm run lint:fix      # Fix linting errors
npm run type-check    # Run TypeScript type checking
```

## Project Structure

```
src/
├── components/       # Reusable UI components
│   └── Layout.tsx   # Main layout component
├── pages/           # Route-based page components
│   ├── HomePage.tsx
│   ├── TrailersPage.tsx
│   ├── TrailerDetailPage.tsx
│   ├── OrderPage.tsx
│   ├── LoginPage.tsx
│   ├── RegisterPage.tsx
│   └── ProfilePage.tsx
├── services/        # API services
│   └── api.ts       # HTTP client and API methods
├── types/           # TypeScript type definitions
│   └── index.ts     # All application types
├── utils/           # Helper functions and utilities
├── App.tsx          # Main App component
├── main.tsx         # Application entry point
└── index.css        # Global styles with Tailwind
```

## Environment Variables

Create a `.env` file in the frontend directory:

```env
VITE_API_BASE_URL=http://localhost:8080
VITE_APP_NAME="AZ Food Trailer Temp"
```

## Available Scripts

- `dev` - Start development server
- `build` - Build for production
- `preview` - Preview production build locally
- `lint` - Run ESLint
- `lint:fix` - Fix ESLint errors automatically
- `type-check` - Run TypeScript type checking
- `test` - Run unit tests
- `test:ui` - Run tests with Vitest UI
- `test:coverage` - Run tests with coverage report

## API Integration

The frontend communicates with the backend API through the `apiService` class in `src/services/api.ts`. This service handles:

- Authentication (login, register, logout)
- User profile management  
- Food trailer operations
- Menu management
- Order processing
- Location search

All API calls are typed with TypeScript interfaces defined in `src/types/index.ts`.

## Styling

The project uses Tailwind CSS with custom utilities defined in `src/index.css`. Key styling patterns:

- **Buttons**: `.btn`, `.btn-primary`, `.btn-secondary`, `.btn-outline`
- **Inputs**: `.input`
- **Cards**: `.card`, `.card-header`, `.card-title`, `.card-content`

## Deployment

The frontend can be deployed to:
- AWS S3 + CloudFront (recommended)
- Netlify
- Vercel
- Any static hosting service

Build assets are output to the `dist/` directory after running `npm run build`.

## Development Tips

1. Use the VS Code extensions listed in the main README
2. The Vite dev server includes hot module replacement
3. API calls are proxied to the backend in development
4. Use the browser dev tools React extension for debugging
5. Tailwind CSS IntelliSense extension helps with CSS classes