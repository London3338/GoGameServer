# 🚀 Quick Start Guide

Get your Tic-Tac-Toe game server up and running in 5 minutes!

## Prerequisites

- **Go 1.21+** - [Download here](https://golang.org/dl/)
- **Git** - [Download here](https://git-scm.com/downloads)

## Installation

### Step 1: Clone the Repository

```bash
git clone https://github.com/London3338/GoGameServer.git
cd GoGameServer
```

### Step 2: Install Dependencies

```bash
go mod download
```

### Step 3: Run the Server

```bash
go run .
```

You should see:
```
2025/10/14 14:00:00 Configuration loaded: Host=0.0.0.0, Port=8080
2025/10/14 14:00:00 Starting Tic-Tac-Toe Game Server...
2025/10/14 14:00:00 Server listening on 0.0.0.0:8080
2025/10/14 14:00:00 Open http://localhost:8080 in your browser
```

### Step 4: Open Your Browser

Navigate to `http://localhost:8080`

### Step 5: Play!

1. Enter your name
2. Click "Start Playing"
3. Open another browser window/tab with a different name
4. Start playing!

## Alternative: Using Docker

If you have Docker installed:

```bash
# Quick start with Docker Compose
docker-compose up

# Or build and run manually
docker build -t tictactoe-server .
docker run -p 8080:8080 tictactoe-server
```

## Testing Two Players Locally

### Option 1: Multiple Browser Windows

1. Open `http://localhost:8080` in one window
2. Open `http://localhost:8080` in another window (or incognito mode)
3. Play!

### Option 2: Different Devices

1. Find your local IP: `ipconfig` (Windows) or `ifconfig` (Mac/Linux)
2. Player 1 opens `http://localhost:8080`
3. Player 2 opens `http://YOUR_IP:8080` on another device

## Configuration

Create a `.env` file (optional):

```env
PORT=8080
HOST=0.0.0.0
READ_TIMEOUT=10
WRITE_TIMEOUT=10
```

Then run:
```bash
export $(cat .env | xargs) && go run .
```

## Troubleshooting

### Port Already in Use

Change the port:
```bash
export PORT=3000
go run .
```

### Can't Connect to WebSocket

- Check if firewall is blocking connections
- Make sure the server is running
- Try using `localhost` instead of IP address

### Dependencies Not Found

```bash
go mod tidy
go mod download
```

## Next Steps

- 📖 Read the [Full Documentation](README.md)
- 🏗️ Learn about [Architecture](docs/ARCHITECTURE.md)
- 🚀 See [Deployment Guide](docs/DEPLOYMENT.md)
- 📡 Check [API Documentation](docs/API.md)

## Development Mode

For development with hot reload:

```bash
# Install Air
go install github.com/cosmtrek/air@latest

# Run with hot reload
air

# Or use Make
make dev
```

## Running Tests

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# Generate coverage report
make coverage
```

## Building for Production

```bash
# Build binary
go build -o tictactoe-server .

# Run binary
./tictactoe-server
```

## Common Commands

```bash
# Run server
go run .

# Run tests
go test ./...

# Build
go build .

# Format code
go fmt ./...

# Run linter
golangci-lint run

# Docker build
docker build -t tictactoe-server .

# Docker run
docker run -p 8080:8080 tictactoe-server
```

## Need Help?

- 📫 Open an [Issue](https://github.com/London3338/GoGameServer/issues)
- 💬 Join discussions
- 📧 Contact maintainers

---

**Enjoy playing! 🎮**
