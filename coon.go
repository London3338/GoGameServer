package main

import (
	"github.com/gorilla/websocket"
	"myGitProject/GoGameServer/game"
)

// playerConn - представляет WebSocket соединение одного игрока
// Связывает веб-клиента (через WebSocket) с игровой логикой (Player) и комнатой
type playerConn struct {
	ws *websocket.Conn // WebSocket соединение с клиентом
	*game.Player       // Встроенная структура игрока (имя, символ X/O, игра)
	room *room         // Комната, в которой находится игрок
}

// receiver - получает сообщения от клиента через WebSocket
// Работает в отдельной горутине для каждого игрока
// Блокируется на чтении WebSocket и обрабатывает команды игрока
func (pc *playerConn) receiver() {
	for {
		// Читаем следующее сообщение от клиента
		// _ игнорируем тип сообщения (всегда текст)
		// command - содержимое сообщения (например, "move:4")
		_, command, err := pc.ws.ReadMessage()
		if err != nil {
			// Ошибка чтения = соединение потеряно
			// Выходим из цикла для очистки
			break
		}
		
		// Выполняем команду игрока (например, делаем ход)
		pc.Command(string(command))
		
		// Запрашиваем обновление состояния для всех игроков в комнате
		// Это заставит комнату отправить новое состояние обоим игрокам
		pc.room.updateAll <- true
	}
	
	// === ОЧИСТКА ПРИ ОТКЛЮЧЕНИИ ===
	// Уведомляем комнату, что игрок покинул игру
	pc.room.leave <- pc
	
	// Закрываем WebSocket соединение
	pc.ws.Close()
}

// sendState - отправляет текущее состояние игры клиенту
// Запускается в отдельной горутине для неблокирующей отправки
func (pc *playerConn) sendState() {
	go func() {
		// Получаем текущее состояние игры в формате JSON
		// GetState() возвращает персонализированное состояние для этого игрока
		msg := pc.GetState()
		
		// Отправляем JSON через WebSocket клиенту
		err := pc.ws.WriteMessage(websocket.TextMessage, []byte(msg))
		if err != nil {
			// Если не удалось отправить, соединение потеряно
			// Уведомляем комнату и закрываем соединение
			pc.room.leave <- pc
			pc.ws.Close()
		}
	}()
}

// NewPlayerConn - создает новое соединение игрока
// Автоматически запускает горутину для получения сообщений
func NewPlayerConn(ws *websocket.Conn, player *game.Player, room *room) *playerConn {
	// Создаем структуру соединения
	pc := &playerConn{ws, player, room}
	
	// Запускаем горутину для получения сообщений от клиента
	// Эта горутина будет работать до отключения игрока
	go pc.receiver()
	
	return pc
}