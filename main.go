package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"myGitProject/GoGameServer/config"
	"myGitProject/GoGameServer/game"
)

// homeHandler обрабатывает запросы к главной странице
// Отображает HTML-шаблон с информацией о количестве активных комнат

func homeHandler(c http.ResponseWriter, r *http.Request) {
	// Загружаем HTML-шаблон главной страницы
	var homeTempl = template.Must(template.ParseFiles("templates/home.html"))
	
	// Подготавливаем данные для шаблона
	data := struct {
		Host       string // Адрес хоста
		RoomsCount int    // Количество активных игровых комнат
	}{r.Host, roomsCount}
	
	// Отправляем HTML-страницу клиенту
	homeTempl.Execute(c, data)
}

// wsHandler обрабатывает WebSocket соединения для игры
// Каждое подключение представляет одного игрока
func wsHandler(w http.ResponseWriter, r *http.Request) {
	// Повышаем HTTP соединение до WebSocket
	// 1024, 1024 - размеры буферов для чтения и записи
	ws, err := websocket.Upgrade(w, r, nil, 1024, 1024)
	if _, ok := err.(websocket.HandshakeError); ok {
		// Если это не WebSocket запрос, возвращаем ошибку
		http.Error(w, "Not a websocket handshake", 400)
		return
	} else if err != nil {
		// Другие ошибки при установке соединения
		return
	}

	// Получаем имя игрока из URL параметров
	// Например: ws://localhost:8080/ws?name=Иван
	playerName := "Player" // Имя по умолчанию
	params, _ := url.ParseQuery(r.URL.RawQuery)
	if len(params["name"]) > 0 {
		playerName = params["name"][0]
	}

	// Ищем свободную комнату или создаем новую
	// Свободная комната - это комната с одним игроком, ожидающая второго
	var room *room
	if len(freeRooms) > 0 {
		// Есть свободные комнаты - присоединяемся к первой
		for _, r := range freeRooms {
			room = r
			break
		}
	} else {
		// Нет свободных комнат - создаем новую
		room = NewRoom("") // Пустое имя = генерируется автоматически
	}

	// Создаем нового игрока
	player := game.NewPlayer(playerName)
	
	// Создаем соединение игрока (связь между WebSocket, игроком и комнатой)
	pConn := NewPlayerConn(ws, player, room)
	
	// Отправляем игрока в комнату через канал
	// Это безопасный способ добавления игрока в многопоточной среде
	room.join <- pConn

	// Логируем подключение игрока
	log.Printf("Player: %s has joined to room: %s", pConn.Name, room.name)
}

// main - точка входа в программу
// Запускает HTTP/WebSocket сервер для многопользовательской игры в крестики-нолики
func main() {
	// === ЗАГРУЗКА КОНФИГУРАЦИИ ===
	// Читаем настройки из переменных окружения (PORT, HOST и т.д.)
	cfg := config.Load()
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	// === НАСТРОЙКА ЛОГИРОВАНИЯ ===
	// LstdFlags - дата и время, Lshortfile - имя файла и номер строки
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("Starting Tic-Tac-Toe Game Server...")

	// === РЕГИСТРАЦИЯ МАРШРУТОВ ===
	// "/" - главная страница с HTML интерфейсом
	http.HandleFunc("/", homeHandler)
	
	// "/ws" - WebSocket endpoint для игры
	http.HandleFunc("/ws", wsHandler)
	
	// "/static/" - статические файлы (CSS, JavaScript, изображения)
	http.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		// Обслуживаем файлы из папки static/
		// r.URL.Path[1:] убирает первый слэш из пути
		http.ServeFile(w, r, r.URL.Path[1:])
	})

	// === GRACEFUL SHUTDOWN ===
	// Запускаем горутину для корректного завершения при Ctrl+C
	go func() {
		// Создаем канал для получения системных сигналов
		sigChan := make(chan os.Signal, 1)
		
		// Подписываемся на сигналы прерывания (Ctrl+C) и завершения
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		
		// Ждем сигнала завершения
		<-sigChan
		
		// Выводим информацию и завершаем работу
		log.Println("Shutting down gracefully...")
		log.Printf("Total rooms created: %d", len(allRooms))
		os.Exit(0)
	}()

	// === ЗАПУСК СЕРВЕРА ===
	log.Printf("Server listening on %s", addr)
	log.Printf("Open http://localhost:%s in your browser", cfg.Port)

	// Создаем HTTP сервер с таймаутами
	server := &http.Server{
		Addr:         addr,                                              // Адрес для прослушивания
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,    // Таймаут чтения запроса
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,   // Таймаут отправки ответа
	}

	// Запускаем сервер (блокирующий вызов)
	// ВАЖНО: Если порт 8080 занят, здесь произойдет ошибка
	// "bind: Only one usage of each socket address" означает, что порт уже используется
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("ListenAndServe error:", err)
	}
}