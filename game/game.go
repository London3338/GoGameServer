package game

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
)

// GameStatus represents the current state of the game
type GameStatus string

const (
	StatusWaiting GameStatus = "waiting"
	StatusPlaying GameStatus = "playing"
	StatusFinished GameStatus = "finished"
	StatusDraw GameStatus = "draw"
)

// Player represents a player in the game
type Player struct {
	Name   string
	Symbol string // "X" or "O"
	Enemy  *Player
	Game   *Game
}

// Game represents a Tic-Tac-Toe game
type Game struct {
	Board       [9]string   // Game board (0-8)
	CurrentTurn string      // "X" or "O"
	Status      GameStatus
	Winner      string      // "X", "O", or ""
	Player1     *Player
	Player2     *Player
}

// GameState represents the state sent to clients
type GameState struct {
	Board       [9]string  `json:"board"`
	YourSymbol  string     `json:"yourSymbol"`
	YourTurn    bool       `json:"yourTurn"`
	Status      GameStatus `json:"status"`
	Winner      string     `json:"winner"`
	Message     string     `json:"message"`
	EnemyName   string     `json:"enemyName"`
}

// NewPlayer creates a new player
func NewPlayer(name string) *Player {
	if name == "" {
		name = "Player"
	}
	player := &Player{Name: name}
	return player
}

// NewGame creates a new Tic-Tac-Toe game
func NewGame(p1, p2 *Player) *Game {
	game := &Game{
		Board:       [9]string{"", "", "", "", "", "", "", "", ""},
		CurrentTurn: "X",
		Status:      StatusPlaying,
		Player1:     p1,
		Player2:     p2,
	}

	p1.Symbol = "X"
	p2.Symbol = "O"
	p1.Game = game
	p2.Game = game

	return game
}

// PairPlayers connects two players and starts a game
func PairPlayers(p1 *Player, p2 *Player) {
	p1.Enemy = p2
	p2.Enemy = p1
	NewGame(p1, p2)
	log.Printf("Game started between %s and %s", p1.Name, p2.Name)
}

// Command processes a player's command
func (p *Player) Command(command string) {
	log.Printf("Command: '%s' received by player: %s", command, p.Name)

	if p.Game == nil {
		log.Printf("Player %s has no active game", p.Name)
		return
	}

	// Parse command: expected format "move:position" where position is 0-8
	parts := strings.Split(command, ":")
	if len(parts) != 2 || parts[0] != "move" {
		log.Printf("Invalid command format: %s", command)
		return
	}

	position, err := strconv.Atoi(parts[1])
	if err != nil || position < 0 || position > 8 {
		log.Printf("Invalid position: %s", parts[1])
		return
	}

	p.Game.MakeMove(p, position)
}

// MakeMove attempts to make a move on the board
func (g *Game) MakeMove(player *Player, position int) bool {
	if g.Status != StatusPlaying {
		return false
	}

	if g.CurrentTurn != player.Symbol {
		log.Printf("Not player's turn: %s (current: %s)", player.Symbol, g.CurrentTurn)
		return false
	}

	if g.Board[position] != "" {
		log.Printf("Position %d already occupied", position)
		return false
	}

	g.Board[position] = player.Symbol
	log.Printf("Player %s (%s) made move at position %d", player.Name, player.Symbol, position)

	// Check for winner
	if g.CheckWinner() {
		g.Status = StatusFinished
		g.Winner = player.Symbol
		log.Printf("Player %s (%s) won the game!", player.Name, player.Symbol)
		return true
	}

	// Check for draw
	if g.IsBoardFull() {
		g.Status = StatusDraw
		log.Printf("Game ended in a draw")
		return true
	}

	// Switch turns
	if g.CurrentTurn == "X" {
		g.CurrentTurn = "O"
	} else {
		g.CurrentTurn = "X"
	}

	return true
}

// CheckWinner checks if there's a winner
func (g *Game) CheckWinner() bool {
	winPatterns := [][]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // columns
		{0, 4, 8}, {2, 4, 6},             // diagonals
	}

	for _, pattern := range winPatterns {
		if g.Board[pattern[0]] != "" &&
			g.Board[pattern[0]] == g.Board[pattern[1]] &&
			g.Board[pattern[1]] == g.Board[pattern[2]] {
			return true
		}
	}
	return false
}

// IsBoardFull checks if the board is full
func (g *Game) IsBoardFull() bool {
	for _, cell := range g.Board {
		if cell == "" {
			return false
		}
	}
	return true
}

// GetState returns the current game state for a player as JSON
func (p *Player) GetState() string {
	if p.Game == nil {
		// Waiting for opponent
		state := GameState{
			Board:      [9]string{"", "", "", "", "", "", "", "", ""},
			YourSymbol: "",
			YourTurn:   false,
			Status:     StatusWaiting,
			Message:    "Waiting for opponent...",
		}
		jsonData, _ := json.Marshal(state)
		return string(jsonData)
	}

	enemyName := ""
	if p.Enemy != nil {
		enemyName = p.Enemy.Name
	}

	message := ""
	switch p.Game.Status {
	case StatusPlaying:
		if p.Game.CurrentTurn == p.Symbol {
			message = "Your turn"
		} else {
			message = "Opponent's turn"
		}
	case StatusFinished:
		if p.Game.Winner == p.Symbol {
			message = "You won!"
		} else {
			message = "You lost!"
		}
	case StatusDraw:
		message = "It's a draw!"
	}

	state := GameState{
		Board:      p.Game.Board,
		YourSymbol: p.Symbol,
		YourTurn:   p.Game.CurrentTurn == p.Symbol && p.Game.Status == StatusPlaying,
		Status:     p.Game.Status,
		Winner:     p.Game.Winner,
		Message:    message,
		EnemyName:  enemyName,
	}

	jsonData, err := json.Marshal(state)
	if err != nil {
		return fmt.Sprintf(`{"error":"%s"}`, err.Error())
	}
	return string(jsonData)
}

// GiveUp makes the player give up
func (p *Player) GiveUp() {
	log.Printf("Player gave up: %s", p.Name)
	if p.Game != nil && p.Game.Status == StatusPlaying {
		p.Game.Status = StatusFinished
		if p.Symbol == "X" {
			p.Game.Winner = "O"
		} else {
			p.Game.Winner = "X"
		}
	}
}
