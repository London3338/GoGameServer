# API Documentation

## HTTP Endpoints

### GET /

**Description:** Serves the main game page

**Response:**
- Content-Type: `text/html`
- Status: `200 OK`

**Example:**
```bash
curl http://localhost:8080/
```

---

### GET /static/*

**Description:** Serves static files (CSS, JavaScript, images)

**Parameters:**
- Path parameter: file path relative to static directory

**Response:**
- Content-Type: varies based on file type
- Status: `200 OK` or `404 Not Found`

**Example:**
```bash
curl http://localhost:8080/static/css/style.css
curl http://localhost:8080/static/js/game.js
```

---

## WebSocket Endpoint

### WS /ws

**Description:** WebSocket endpoint for real-time game communication

**Query Parameters:**
- `name` (string, optional): Player name
  - Default: "Player"
  - Max length: recommended 20 characters

**Connection:**
```javascript
const ws = new WebSocket('ws://localhost:8080/ws?name=Alice');
```

---

## WebSocket Protocol

### Client → Server Messages

#### Move Command

**Format:** `move:<position>`

**Parameters:**
- `position` (integer): Board position 0-8
  - 0-2: Top row (left to right)
  - 3-5: Middle row (left to right)
  - 6-8: Bottom row (left to right)

**Example:**
```javascript
ws.send('move:4');  // Place mark in center
```

**Board Layout:**
```
0 | 1 | 2
---------
3 | 4 | 5
---------
6 | 7 | 8
```

---

### Server → Client Messages

All server messages are JSON formatted.

#### Game State Message

**Structure:**
```typescript
{
  board: string[9],      // Board state: ["X", "", "O", ...]
  yourSymbol: string,    // "X" or "O"
  yourTurn: boolean,     // Is it your turn?
  status: GameStatus,    // Game status
  winner: string,        // Winner symbol or empty
  message: string,       // Status message
  enemyName: string      // Opponent's name
}
```

**Game Status Values:**
- `"waiting"` - Waiting for opponent to join
- `"playing"` - Game in progress
- `"finished"` - Game ended with winner
- `"draw"` - Game ended in draw

**Examples:**

Waiting for opponent:
```json
{
  "board": ["", "", "", "", "", "", "", "", ""],
  "yourSymbol": "",
  "yourTurn": false,
  "status": "waiting",
  "winner": "",
  "message": "Waiting for opponent...",
  "enemyName": ""
}
```

Your turn:
```json
{
  "board": ["X", "", "", "", "O", "", "", "", ""],
  "yourSymbol": "X",
  "yourTurn": true,
  "status": "playing",
  "winner": "",
  "message": "Your turn",
  "enemyName": "Bob"
}
```

Game won:
```json
{
  "board": ["X", "O", "X", "O", "X", "O", "X", "", ""],
  "yourSymbol": "X",
  "yourTurn": false,
  "status": "finished",
  "winner": "X",
  "message": "You won!",
  "enemyName": "Bob"
}
```

Draw game:
```json
{
  "board": ["X", "O", "X", "X", "O", "O", "O", "X", "X"],
  "yourSymbol": "X",
  "yourTurn": false,
  "status": "draw",
  "winner": "",
  "message": "It's a draw!",
  "enemyName": "Bob"
}
```

---

## WebSocket Connection Lifecycle

### 1. Connection Established

```javascript
ws.onopen = function(event) {
  console.log('Connected to server');
};
```

Server automatically:
- Assigns player to available room or creates new one
- Sends initial game state
- Waits for opponent if needed

### 2. Receiving Messages

```javascript
ws.onmessage = function(event) {
  const state = JSON.parse(event.data);
  // Update UI based on state
};
```

### 3. Sending Moves

```javascript
function makeMove(position) {
  ws.send(`move:${position}`);
}
```

### 4. Connection Closed

```javascript
ws.onclose = function(event) {
  console.log('Disconnected from server');
};
```

Server automatically:
- Removes player from room
- Notifies opponent (if any)
- Cleans up empty rooms

### 5. Error Handling

```javascript
ws.onerror = function(error) {
  console.error('WebSocket error:', error);
};
```

---

## Error Handling

### Invalid Move Scenarios

The server will ignore (not respond to) invalid moves:

1. **Not your turn**
   - Attempting to move when `yourTurn === false`

2. **Cell occupied**
   - Attempting to place mark on non-empty cell

3. **Game not active**
   - Attempting to move when `status !== "playing"`

4. **Invalid position**
   - Position < 0 or > 8
   - Position is not an integer

5. **Invalid command format**
   - Command doesn't match `move:<position>` pattern

---

## Rate Limiting

Currently not implemented. Recommendations:

- Limit moves per second per player
- Limit connections per IP
- Timeout inactive connections

---

## Security Considerations

### Current Implementation

- Basic input validation on server
- WebSocket origin checking available but not enforced
- No authentication required

### Recommendations for Production

1. **Enable Origin Checking**
   ```go
   var upgrader = websocket.Upgrader{
       CheckOrigin: func(r *http.Request) bool {
           origin := r.Header.Get("Origin")
           return origin == "https://yourdomain.com"
       },
   }
   ```

2. **Add Authentication**
   - Use JWT tokens
   - Validate on WebSocket upgrade

3. **Implement Rate Limiting**
   - Per IP connection limits
   - Per player move limits

4. **Enable HTTPS/WSS**
   - Use TLS for production

---

## Client Implementation Example

### Complete JavaScript Client

```javascript
class TicTacToeClient {
  constructor(serverUrl, playerName) {
    this.serverUrl = serverUrl;
    this.playerName = playerName;
    this.ws = null;
  }

  connect() {
    const wsUrl = `${this.serverUrl}/ws?name=${encodeURIComponent(this.playerName)}`;
    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      console.log('Connected');
    };

    this.ws.onmessage = (event) => {
      const state = JSON.parse(event.data);
      this.handleGameState(state);
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    this.ws.onclose = () => {
      console.log('Disconnected');
    };
  }

  makeMove(position) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(`move:${position}`);
    }
  }

  handleGameState(state) {
    // Update your UI based on state
    console.log('Game state:', state);
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
    }
  }
}

// Usage
const client = new TicTacToeClient('ws://localhost:8080', 'Alice');
client.connect();
client.makeMove(4); // Play center
```

---

## Testing the API

### Using curl

```bash
# Test HTTP endpoint
curl http://localhost:8080/

# Test static files
curl http://localhost:8080/static/css/style.css
```

### Using websocat

```bash
# Install websocat
# Linux: sudo apt install websocat
# Mac: brew install websocat
# Windows: download from GitHub

# Connect to WebSocket
websocat ws://localhost:8080/ws?name=TestPlayer

# Send moves
move:0
move:4
move:8
```

### Using Browser Console

```javascript
// Connect
const ws = new WebSocket('ws://localhost:8080/ws?name=TestPlayer');

// Log all messages
ws.onmessage = (e) => console.log(JSON.parse(e.data));

// Make moves
ws.send('move:0');
ws.send('move:4');
```

---

## Changelog

### Version 1.0.0 (2025-10-14)
- Initial release
- Basic game functionality
- WebSocket support
- JSON state protocol

---

Last updated: 2025-10-14
