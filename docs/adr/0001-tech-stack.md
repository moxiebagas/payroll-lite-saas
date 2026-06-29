# ADR 0001 - Tech Stack

## Decision
Use:
- Next.js + TypeScript for web
- Go for API and worker
- PostgreSQL as primary database
- Redis for cache/progress tracking
- RabbitMQ for background jobs
- Docker Compose for local development

## Reason
This stack supports SaaS architecture, async processing, background jobs, and cloud deployment.