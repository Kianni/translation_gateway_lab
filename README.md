# Translation Gateway Lab

An educational "Translation Gateway" demonstrating two translation implementations:
- **NMT (Neural Machine Translation)**: Local deterministic MT via Python FastAPI microservice using MarianMT
- **LLM Translation**: OpenAI Responses API via Go service

The system includes a step-by-step pipeline trace visualization in a minimal HTMX web UI, teaching how translation pipelines work.

## Architecture

- **Backend**: Go (Gin framework)
- **Auth**: Keycloak (OIDC/OAuth2)
- **UI**: HTMX (server-rendered HTML templates)
- **NMT Service**: Python FastAPI with HuggingFace MarianMT
- **Infrastructure**: Docker Compose

## Prerequisites

- **Windows 10/11** with **WSL2** installed
- **Docker Desktop** with WSL2 backend enabled
- **Git** (in WSL or Windows)

### WSL2 + Docker Desktop Setup

1. Install WSL2: `wsl --install` (in PowerShell as Administrator)
2. Install Docker Desktop for Windows
3. In Docker Desktop Settings → General → Enable "Use the WSL 2 based engine"
4. In Docker Desktop Settings → Resources → WSL Integration → Enable integration with your WSL distro

## Quick Start

### 1. Clone and Navigate

```bash
# In WSL terminal
cd ~
git clone <repo-url>
cd translation-gateway-lab
```

### 2. Configure Environment

```bash
# Copy example env file
cp .env.example .env

# Edit .env and add your OpenAI API key
nano .env  # or use your preferred editor
```

Required:
- `OPENAI_API_KEY`: Your OpenAI API key (required for LLM translation)

Optional:
- `OPENAI_MODEL`: Model to use (default: `gpt-4o-mini`)
- `SESSION_SECRET`: Secret for session cookies (default: dev secret)
- `LOG_LEVEL`: Logging level (default: `info`)

### 3. Start Services

```bash
# From WSL terminal (important: run from WSL, not PowerShell)
docker compose up --build
```

This will:
- Start Postgres for Keycloak
- Start Keycloak on port **18080** (auto-imports realm)
- Start NMT service on port **8001**
- Start Translator API on port **8080**

Wait for all services to be healthy (check with `docker compose ps`).

### 4. Access the Application

- **Translator UI**: http://localhost:8080
- **Keycloak Admin**: http://localhost:18080 (admin/admin)

### 5. Login

Use the pre-configured demo users:
- **translator1** / **translator1** (role: translator)
- **admin1** / **admin1** (roles: translator, admin)

## Usage

### Web UI (HTMX Playground)

1. Navigate to http://localhost:8080
2. Click "Login with Keycloak"
3. Login with `translator1` / `translator1`
4. Use the playground:
   - Enter text to translate
   - Select source/target languages
   - Choose engine: **NMT**, **LLM**, or **Auto** (LLM with NMT fallback)
   - Add glossary terms (optional)
   - Click "Translate"
5. View the **Pipeline Trace** panel to see:
   - **Preprocess**: Masked text, placeholders, numbers
   - **Engine Call**: Prompt (for LLM), raw output, duration
   - **Postprocess**: Restored text
   - **Validate**: Placeholder/numbers/glossary checks
   - **Result**: Final translation with metadata

### API (JSON)

#### Get Access Token

```bash
# Get token using password grant (dev only)
curl -X POST http://localhost:18080/realms/demo/protocol/openid-connect/token \
  -d "client_id=translator-ui" \
  -d "username=translator1" \
  -d "password=translator1" \
  -d "grant_type=password" \
  -d "scope=openid profile email"

# Extract access_token from response
export TOKEN="<access_token_from_response>"
```

#### Translate via API

```bash
curl -X POST http://localhost:8080/api/translate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "text": "Hello {USER_NAME}, you have 5 items.",
    "source_lang": "en",
    "target_lang": "ru",
    "engine": "auto",
    "glossary": {
      "items": "элементы"
    },
    "options": {
      "preserve_html": true,
      "retry_on_fail": true
    }
  }'
```

#### Get Trace

```bash
curl -X GET http://localhost:8080/api/traces/{trace_id} \
  -H "Authorization: Bearer $TOKEN"
```

## Translation Pipeline

The system implements a 5-step pipeline:

1. **Preprocess**: Masks placeholders (`{SOMETHING}`, `[[SOMETHING]]`), URLs, extracts numbers
2. **Engine Call**: Calls NMT or LLM with masked text
3. **Postprocess**: Restores placeholders from mapping
4. **Validate**: Checks placeholders, numbers, glossary terms
5. **Result**: Returns translation with trace ID

### Engine Selection

- **NMT**: Fast, deterministic, local (MarianMT)
- **LLM**: High quality, context-aware (OpenAI)
- **Auto**: Tries LLM first, validates, retries if needed, falls back to NMT

### Retry & Fallback

- If `retry_on_fail=true` and LLM fails validation, retry once with stricter prompt
- If `engine=auto` and still failing, fallback to NMT
- Trace includes `retry_count` and `fallback_used` flags

## Project Structure

```
.
├── docker-compose.yml          # Service orchestration
├── keycloak/
│   └── realm-export.json       # Keycloak realm (auto-imported)
├── translator-api/              # Go service
│   ├── cmd/main.go
│   ├── internal/
│   │   ├── auth/               # JWT middleware, OIDC handlers
│   │   ├── config/             # Configuration
│   │   ├── engines/            # NMT client, OpenAI client
│   │   ├── handlers/           # API and UI handlers
│   │   ├── models/             # Data models
│   │   ├── pipeline/           # Preprocess, validate, translator
│   │   └── server/             # Server setup
│   ├── templates/              # HTMX HTML templates
│   ├── static/                 # CSS
│   └── Dockerfile
├── nmt-service/                # Python FastAPI service
│   ├── main.py
│   ├── requirements.txt
│   └── Dockerfile
├── Makefile
├── .env.example
└── README.md
```

## Keycloak Configuration

### Realm: `demo`

**Clients:**
- `translator-ui`: Public client (PKCE) for browser login
- `translator-api`: Confidential client (for future service-to-service)

**Roles:**
- `translator`: Can use translation API/UI
- `admin`: Can manage glossaries (future)

**Users:**
- `translator1` / `translator1` (role: translator)
- `admin1` / `admin1` (roles: translator, admin)

### Important: Issuer URL Handling

The system handles two Keycloak URLs:
- **Internal (Docker)**: `http://keycloak:8080/realms/demo` - Used by Go service for token exchange
- **Public (Browser)**: `http://localhost:18080/realms/demo` - Used for browser redirects

This is configured via:
- `KEYCLOAK_ISSUER_URL`: Internal URL
- `KEYCLOAK_ISSUER_URL_PUBLIC`: Public URL

## Development

### Running Tests

```bash
# From WSL
cd translator-api
go test ./...
```

Tests cover:
- Placeholder masking/unmasking
- Number extraction
- Glossary validation
- Number validation

### Adding a New Translation Engine

1. Implement `TranslationEngine` interface in `internal/engines/`
2. Add engine to `server.New()` in `internal/server/server.go`
3. Update `Translator.Translate()` to use new engine

### Future Extensions (Scaffolded)

- **Jobs API**: Async batch translation
  - `POST /api/jobs` (array of segments)
  - `GET /api/jobs/{id}`
  - `GET /api/jobs/{id}/result`
- **File Formats**: JSON i18n, XLIFF support
- **Glossaries API**: Full CRUD (admin only)

## Troubleshooting

### Port Conflicts

If ports 8080, 18080, or 8001 are in use:

1. Check what's using them:
   ```bash
   # In WSL
   netstat -tulpn | grep -E ':(8080|18080|8001)'
   ```

2. Stop conflicting services or modify `docker-compose.yml` ports

### Docker Desktop WSL Integration

- Ensure Docker Desktop is running
- Check WSL integration is enabled in Docker Desktop settings
- Verify: `docker ps` works in WSL terminal

### Keycloak Not Starting

- Check Postgres is healthy: `docker compose ps`
- Check Keycloak logs: `docker compose logs keycloak`
- Ensure `keycloak/realm-export.json` exists and is valid JSON

### "Issuer Mismatch" Errors

- Verify `KEYCLOAK_ISSUER_URL` uses internal Docker DNS (`keycloak:8080`)
- Verify `KEYCLOAK_ISSUER_URL_PUBLIC` uses `localhost:18080`
- Check Keycloak is accessible: `curl http://localhost:18080/realms/demo/.well-known/openid-configuration`

### NMT Service Fails

- Check model download: `docker compose logs nmt-service`
- Model may take time to download on first run
- Default model: `Helsinki-NLP/opus-mt-en-ru` (English to Russian)
- For other language pairs, modify `nmt-service/main.py`

### OpenAI API Errors

- Verify `OPENAI_API_KEY` is set in `.env`
- Check API key is valid and has credits
- Check logs: `docker compose logs translator-api`

### Session/Cookie Issues

- Clear browser cookies for `localhost:8080`
- Check `SESSION_SECRET` is set (should be random string in production)

## Security Notes (Development Only)

⚠️ **This setup is for development/education only:**

- Keycloak admin password is `admin` (hardcoded)
- User passwords are in `realm-export.json` (in repo)
- Session secret defaults to `dev-secret-change-in-production`
- API client secret is in `realm-export.json`

**For production:**
- Use strong, random secrets
- Store secrets in environment variables or secret manager
- Enable HTTPS
- Use proper Keycloak production configuration
- Rotate keys regularly

## License

Educational use only.

