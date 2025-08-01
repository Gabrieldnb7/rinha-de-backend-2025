package worker

import (
	"fmt"
	"net/http"
	"encoding/json"
	"rinhadebackend/internal/api"
	"os"
	"time"
	"rinhadebackend/internal/nosql"
	"rinhadebackend/internal/core"
	"bytes"
)

var payment core.PaymentRequest
func ProcessPayment(paymentRequest core.PaymentRequest) {
    processorDefaultURL := os.Getenv("PAYMENT_PROCESSOR_DEFAULT_URL")
    processorFallbackURL := os.Getenv("PAYMENT_PROCESSOR_FALLBACK_URL")
    processorType := "default"
    processedStatus := ""
    requestedAt := time.Now().UTC().Format(time.RFC3339Nano)

    // Health check
    defaultHealth := api.GetHealthCheckDefault()

    body := map[string]interface{}{
        "correlationId": paymentRequest.CorrelationID,
        "amount":        paymentRequest.Amount,
        "requestedAt":   requestedAt,
    }
    reqBody, _ := json.Marshal(body)

    if defaultHealth == "HEALTHY" {
        resp, err := http.Post(processorDefaultURL+"/payments", "application/json", bytes.NewReader(reqBody))
        if err != nil || resp.StatusCode != http.StatusOK {
            fmt.Println("Erro ao processar pagamento:", resp.Status)
            return
        }
        processedStatus = "PROCESSED"
    } else {
        processorType = "fallback"
        resp, err := http.Post(processorFallbackURL+"/payments", "application/json", bytes.NewReader(reqBody))
        if err != nil || resp.StatusCode != http.StatusOK {
            fmt.Println("Erro ao processar pagamento (fallback):", resp.Status)
            return
        }
    }

    succeededPayment := core.ProcessedPayment {
        CorrelationID: paymentRequest.CorrelationID,
        Amount:        paymentRequest.Amount,
        Status:        processedStatus,
        Processor:     processorType,
        CreatedAt:     requestedAt,
    }

    data, _ := json.Marshal(succeededPayment)
    if err := nosql.RedisDB.LPush(nosql.NoSQLContext, "processed_payments", data).Err(); err != nil {
        fmt.Println("Failed to queue payment")
        return
    }
    fmt.Println("Log: Payment processed successfully")
}
func Log() {
	fmt.Println("Worker is running")
}