package game

import (
	"testing"
)

func TestNewPlayer(t *testing.T) {
	player := NewPlayer("TestPlayer")
	
	if player.Name != "TestPlayer" {
		t.Errorf("Expected name 'TestPlayer', got '%s'", player.Name)
	}
	
	if player.Enemy != nil {
		t.Error("Expected Enemy to be nil for new player")
	}
}

func TestNewPlayerEmptyName(t *testing.T) {
	player := NewPlayer("")
	
	if player.Name != "Player" {
		t.Errorf("Expected default name 'Player', got '%s'", player.Name)
	}
}

func TestPairPlayers(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	
	PairPlayers(p1, p2)
	
	if p1.Enemy != p2 {
		t.Error("Expected p1.Enemy to be p2")
	}
	
	if p2.Enemy != p1 {
		t.Error("Expected p2.Enemy to be p1")
	}
	
	if p1.Symbol != "X" {
		t.Errorf("Expected p1.Symbol to be 'X', got '%s'", p1.Symbol)
	}
	
	if p2.Symbol != "O" {
		t.Errorf("Expected p2.Symbol to be 'O', got '%s'", p2.Symbol)
	}
	
	if p1.Game == nil {
		t.Error("Expected p1.Game to be initialized")
	}
	
	if p1.Game != p2.Game {
		t.Error("Expected both players to share the same game")
	}
}

func TestNewGame(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	
	game := NewGame(p1, p2)
	
	if game.CurrentTurn != "X" {
		t.Errorf("Expected first turn to be 'X', got '%s'", game.CurrentTurn)
	}
	
	if game.Status != StatusPlaying {
		t.Errorf("Expected status to be 'playing', got '%s'", game.Status)
	}
	
	// Check board is empty
	for i, cell := range game.Board {
		if cell != "" {
			t.Errorf("Expected cell %d to be empty, got '%s'", i, cell)
		}
	}
}

func TestMakeMove(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	// Player X makes first move
	success := p1.Game.MakeMove(p1, 0)
	if !success {
		t.Error("Expected move to succeed")
	}
	
	if p1.Game.Board[0] != "X" {
		t.Errorf("Expected board[0] to be 'X', got '%s'", p1.Game.Board[0])
	}
	
	if p1.Game.CurrentTurn != "O" {
		t.Errorf("Expected turn to switch to 'O', got '%s'", p1.Game.CurrentTurn)
	}
}

func TestMakeMove_InvalidTurn(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	// Player O tries to move first (invalid)
	success := p1.Game.MakeMove(p2, 0)
	if success {
		t.Error("Expected move to fail (not player's turn)")
	}
	
	if p1.Game.Board[0] != "" {
		t.Error("Expected board[0] to remain empty")
	}
}

func TestMakeMove_OccupiedCell(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	p1.Game.MakeMove(p1, 0)
	
	// Try to move to same cell
	success := p1.Game.MakeMove(p2, 0)
	if success {
		t.Error("Expected move to fail (cell occupied)")
	}
}

func TestCheckWinner_Row(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	game := NewGame(p1, p2)
	
	// Create winning row
	game.Board[0] = "X"
	game.Board[1] = "X"
	game.Board[2] = "X"
	
	if !game.CheckWinner() {
		t.Error("Expected to detect winner in row")
	}
}

func TestCheckWinner_Column(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	game := NewGame(p1, p2)
	
	// Create winning column
	game.Board[0] = "O"
	game.Board[3] = "O"
	game.Board[6] = "O"
	
	if !game.CheckWinner() {
		t.Error("Expected to detect winner in column")
	}
}

func TestCheckWinner_Diagonal(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	game := NewGame(p1, p2)
	
	// Create winning diagonal
	game.Board[0] = "X"
	game.Board[4] = "X"
	game.Board[8] = "X"
	
	if !game.CheckWinner() {
		t.Error("Expected to detect winner in diagonal")
	}
}

func TestIsBoardFull(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	game := NewGame(p1, p2)
	
	if game.IsBoardFull() {
		t.Error("Expected empty board to not be full")
	}
	
	// Fill the board
	for i := range game.Board {
		game.Board[i] = "X"
	}
	
	if !game.IsBoardFull() {
		t.Error("Expected filled board to be full")
	}
}

func TestFullGame_XWins(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	// X: 0, O: 3, X: 1, O: 4, X: 2 (X wins)
	p1.Game.MakeMove(p1, 0) // X
	p1.Game.MakeMove(p2, 3) // O
	p1.Game.MakeMove(p1, 1) // X
	p1.Game.MakeMove(p2, 4) // O
	p1.Game.MakeMove(p1, 2) // X wins
	
	if p1.Game.Status != StatusFinished {
		t.Errorf("Expected game status to be 'finished', got '%s'", p1.Game.Status)
	}
	
	if p1.Game.Winner != "X" {
		t.Errorf("Expected winner to be 'X', got '%s'", p1.Game.Winner)
	}
}

func TestFullGame_Draw(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	// Create a draw scenario
	// X O X
	// X O O
	// O X X
	moves := []struct {
		player   *Player
		position int
	}{
		{p1, 0}, {p2, 1}, {p1, 2}, {p2, 4},
		{p1, 3}, {p2, 5}, {p1, 7}, {p2, 6},
		{p1, 8},
	}
	
	for _, move := range moves {
		p1.Game.MakeMove(move.player, move.position)
	}
	
	if p1.Game.Status != StatusDraw {
		t.Errorf("Expected game status to be 'draw', got '%s'", p1.Game.Status)
	}
}

func TestGiveUp(t *testing.T) {
	p1 := NewPlayer("Alice")
	p2 := NewPlayer("Bob")
	PairPlayers(p1, p2)
	
	p1.GiveUp()
	
	if p1.Game.Status != StatusFinished {
		t.Error("Expected game to be finished after give up")
	}
	
	if p1.Game.Winner != "O" {
		t.Errorf("Expected winner to be 'O' (opponent), got '%s'", p1.Game.Winner)
	}
}
