# content-packages

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     content-packages                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐     │
│  │   Client     │───▶│   FastAPI   │───▶│  Services   │     │
│  │  (HTTP/REST) │    │   (8093)    │    │  (Business) │     │
│  └─────────────┘    └─────────────┘    └─────────────┘     │
│                              │                    │         │
│                              ▼                    ▼         │
│                       ┌─────────────┐    ┌─────────────┐   │
│                       │   SQLite    │    │  OpenAI     │   │
│                       │   (db)      │    │   API       │   │
│                       └─────────────┘    └─────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Python 3.11+ |
| Framework | FastAPI |
| Server | Uvicorn |
| Database | SQLite |
| ORM | SQLAlchemy |
| Validation | Pydantic |
| AI | OpenAI API |
| Testing | pytest |
| Containerization | Docker |

## Design Decisions

- **FastAPI**: Async support, automatic OpenAPI docs, Pydantic validation
- **SQLite**: Lightweight storage for content packages and metadata
- **OpenAI Integration**: AI-powered content generation with configurable model
- **Service Layer**: Separates content generation logic from API routes
- **Configurable Model**: Support for different OpenAI models via environment variables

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