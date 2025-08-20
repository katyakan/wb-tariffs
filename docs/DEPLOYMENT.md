# GophKeeper Deployment Guide

## Overview

This guide covers different deployment options for the GophKeeper password manager system.

## Prerequisites

- PostgreSQL 12+ database
- Go 1.21+ (for building from source)
- Docker and Docker Compose (for containerized deployment)

## Environment Variables

### Server Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_HOST` | Server bind address | `localhost` |
| `SERVER_PORT` | Server port | `8080` |
| `SERVER_READ_TIMEOUT` | HTTP read timeout | `30s` |
| `SERVER_WRITE_TIMEOUT` | HTTP write timeout | `30s` |

### Database Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_NAME` | Database name | `gophkeeper` |
| `DB_USER` | Database user | `gophkeeper` |
| `DB_PASSWORD` | Database password | `password` |
| `DB_SSLMODE` | SSL mode | `disable` |

### Security Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `JWT_SECRET` | JWT signing secret | `your-super-secret-jwt-key` |
| `JWT_DURATION` | JWT token duration | `24h` |

## Deployment Options

### 1. Docker Compose (Recommended)

The easiest way to deploy GophKeeper is using Docker Compose:

```bash
# Clone the repository
git clone <repository-url>
cd gophkeeper

# Copy environment file
cp .env.example .env

# Edit .env with your configuration
nano .env

# Start the services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f server
```

This will start:
- PostgreSQL database
- GophKeeper server
- Automatic database migrations

### 2. Manual Deployment

#### Database Setup

1. Install and configure PostgreSQL:

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install postgresql postgresql-contrib

# Create database and user
sudo -u postgres psql
CREATE DATABASE gophkeeper;
CREATE USER gophkeeper WITH PASSWORD 'your-secure-password';
GRANT ALL PRIVILEGES ON DATABASE gophkeeper TO gophkeeper;
\q
```

2. Run database migrations:

```bash
export DATABASE_URL="postgres://gophkeeper:password@localhost/gophkeeper?sslmode=disable"
go run cmd/migrate/main.go up
```

#### Server Deployment

1. Build the server:

```bash
# Build for current platform
make build-server

# Or build for specific platform
GOOS=linux GOARCH=amd64 go build -o gophkeeper-server cmd/server/main.go
```

2. Create systemd service (Linux):

```bash
sudo nano /etc/systemd/system/gophkeeper.service
```

```ini
[Unit]
Description=GophKeeper Password Manager Server
After=network.target postgresql.service

[Service]
Type=simple
User=gophkeeper
Group=gophkeeper
WorkingDirectory=/opt/gophkeeper
ExecStart=/opt/gophkeeper/gophkeeper-server
Restart=always
RestartSec=5

# Environment variables
Environment=DB_HOST=localhost
Environment=DB_PORT=5432
Environment=DB_NAME=gophkeeper
Environment=DB_USER=gophkeeper
Environment=DB_PASSWORD=your-secure-password
Environment=JWT_SECRET=your-super-secret-jwt-key-change-this
Environment=SERVER_HOST=0.0.0.0
Environment=SERVER_PORT=8080

[Install]
WantedBy=multi-user.target
```

3. Start the service:

```bash
sudo systemctl daemon-reload
sudo systemctl enable gophkeeper
sudo systemctl start gophkeeper
sudo systemctl status gophkeeper
```

### 3. Kubernetes Deployment

Create Kubernetes manifests:

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: gophkeeper

---
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: gophkeeper-config
  namespace: gophkeeper
data:
  DB_HOST: "postgres-service"
  DB_PORT: "5432"
  DB_NAME: "gophkeeper"
  DB_USER: "gophkeeper"
  SERVER_HOST: "0.0.0.0"
  SERVER_PORT: "8080"

---
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: gophkeeper-secrets
  namespace: gophkeeper
type: Opaque
stringData:
  DB_PASSWORD: "your-secure-password"
  JWT_SECRET: "your-super-secret-jwt-key"

---
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gophkeeper-server
  namespace: gophkeeper
spec:
  replicas: 2
  selector:
    matchLabels:
      app: gophkeeper-server
  template:
    metadata:
      labels:
        app: gophkeeper-server
    spec:
      containers:
      - name: server
        image: gophkeeper/server:latest
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: gophkeeper-config
        - secretRef:
            name: gophkeeper-secrets
        livenessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5

---
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: gophkeeper-service
  namespace: gophkeeper
spec:
  selector:
    app: gophkeeper-server
  ports:
  - port: 80
    targetPort: 8080
  type: ClusterIP
```

Deploy to Kubernetes:

```bash
kubectl apply -f k8s/
```

## Client Deployment

### Binary Distribution

1. Download the appropriate binary for your platform from releases
2. Make it executable (Linux/macOS): `chmod +x gophkeeper`
3. Move to PATH: `sudo mv gophkeeper /usr/local/bin/`

### Building from Source

```bash
# Build for current platform
make build-client

# Cross-platform build
make build-all
```

### Configuration

The client stores configuration in `~/.gophkeeper/config.json`:

```json
{
  "server_url": "https://your-server.com",
  "token": "",
  "username": "",
  "last_sync_time": 0
}
```

## Security Considerations

### Production Deployment

1. **Use HTTPS**: Always use TLS/SSL in production
2. **Strong JWT Secret**: Use a cryptographically secure random key
3. **Database Security**: Use strong passwords and restrict access
4. **Firewall**: Only expose necessary ports
5. **Regular Updates**: Keep dependencies updated
6. **Monitoring**: Set up logging and monitoring
7. **Backups**: Regular database backups

### TLS Configuration

For production, configure TLS:

```bash
# Generate self-signed certificate (for testing)
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes

# Set environment variables
export TLS_CERT_FILE=/path/to/cert.pem
export TLS_KEY_FILE=/path/to/key.pem
```

### Reverse Proxy (Nginx)

```nginx
server {
    listen 443 ssl;
    server_name your-domain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Monitoring and Logging

### Health Checks

The server provides health check endpoints:

- `GET /api/v1/health` - Basic health check
- `GET /api/v1/version` - Version information

### Logging

Configure structured logging in production:

```bash
export LOG_LEVEL=info
export LOG_FORMAT=json
```

### Metrics

Consider integrating with monitoring systems like Prometheus for production deployments.

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check database credentials
   - Verify database is running
   - Check network connectivity

2. **JWT Token Invalid**
   - Verify JWT_SECRET is consistent
   - Check token expiration

3. **Permission Denied**
   - Check file permissions
   - Verify user/group ownership

### Logs

Check application logs:

```bash
# Docker Compose
docker-compose logs -f server

# Systemd
sudo journalctl -u gophkeeper -f

# Kubernetes
kubectl logs -f deployment/gophkeeper-server -n gophkeeper
```
