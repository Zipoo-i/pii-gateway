package server

import (
	"encoding/json"
	"log"
	"net/http"
)

type messageRequest struct {
	Text string `json:"text"`
}

func echoHandler(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	defer request.Body.Close()

	var msg messageRequest
	if err := json.NewDecoder(request.Body).Decode(&msg); err != nil {
		http.Error(writer, "Bad Request: invalid JSON", http.StatusBadRequest)
		return
	}
	log.Printf("Данные получены %s", msg.Text)

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(writer).Encode(msg); err != nil {
		log.Printf("Ошибка при отправке ответа: %v", err)
	}
}

func ServerStart(address string) error {
	multx := http.NewServeMux()
	multx.HandleFunc("/echo", echoHandler)
	log.Printf("Сервер запущен и слушает %s...", address)
	return http.ListenAndServe(address, multx)
}
