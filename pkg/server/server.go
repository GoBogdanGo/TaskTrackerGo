package server

import (
	"log"
	"module1/pkg/api"
	"net/http"
)

const port = "7540" // дефолт порт

func Run() {
	// забираем фронтенд
	webDir := "./web"
	handler := http.FileServer(http.Dir(webDir)) // отдаем файлы из папки c фронтом
	http.Handle("/", handler)

	log.Println("Сервер запущен: http://localhost:" + port)

	// подключаем API
	api.Init()

	// запускаем сервер на порту 7540
	err := http.ListenAndServe(":"+port, nil)

	// если сервер не запустился - выводим ошибку
	if err != nil {
		log.Fatal(err)
	}
}
