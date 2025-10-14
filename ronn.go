package main

import (
	"log"

	"myGitProject/GoGameServer/game"
	"myGitProject/GoGameServer/utils"
)

// === ГЛОБАЛЬНЫЕ ПЕРЕМЕННЫЕ ДЛЯ УПРАВЛЕНИЯ КОМНАТАМИ ===

// allRooms - список ВСЕХ созданных комнат (ключ = имя комнаты)
var allRooms = make(map[string]*room)

// freeRooms - комнаты с ОДНИМ игроком, ожидающие второго
// Когда второй игрок присоединяется, комната удаляется отсюда
var freeRooms = make(map[string]*room)

// roomsCount - счетчик активных комнат для отображения на главной странице
var roomsCount int

// room - игровая комната для двух игроков
// Работает в отдельной горутине и управляется через каналы
type room struct {
	// name - уникальное имя комнаты (генерируется автоматически)
	name string

	// playerConns - карта активных подключений игроков в этой комнате
	// map используется как set (значение bool не важно)
	// Может содержать 0, 1 или 2 игрока
	playerConns map[*playerConn]bool

	// === КАНАЛЫ ДЛЯ УПРАВЛЕНИЯ КОМНАТОЙ ===
	
	// updateAll - канал для запроса обновления состояния всех игроков
	// Отправка в этот канал заставляет комнату разослать текущее состояние игры
	updateAll chan bool

	// join - канал для добавления нового игрока в комнату
	// Когда игрок подключается, его playerConn отправляется сюда
	join chan *playerConn

	// leave - канал для удаления игрока из комнаты
	// Когда игрок отключается или сдается, его playerConn отправляется сюда
	leave chan *playerConn
}

// run - главный цикл комнаты, работает в отдельной горутине
// Обрабатывает события через select из каналов (join, leave, updateAll)
func (r *room) run() {
	for {
		select {
		// === СЛУЧАЙ 1: НОВЫЙ ИГРОК ПРИСОЕДИНЯЕТСЯ ===
		case c := <-r.join:
			// Добавляем игрока в комнату
			r.playerConns[c] = true
			
			// Отправляем обновленное состояние всем игрокам
			r.updateAllPlayers()

			// Если комната заполнена (2 игрока), начинаем игру
			if len(r.playerConns) == 2 {
				// Удаляем комнату из списка свободных
				delete(freeRooms, r.name)
				
				// Собираем обоих игроков в срез
				var p []*game.Player
				for k, _ := range r.playerConns {
					p = append(p, k.Player)
				}
				
				// Соединяем игроков и начинаем игру
				// Первый игрок получает X, второй - O
				game.PairPlayers(p[0], p[1])
			}

		// === СЛУЧАЙ 2: ИГРОК ПОКИДАЕТ КОМНАТУ ===
		case c := <-r.leave:
			// Игрок сдается (противник получает победу)
			c.GiveUp()
			
			// Обновляем состояние оставшихся игроков
			r.updateAllPlayers()
			
			// Удаляем игрока из комнаты
			delete(r.playerConns, c)
			
			// Если комната пустая, завершаем работу
			if len(r.playerConns) == 0 {
				goto Exit
			}
			
		// === СЛУЧАЙ 3: ЗАПРОС НА ОБНОВЛЕНИЕ СОСТОЯНИЯ ===
		case <-r.updateAll:
			// Отправляем текущее состояние игры всем игрокам
			r.updateAllPlayers()
		}
	}

Exit:
	// === ОЧИСТКА ПРИ ЗАКРЫТИИ КОМНАТЫ ===
	// Удаляем комнату из всех списков
	delete(allRooms, r.name)
	delete(freeRooms, r.name)
	roomsCount -= 1
	log.Print("Room closed:", r.name)
}

// updateAllPlayers - отправляет текущее состояние игры всем игрокам в комнате
// Вызывается при любом изменении состояния (ход, присоединение, выход)
func (r *room) updateAllPlayers() {
	// Проходим по всем подключенным игрокам
	for c := range r.playerConns {
		// Отправляем каждому его персональное состояние игры
		c.sendState()
	}
}

// NewRoom - создает новую игровую комнату
// Если name пустое, генерируется случайное имя
// Комната автоматически запускается в отдельной горутине
func NewRoom(name string) *room {
	// Генерируем случайное имя, если не указано
	if name == "" {
		name = utils.RandString(16) // Генерируем 16-символьную строку
	}

	// Создаем структуру комнаты
	room := &room{
		name:        name,
		playerConns: make(map[*playerConn]bool), // Пустая карта игроков
		updateAll:   make(chan bool),             // Канал для обновлений
		join:        make(chan *playerConn),      // Канал для присоединения
		leave:       make(chan *playerConn),      // Канал для выхода
	}

	// Регистрируем комнату в глобальных списках
	allRooms[name] = room  // Добавляем во все комнаты
	freeRooms[name] = room // Добавляем в свободные (пока 0 игроков)

	// Запускаем главный цикл комнаты в отдельной горутине
	go room.run()

	// Увеличиваем счетчик активных комнат
	roomsCount += 1

	return room
}