# Chirpy

A Twitter-like social media API built with Go, featuring user authentication, chirp (post) management, and Chirpy Red premium membership integration.

## Features

- 🔐 **User Authentication** - JWT-based authentication with access and refresh tokens
- 📝 **Chirp Management** - Create, read, and delete chirps (posts)
- 👤 **User Management** - User registration, login, and profile updates
- 💎 **Chirpy Red Membership** - Premium membership feature with Polka payment integration
- 🔒 **Authorization** - Protected endpoints ensuring users can only modify their own content
- 🗄️ **PostgreSQL Database** - Persistent data storage with migrations
- 📊 **Metrics & Health Checks** - Admin endpoints for monitoring

## Tech Stack

- **Language**: Go 1.23.11
- **Database**: PostgreSQL
- **Authentication**: JWT (golang-jwt/jwt)
- **Password Hashing**: bcrypt (golang.org/x/crypto)
- **Database Migrations**: Goose
- **SQL Code Generation**: sqlc
- **Environment Variables**: godotenv

## Prerequisites

- Go 1.23.11 or higher
- PostgreSQL
- goose (for migrations)
- sqlc (for SQL code generation)

## Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/Amr-elwetaidy/chirpy.git
   cd chirpy
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**

   Create a `.env` file in the root directory:
   ```env
   STATUS=dev
   DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
   JWT_SECRET=your-secret-key-here
   POLKA_KEY=your-polka-api-key-here
   ```

4. **Run database migrations**
   ```bash
   cd sql/schema
   goose postgres "your-db-url" up
   cd ../..
   ```

5. **Generate SQL code (if needed)**
   ```bash
   sqlc generate
   ```

6. **Run the server**
   ```bash
   go build -o chirpy
   ./chirpy
   ```

   Or use the development script:
   ```bash
   ./dev.sh
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Health & Admin

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/healthz` | Health check endpoint | No |
| GET | `/admin/metrics` | View server metrics | No |
| POST | `/admin/reset` | Reset database (dev only) | No |

### Authentication & Users

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/users` | Create a new user account | No |
| POST | `/api/login` | Login and receive access/refresh tokens | No |
| POST | `/api/refresh` | Refresh access token using refresh token | No |
| POST | `/api/revoke` | Revoke a refresh token | No |
| PUT | `/api/users` | Update user email and password | Yes (Access Token) |

### Chirps

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/chirps` | Create a new chirp | Yes (Access Token) |
| GET | `/api/chirps` | Get all chirps (with optional filtering) | No |
| GET | `/api/chirps/{id}` | Get a specific chirp by ID | No |
| DELETE | `/api/chirps/{id}` | Delete a chirp (author only) | Yes (Access Token) |

### Webhooks

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/polka/webhooks` | Polka payment webhook for Chirpy Red | Yes (API Key) |

## API Usage Examples

### Create User
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

### Create Chirp
```bash
curl -X POST http://localhost:8080/api/chirps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "body": "This is my first chirp!"
  }'
```

### Get All Chirps
```bash
# Get all chirps
curl http://localhost:8080/api/chirps

# Get chirps by specific author
curl http://localhost:8080/api/chirps?author_id=USER_UUID

# Get chirps sorted descending (most recent first)
curl http://localhost:8080/api/chirps?sort=desc

# Combine filters
curl http://localhost:8080/api/chirps?author_id=USER_UUID&sort=desc
```

### Update User
```bash
curl -X PUT http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "email": "newemail@example.com",
    "password": "newpassword123"
  }'
```

### Refresh Access Token
```bash
curl -X POST http://localhost:8080/api/refresh \
  -H "Authorization: Bearer YOUR_REFRESH_TOKEN"
```

### Delete Chirp
```bash
curl -X DELETE http://localhost:8080/api/chirps/CHIRP_UUID \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## Authentication

### Access Tokens
- Used for authenticated API requests
- Sent in the `Authorization` header as: `Bearer YOUR_ACCESS_TOKEN`
- Expires after 1 hour
- Required for: creating chirps, updating user, deleting chirps

### Refresh Tokens
- Used to obtain new access tokens
- Sent in the `Authorization` header as: `Bearer YOUR_REFRESH_TOKEN`
- Expires after 60 days
- Can be revoked using the `/api/revoke` endpoint

### API Keys
- Used for webhook authentication
- Sent in the `Authorization` header as: `ApiKey YOUR_API_KEY`
- Required for: Polka webhooks

## Database Schema

### Users Table
- `id` (UUID, Primary Key)
- `created_at` (Timestamp)
- `updated_at` (Timestamp)
- `email` (String, Unique)
- `password_hash` (String)
- `is_chirpy_red` (Boolean, default: false)

### Chirps Table
- `id` (UUID, Primary Key)
- `created_at` (Timestamp)
- `updated_at` (Timestamp)
- `body` (String)
- `user_id` (UUID, Foreign Key to Users)

### Tokens Table
- `token` (String, Primary Key)
- `created_at` (Timestamp)
- `updated_at` (Timestamp)
- `expires_at` (Timestamp)
- `revoked_at` (Timestamp, Nullable)
- `user_id` (UUID, Foreign Key to Users)

## Chirpy Red Membership

Chirpy Red is a premium membership program. Users are upgraded to Chirpy Red when a webhook is received from the Polka payment provider.

### Webhook Format
```json
{
  "event": "user.upgraded",
  "data": {
    "user_id": "3311741c-680c-4546-99f3-fc9efac2036c"
  }
}
```

### Webhook Authentication
Webhooks must include the Polka API key in the header:
```
Authorization: ApiKey YOUR_POLKA_KEY
```

## Project Structure

```
chirpy/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── .env                    # Environment variables (not in git)
├── dev.sh                  # Development script
├── internal/
│   ├── auth/              # Authentication utilities (JWT, bcrypt, API keys)
│   ├── database/          # Generated database code (sqlc)
│   ├── handlers/          # HTTP request handlers
│   ├── middleware/        # HTTP middleware (auth, metrics)
│   └── types/             # Shared types and structs
├── sql/
│   ├── queries/           # SQL queries for sqlc
│   │   ├── users.sql
│   │   ├── chirps.sql
│   │   └── tokens.sql
│   └── schema/            # Database migrations
│       ├── 001_users.sql
│       ├── 002_chirps.sql
│       ├── 003_add_password.sql
│       ├── 004_refresh_tokens.sql
│       └── 005_chirpy_red.sql
└── assets/                # Static files

```

## Development

### Database Migrations

Create a new migration:
```bash
cd sql/schema
goose create migration_name sql
```

Run migrations:
```bash
goose postgres "your-db-url" up
```

Rollback migrations:
```bash
goose postgres "your-db-url" down
```

### Regenerate Database Code

After modifying SQL queries in `sql/queries/`:
```bash
sqlc generate
```

### Running Tests

```bash
go test ./...
```

## Error Responses

All error responses follow this format:
```json
{
  "error": "Error message description"
}
```

Common HTTP status codes:
- `200 OK` - Successful GET, PUT requests
- `201 Created` - Successful POST requests
- `204 No Content` - Successful DELETE requests, ignored webhooks
- `400 Bad Request` - Invalid request body or parameters
- `401 Unauthorized` - Missing or invalid authentication
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Security Features

- ✅ Password hashing using bcrypt
- ✅ JWT-based authentication
- ✅ Refresh token rotation
- ✅ Token revocation support
- ✅ API key authentication for webhooks
- ✅ User authorization (users can only modify their own content)
- ✅ Environment variable configuration for secrets

## License

This project is part of the Boot.dev curriculum.

## Contributing

This is an educational project. Feel free to fork and experiment!

## Author

Amr Elwetaidy
