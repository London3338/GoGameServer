let ws = null;
let playerName = "";
let yourSymbol = "";

function connect() {
    const nameInput = document.getElementById('playerName');
    playerName = nameInput.value.trim();
    
    if (!playerName) {
        alert('Please enter your name');
        return;
    }

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws?name=${encodeURIComponent(playerName)}`;
    
    ws = new WebSocket(wsUrl);
    
    ws.onopen = function() {
        console.log('Connected to server');
        document.getElementById('loginForm').style.display = 'none';
        document.getElementById('gameContainer').style.display = 'block';
        document.getElementById('yourName').textContent = playerName;
        updateConnectionStatus(true);
    };
    
    ws.onmessage = function(event) {
        console.log('Received:', event.data);
        try {
            const state = JSON.parse(event.data);
            updateGameState(state);
        } catch (e) {
            console.error('Failed to parse game state:', e);
        }
    };
    
    ws.onerror = function(error) {
        console.error('WebSocket error:', error);
        updateConnectionStatus(false);
    };
    
    ws.onclose = function() {
        console.log('Disconnected from server');
        updateConnectionStatus(false);
        setTimeout(() => {
            if (confirm('Connection lost. Reconnect?')) {
                window.location.reload();
            }
        }, 1000);
    };
}

function updateGameState(state) {
    // Update board
    const cells = document.querySelectorAll('.cell');
    cells.forEach((cell, index) => {
        const value = state.board[index];
        cell.textContent = value;
        cell.className = 'cell';
        
        if (value) {
            cell.classList.add('filled');
            cell.classList.add(value.toLowerCase());
        }
        
        // Disable cells if not your turn or game is over
        if (!state.yourTurn || state.status !== 'playing') {
            cell.classList.add('disabled');
        }
    });
    
    // Update symbols
    yourSymbol = state.yourSymbol;
    if (yourSymbol) {
        document.getElementById('yourSymbol').textContent = yourSymbol;
    }
    
    // Update enemy name
    if (state.enemyName) {
        document.getElementById('enemyName').textContent = state.enemyName;
    }
    
    // Update status message
    const statusMessage = document.getElementById('statusMessage');
    statusMessage.textContent = state.message;
    statusMessage.className = 'status-message';
    
    if (state.yourTurn && state.status === 'playing') {
        statusMessage.classList.add('your-turn');
    } else if (state.status === 'finished') {
        if (state.winner === yourSymbol) {
            statusMessage.classList.add('won');
        } else {
            statusMessage.classList.add('lost');
        }
    } else if (state.status === 'draw') {
        statusMessage.classList.add('draw');
    }
}

function makeMove(position) {
    const cell = document.querySelector(`.cell[data-index="${position}"]`);
    
    if (!ws || ws.readyState !== WebSocket.OPEN) {
        alert('Not connected to server');
        return;
    }
    
    if (cell.classList.contains('disabled') || cell.classList.contains('filled')) {
        return;
    }
    
    const command = `move:${position}`;
    console.log('Sending:', command);
    ws.send(command);
}

function newGame() {
    if (confirm('Start a new game? You will be disconnected from the current game.')) {
        if (ws) {
            ws.close();
        }
        window.location.reload();
    }
}

function updateConnectionStatus(connected) {
    const indicator = document.getElementById('statusIndicator');
    const statusText = document.getElementById('statusText');
    
    if (connected) {
        indicator.classList.add('connected');
        statusText.textContent = 'Connected';
    } else {
        indicator.classList.remove('connected');
        statusText.textContent = 'Disconnected';
    }
}

// Allow Enter key to submit name
document.addEventListener('DOMContentLoaded', function() {
    const nameInput = document.getElementById('playerName');
    if (nameInput) {
        nameInput.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                connect();
            }
        });
    }
});
