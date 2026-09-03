# content-packages

API service for generating and managing AI-powered content packages.

## Quick Start

```bash
# Development
make dev

# Docker
make up

# View logs
make logs
```

## Features

- AI-powered content generation via OpenAI
- Content package management and versioning
- Configurable AI model and parameters
- Template-based content creation
- RESTful API with OpenAPI documentation

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/packages` | List all content packages |
| GET | `/packages/{id}` | Get package by ID |
| POST | `/packages` | Create new content package |
| PUT | `/packages/{id}` | Update package |
| DELETE | `/packages/{id}` | Delete package |
| POST | `/generate` | Generate content with AI |
| GET | `/templates` | List content templates |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | OpenAI API key | - |
| `DATABASE_PATH` | SQLite database file path | `./data/content.db` |
| `MODEL_NAME` | OpenAI model to use | `gpt-4` |
| `MAX_TOKENS` | Maximum tokens per generation | `2000` |
| `TEMPERATURE` | Generation temperature | `0.7` |

## Deployment

```bash
# Build and deploy with Docker Compose
make deploy

# Or manually
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

## API Documentation

Once running, visit:
- Swagger UI: http://localhost:8093/docs
- ReDoc: http://localhost:8093/redoc