# Deployment Guide

## Frontend Deployment (Vercel)

The frontend is deployed to Vercel and proxies API requests to the Encore backend.

### Prerequisites
1. Install Vercel CLI: `npm i -g vercel`
2. Login to Vercel: `vercel login`

### Deploy

```bash
# Deploy to preview
vercel

# Deploy to production
vercel --prod
```

### Configuration

The `vercel.json` file configures:
- **Output Directory**: `frontend/static` - serves the static HTML/CSS files
- **API Rewrites**: Proxies `/api/*`, `/content/*`, and `/url/*` requests to your Encore backend
- **Routes**: Maps `/` to home.html, `/blog` to index.html, `/preview` to preview.html

### Backend URL

Update the backend URL in `vercel.json` to match your Encore environment:
- **Staging**: `https://staging-htmx-test-5nr2.encr.app`
- **Production**: `https://prod-htmx-test-5nr2.encr.app` (or your custom domain)

## Backend Deployment (Encore Cloud)

The backend (Go APIs + PostgreSQL) runs on Encore Cloud.

```bash
# Link to Encore (one time)
encore app link htmx-test-5nr2

# Deploy to staging
encore deploy

# Deploy to production
encore deploy --env=prod
```

Your Encore dashboard: https://app.encore.cloud
