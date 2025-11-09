package main

import (
	"log"

	"github.com/Vessbi/Final-YP/pkg/db"
	"github.com/Vessbi/Final-YP/pkg/server"
	"github.com/joho/godotenv"
)

func main() {
	//Загружаем переменные из файла .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Ошибка при загрузке .env файла: ", err)
	}
	//Содаем базу данных
	err = db.Init()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	//Запускаем сервер
	log.Println("Сервер запущен")
	err = server.Run()
	if err != nil {
		log.Fatal(err)
	}
}
