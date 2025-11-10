package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
id      INTEGER PRIMARY KEY AUTOINCREMENT,
date    CHAR(8) NOT NULL DEFAULT "",
title   VARCHAR(255) NOT NULL,
comment TEXT,
repeat  VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS scheduler_date ON scheduler (date);
`

var db *sql.DB

func getDBPath() string {
	// Определяем путь к файлу базы данных через переменую окружения TODO_DBFILE
	dbFile := os.Getenv("TODO_DBFILE")

	// Проверка на пустую строку
	if dbFile == "" {
		log.Println("Переменная окружения TODO_DBFILE не задана. Используется путь по умолчанию: scheduler.db")
		return "scheduler.db"
	}

	log.Printf("Используется путь к базе данных из переменной окружения: %s\n", dbFile)
	return dbFile
}

// Функция для закрытия соединения с базой данных после завершения работы
func Close() error {
	if db == nil {
		return nil
	}
	return db.Close()
}

func Init() error {
	dbFile := getDBPath()
	//Проверяем существование файла переданного в dbFile
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}
	//Открываем соединение с БД
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("Не удалось открыть базу данных %s: %w", dbFile, err)
	}

	//Если файл отсутсвовал, то выполнить создание по SQL командам из schema
	if install == true {
		_, err := db.Exec(schema)
		if err != nil {
			return fmt.Errorf("ошибка создания схемы базы данных: %w", err)
		}
		log.Println("Создана таблица scheduler и индекс scheduler_date")
	}
	log.Printf("Выполнено соединение с базой данных: %s", dbFile)
	return nil
}
