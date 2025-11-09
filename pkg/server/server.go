package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Vessbi/Final-YP/pkg/api"
)

// getPort определяет порт для сервера
func getPort() string {
	//Устанавливаем порт через переменную окружения TODO_PORT если она задана
	port := os.Getenv("TODO_PORT")
	// Проверка на пустую строку
	if port == "" {
		log.Println("Переменная окружения TODO_PORT не задана. Используется порт по умолчанию: :7540")
		return ":7540"
	}
	log.Printf("Используется порт из переменной окружения: %s\n", port)
	return ":" + port
}

// Проверяем наличие дирректории web и определяем путь
func getWebDir() (string, error) {
	//Возвращаем абсолютный путь к дирректории содержащие файлы фронтенда
	webDir, err := filepath.Abs("web")
	if err != nil {
		return "", err
	}
	//Проверяем наличие дирректории
	_, err = os.Stat(webDir)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("директория %s не найдена", webDir)
	}
	return webDir, nil
}

// Server запускает веб‑сервер
func Run() error {
	webDir, err := getWebDir()
	if err != nil {
		return fmt.Errorf("Дирректория web не найдена: %w", err)
	}
	log.Printf("Используется фронтенд из: %s", webDir)

	// создаем обработчик событий
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	//регестрируем все API обработчики
	api.Init()

	//создаем web - server
	err = http.ListenAndServe(getPort(), nil)
	if err != nil {
		return fmt.Errorf("ошибка при запуске сервера: %w", err)
	}
	return nil
}
