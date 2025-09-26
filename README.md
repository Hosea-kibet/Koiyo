# Real Estate API

A RESTful API for managing real estate properties built with Go, Gin, GORM, and PostgreSQL.

## Features

- Property management (Create, Read, Update, Delete)
- Agent management
- PostgreSQL database with GORM
- Docker containerization
- Database UI (pgAdmin) for easy database management
- Automatic database migrations
- RESTful API endpoints
- **Service Layer Architecture** - Business logic separated from HTTP handlers
- Advanced filtering and search capabilities
- Property status management

## Tech Stack

- **Backend**: Go with Gin framework
- **Database**: PostgreSQL
- **ORM**: GORM
- **Containerization**: Docker & Docker Compose
- **Database UI**: pgAdmin

## Architecture

This application follows a **layered architecture** pattern with clear separation of concerns:

### 🏗️ Service Layer Architecture

- **Controllers** (`/controllers`): Handle HTTP requests/responses, validation, and routing
- **Services** (`/services`): Contain business logic, data processing, and domain rules
- **Models** (`/models`): Define data structures and database schema
- **Config** (`/config`): Handle database connections and configuration

### Benefits:
- ✅ **Separation of Concerns**: Each layer has a single responsibility
- ✅ **Testability**: Business logic can be tested independently of HTTP layer
- ✅ **Reusability**: Services can be reused across different controllers
- ✅ **Maintainability**: Changes in business logic don't affect HTTP handling
- ✅ **Scalability**: Easy to add new features without touching existing code

## 🗃️ Database Migrations

This project uses **golang-migrate** for tracked, version-controlled database migrations instead of auto-migrations.

### Migration Benefits:
- ✅ **Version Control**: All schema changes are tracked in git
- ✅ **Rollback Support**: Can rollback to any previous version
- ✅ **Production Safety**: No unexpected schema changes
- ✅ **Team Collaboration**: Schema changes are explicit and reviewable
- ✅ **CI/CD Ready**: Migrations can be automated in deployment pipelines

### Migration Files:
```
migrations/
├── 000001_create_agents_table.up.sql      # Create agents table
├── 000001_create_agents_table.down.sql    # Drop agents table  
├── 000002_create_properties_table.up.sql  # Create properties table
└── 000002_create_properties_table.down.sql # Drop properties table
```

### How Migrations Work:
1. **Docker Compose Up**: Automatically runs pending migrations
2. **Tracked State**: Migration version stored in `schema_migrations` table  
3. **Team Workflow**: New migrations auto-apply when team members pull changes
4. **Production Ready**: Includes backup, rollback, and error handling

### Team Development:
```bash
# Create new migration
make migrate-create name=add_user_table

# Test locally
make migrate-up
make migrate-down  # Test rollback

# Push to main - others get migration automatically
git add migrations/ && git commit -m "feat: add user table"
```

📚 **See [TEAM_MIGRATION_WORKFLOW.md](TEAM_MIGRATION_WORKFLOW.md) for complete team development guide**

## Project Structure

```
real-estate/
├── config/
│   └── database.go          # Database configuration and connection
├── controllers/
│   ├── property_controller.go  # Property HTTP handlers
│   └── agent_controller.go     # Agent HTTP handlers
├── services/
│   ├── property_service.go     # Property business logic
│   └── agent_service.go        # Agent business logic
├── models/
│   └── property.go          # Database models (Property, Agent)
├── routes/
│   └── routes.go            # API routes setup
├── migrations/              # 🆕 DATABASE MIGRATIONS
│   ├── 000001_create_agents_table.up.sql
│   ├── 000001_create_agents_table.down.sql
│   ├── 000002_create_properties_table.up.sql
│   └── 000002_create_properties_table.down.sql
├── docker-compose.yml       # Docker services configuration
├── Dockerfile              # Application container setup
├── Makefile                 # 🆕 Development commands
├── wait-for-postgres.sh     # 🆕 Database wait & migration script
├── .env                    # Environment variables
├── go.mod                  # Go module dependencies
├── go.sum                  # Go module checksums
├── test_api.sh             # API testing script
└── main.go                 # Application entry point
```

## Getting Started

### Prerequisites

- Docker and Docker Compose installed on your system

### Quick Start

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd real-estate
   ```

2. **Development**: Start with Docker Compose (builds from source):
   ```bash
   docker-compose up --build
   ```

3. **Production**: Use pre-built images:
   ```bash
   # Build image first
   ./build-and-deploy.sh v1.0.0
   
   # Deploy to production
   export IMAGE_TAG=v1.0.0
   docker-compose -f docker-compose.prod.yml up -d
   ```

This will start:
- **PostgreSQL** database on port 5432
- **pgAdmin** (Database UI) on port 8080  
- **Real Estate API** on port 3000

3. Access the services:
   - API: http://localhost:3000
   - Database UI (pgAdmin): http://localhost:8080
   - API Health Check: http://localhost:3000/health

4. Test the API:
   ```bash
   # Run the automated test script
   ./test_api.sh
   
   # Or test individual endpoints manually
   curl http://localhost:3000/health
   ```

## 🛠️ Migration Commands

### Using Make (Recommended):
```bash
## 🚀 Deployment Guide

### Local Development Setup

#### Prerequisites
- Docker and Docker Compose
- Go 1.23+ (for local development)
- Make (for using Makefile commands)

#### Quick Start - Development Environment

1. **Clone and start services**:
```bash
# Start all services (API, PostgreSQL, pgAdmin)
make up

# View real-time logs
make logs

# Check service status
docker-compose ps
```

2. **Access services**:
- **API**: http://localhost:8080
- **pgAdmin**: http://localhost:5050 (admin@admin.com / admin)
- **PostgreSQL**: localhost:5432

3. **Run migrations**:
```bash
# Migrations run automatically in Docker
# To run manually:
make migrate-up
```

4. **Development workflow**:
```bash
# Make code changes, then rebuild and restart
make restart

# View API logs
make logs-api

# Clean up when done
make down
```

#### Manual Local Development (Without Docker)

1. **Set up PostgreSQL**:
```bash
# Install PostgreSQL locally
# Create database: real_estate_db
```

2. **Install dependencies**:
```bash
go mod tidy
```

3. **Set environment variables**:
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=real_estate_db
export DB_SSL_MODE=disable
export GIN_MODE=debug
```

4. **Run migrations**:
```bash
# Install golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path migrations -database "postgres://postgres:password@localhost:5432/real_estate_db?sslmode=disable" up
```

5. **Start the API**:
```bash
go run main.go
```

---

### 🏭 Production Deployment

#### Option 1: Kubernetes (Recommended)

**Best for**: Enterprise-grade deployments with auto-scaling, health checks, and zero-downtime updates.

**Automated Deployment (Recommended)**:
```bash
# 1. Set up CI/CD pipeline (one-time setup)
make setup-cicd

# 2. Configure GitHub Actions secrets:
# - KUBE_CONFIG: Base64 encoded kubeconfig
# - DOCKER_REGISTRY: Your container registry
# - DOCKER_USERNAME & DOCKER_PASSWORD: Registry credentials

# 3. Push to main branch - deployment happens automatically!
git push origin main

# 4. Monitor deployment in GitHub Actions tab
# 5. Check deployment status
kubectl get pods -n real-estate
kubectl get ingress -n real-estate
```

**Manual Deployment (Development/Testing Only)**:
```bash
# Only use for testing deployment manifests
kubectl apply -f k8s/
```

**Features**:
- ✅ Auto-scaling based on CPU/memory
- ✅ Rolling updates with zero downtime
- ✅ Health checks and automatic restarts
- ✅ Load balancing across multiple replicas
- ✅ SSL termination via Ingress
- ✅ Persistent storage for database

#### Option 2: Docker Swarm

**Best for**: Simpler orchestration, smaller teams, less complex than Kubernetes.

**Automated Deployment (Recommended)**:
```bash
# 1. Set up CI/CD pipeline with Docker Swarm target
# Configure GitHub Actions secrets for your Swarm manager

# 2. Push to main branch - deployment happens automatically!
git push origin main

# 3. Monitor deployment in CI/CD dashboard
# 4. Check service status
docker service ls
docker service ps real-estate_api
```

**Manual Setup (One-time)**:
```bash
# Initialize swarm on manager node
docker swarm init

# Create production secrets
echo "your-db-password" | docker secret create db_password -
echo "your-jwt-secret" | docker secret create jwt_secret -
```

**Features**:
- ✅ Built-in load balancing
- ✅ Service discovery
- ✅ Rolling updates
- ✅ Health checks
- ✅ Secrets management

#### Option 3: Cloud Platform Deployments

**AWS ECS/Fargate**:
```bash
# Build and push to ECR
docker build -t 123456789.dkr.ecr.us-west-2.amazonaws.com/real-estate-api .
aws ecr get-login-password --region us-west-2 | docker login --username AWS --password-stdin 123456789.dkr.ecr.us-west-2.amazonaws.com
docker push 123456789.dkr.ecr.us-west-2.amazonaws.com/real-estate-api
```

**Google Cloud Run**:
```bash
# Build and deploy directly from source
gcloud run deploy real-estate-api \
  --source . \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars="DB_HOST=your-cloud-sql-ip,GIN_MODE=release"

# Or deploy from container registry
gcloud run deploy real-estate-api \
  --image gcr.io/your-project/real-estate-api:latest \
  --platform managed \
  --region us-central1
```

**Azure Container Instances**:
```bash
az container create \
  --resource-group myResourceGroup \
  --name real-estate-api \
  --image your-registry/real-estate-api:latest \
  --cpu 2 --memory 4 \
  --environment-variables DB_HOST=your-db-host
```

---



### 🔧 Available Commands

```bash
# Development Environment
make up              # Start development services
make down            # Stop services
make restart         # Restart API after code changes
make logs            # View logs
make clean           # Clean up containers

# Local Development  
make dev             # Run API locally
make test            # Run tests
make build           # Build binary

# Database
make migrate-up      # Run migrations
make migrate-down    # Rollback migration

# Production Deployment
git push origin main # Triggers automatic CI/CD deployment
```

---

### 📚 Resources

- **[CI/CD Setup Guide](CICD_SETUP.md)** - Complete deployment setup
- **[k8s/](k8s/)** - Kubernetes deployment files
- **[docker-stack.yml](docker-stack.yml)** - Docker Swarm configuration

### 🆘 Troubleshooting

**Development Issues**:
```bash
# Check service status
docker-compose ps

# View logs
make logs

# Reset environment
make clean && make up
```

**Production Issues**:
- Check GitHub Actions for deployment status
- Monitor application logs in your platform's dashboard
- Use platform-specific debugging tools
```

### Manual Commands:
```bash
# Install golang-migrate CLI tool
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Create new migration
migrate create -ext sql -dir migrations -seq create_users_table

# Run migrations
migrate -path migrations -database "postgres://admin:password@localhost:5432/real_estate_db?sslmode=disable" up

# Rollback migrations  
migrate -path migrations -database "postgres://admin:password@localhost:5432/real_estate_db?sslmode=disable" down 1
```

### Database Access

Use pgAdmin (http://localhost:8080) to access the database:
- **Login**: admin@realestate.com / admin123
- **Add Server**: postgres:5432, admin/password, real_estate_db

## API Endpoints

### Health Check
- `GET /health` - Check API status

### Properties
- `POST /api/v1/properties` - Create a new property
- `GET /api/v1/properties` - Get all properties (with optional filters)
- `GET /api/v1/properties/:id` - Get property by ID
- `PUT /api/v1/properties/:id` - Update property
- `DELETE /api/v1/properties/:id` - Delete property
- `PATCH /api/v1/properties/:id/status` - Update property status only

#### Query Parameters for GET /properties
- `status`: Filter by status (available, sold, rented)
- `type`: Filter by property type
- `min_price`: Minimum price filter
- `max_price`: Maximum price filter

### Agents
- `POST /api/v1/agents` - Create a new agent
- `GET /api/v1/agents` - Get all agents
- `GET /api/v1/agents/:id` - Get agent by ID
- `GET /api/v1/agents/:id/properties` - Get all properties managed by an agent

## Example API Usage

### Create a Property
```bash
curl -X POST http://localhost:3000/api/v1/properties \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Beautiful 3BR House",
    "description": "A lovely family home with garden",
    "price": 450000,
    "location": "Downtown",
    "property_type": "house",
    "bedrooms": 3,
    "bathrooms": 2,
    "area": 150.5,
    "status": "available"
  }'
```

### Create an Agent
```bash
curl -X POST http://localhost:3000/api/v1/agents \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@realestate.com",
    "phone": "+1234567890",
    "company": "Prime Realty"
  }'
```

### Get All Properties
```bash
curl http://localhost:3000/api/v1/properties
```

### Get Properties with Filters
```bash
curl "http://localhost:3000/api/v1/properties?status=available&type=house&min_price=300000"
```

### Update Property Status
```bash
curl -X PATCH http://localhost:3000/api/v1/properties/1/status \
  -H "Content-Type: application/json" \
  -d '{"status": "sold"}'
```

### Get Agent's Properties
```bash
curl http://localhost:3000/api/v1/agents/1/properties
```

## Database Schema

### Properties Table
- `id`: Primary key
- `title`: Property title
- `description`: Property description
- `price`: Property price
- `location`: Property location
- `property_type`: Type (apartment, house, commercial, etc.)
- `bedrooms`: Number of bedrooms
- `bathrooms`: Number of bathrooms
- `area`: Area in square units
- `status`: Status (available, sold, rented)
- `agent_id`: Foreign key to agents table
- `created_at`, `updated_at`, `deleted_at`: Timestamps

### Agents Table
- `id`: Primary key
- `name`: Agent name
- `email`: Agent email (unique)
- `phone`: Phone number
- `company`: Company name
- `created_at`, `updated_at`, `deleted_at`: Timestamps

## Development

### Running Locally (without Docker)

1. Install dependencies:
   ```bash
   go mod tidy
   ```

2. Set up PostgreSQL database and update `.env` file

3. Run the application:
   ```bash
   go run main.go
   ```

### Environment Variables

- `DB_HOST`: Database host (default: localhost)
- `DB_PORT`: Database port (default: 5432)
- `DB_USER`: Database username
- `DB_PASSWORD`: Database password
- `DB_NAME`: Database name
- `PORT`: Application port (default: 3000)

## Features

- ✅ RESTful API design
- ✅ PostgreSQL integration with GORM
- ✅ **Tracked database migrations** with golang-migrate
- ✅ Docker containerization
- ✅ Database UI for management
- ✅ Structured project layout
- ✅ Environment-based configuration
- ✅ Error handling and validation
- ✅ Soft deletes support
- ✅ Query filtering and search

## Contributing

1. Fork the repository
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request