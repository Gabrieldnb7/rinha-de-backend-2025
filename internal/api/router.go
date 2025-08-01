package api

import (
	"net/http"
)

func HandleRoutes(mux *http.ServeMux){
	mux.HandleFunc("/payments", HandlePaymentRequest)
}