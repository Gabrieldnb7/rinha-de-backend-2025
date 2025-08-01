package api

import (
	"net/http"
	"rinhadebackend/internal/nosql"
	"encoding/json"
	"fmt"
	"rinhadebackend/internal/core"
)

func HandlePaymentRequest(w http.ResponseWriter, r *http.Request){
	// Verifica se o metodo é Post
	// vai receber o json com info do pagamento
	// adicionar na fila com o redis
	// vai retornar 200
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid Method to request", http.StatusMethodNotAllowed)
		return
	}

	var payment core.PaymentRequest

	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(payment)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	if err := nosql.RedisDB.LPush(nosql.NoSQLContext, "payments_queue", data).Err(); err != nil {
		http.Error(w, "Failed to queue payment", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	fmt.Println("Log: Payment accepted")
}
