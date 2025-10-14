# Deployment Guide

This guide covers various ways to deploy the Tic-Tac-Toe Online game server.

## Table of Contents

- [Local Development](#local-development)
- [Docker Deployment](#docker-deployment)
- [Cloud Platforms](#cloud-platforms)
- [Production Considerations](#production-considerations)

## Local Development

### Running Locally

```bash
# Clone the repository
git clone https://github.com/London3338/GoGameServer.git
cd GoGameServer

# Install dependencies
go mod download

# Run the server
go run .
```

The server will be available at `http://localhost:8080`

### Running with Hot Reload

Install Air for hot reload:

```bash
go install github.com/cosmtrek/air@latest
```

Then run:

```bash
air
# or
make dev
```

## Docker Deployment

### Using Docker

```bash
# Build the image
docker build -t tictactoe-server .

# Run the container
docker run -p 8080:8080 tictactoe-server
```

### Using Docker Compose

```bash
# Start the service
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the service
docker-compose down
```

### Custom Configuration

Create a `.env` file:

```env
PORT=8080
HOST=0.0.0.0
READ_TIMEOUT=10
WRITE_TIMEOUT=10
```

Then run with:

```bash
docker-compose --env-file .env up -d
```

## Cloud Platforms

### Heroku

1. Create a Heroku app:
   ```bash
   heroku create your-app-name
   ```

2. Add Heroku buildpack:
   ```bash
   heroku buildpacks:set heroku/go
   ```

3. Deploy:
   ```bash
   git push heroku main
   ```

### Google Cloud Run

1. Build and push to Container Registry:
   ```bash
   gcloud builds submit --tag gcr.io/PROJECT_ID/tictactoe-server
   ```

2. Deploy:
   ```bash
   gcloud run deploy tictactoe-server \
     --image gcr.io/PROJECT_ID/tictactoe-server \
     --platform managed \
     --region us-central1 \
     --allow-unauthenticated
   ```

### AWS ECS

1. Build and push to ECR:
   ```bash
   aws ecr get-login-password --region region | docker login --username AWS --password-stdin aws_account_id.dkr.ecr.region.amazonaws.com
   docker build -t tictactoe-server .
   docker tag tictactoe-server:latest aws_account_id.dkr.ecr.region.amazonaws.com/tictactoe-server:latest
   docker push aws_account_id.dkr.ecr.region.amazonaws.com/tictactoe-server:latest
   ```

2. Create ECS task definition and service

### DigitalOcean App Platform

1. Connect your GitHub repository
2. Configure build settings:
   - Type: Dockerfile
   - Dockerfile path: `Dockerfile`
3. Set environment variables
4. Deploy

## Production Considerations

### Environment Variables

Set appropriate values for production:

```bash
export PORT=8080
export HOST=0.0.0.0
export READ_TIMEOUT=15
export WRITE_TIMEOUT=15
```

### Reverse Proxy

Use Nginx as a reverse proxy:

```nginx
server {
    listen 80;
    server_name yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }
}
```

### SSL/TLS

Use Let's Encrypt with Certbot:

```bash
sudo certbot --nginx -d yourdomain.com
```

### Monitoring

Consider adding:

- **Prometheus** for metrics
- **Grafana** for dashboards
- **ELK Stack** for log aggregation
- **Sentry** for error tracking

### Scaling

For horizontal scaling:

1. Use a load balancer (e.g., nginx, HAProxy)
2. Implement session stickiness for WebSocket connections
3. Consider using Redis for shared state

### Health Checks

Add a health check endpoint:

```go
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
})
```

### Backup and Recovery

- Regularly backup configuration files
- Document deployment procedures
- Test disaster recovery procedures

## Troubleshooting

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080  # Unix/Linux
netstat -ano | findstr :8080  # Windows

# Kill the process
kill -9 <PID>  # Unix/Linux
taskkill /PID <PID> /F  # Windows
```

### WebSocket Connection Issues

- Ensure your reverse proxy supports WebSocket upgrades
- Check firewall rules allow WebSocket connections
- Verify CORS settings if accessing from different domain

### Memory Leaks

Monitor memory usage:

```bash
# Check memory usage
docker stats

# Profile Go application
go tool pprof http://localhost:8080/debug/pprof/heap
```

## Support

For deployment issues, please:

1. Check existing [GitHub Issues](https://github.com/London3338/GoGameServer/issues)
2. Join our community discussions
3. Contact the maintainers

---

Last updated: 2025-10-14
