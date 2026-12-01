# MarketSphere Frontend

Next.js (App Router) + TypeScript + Tailwind CSS frontend for MarketSphere.

## Environment Setup

Copy `.env.example` to `.env.local`:

```bash
cp .env.example .env.local
```

Default configuration:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

## Commands

```bash
# Install dependencies
npm install

# Run development server (http://localhost:3000)
npm run dev

# TypeScript type checking
npm run typecheck

# Lint
npm run lint

# Production build
npm run build

# Playwright E2E tests (requires PostgreSQL, Go backend on :8080, and frontend on :3000)
npx playwright install chromium
npm run test:e2e
```
