package core

import (
	"time"
)

type PaymentRequest struct {
		CorrelationID string  `json:"correlationId"`
		Amount        float64 `json:"amount"`
}

type ProcessedPayment struct {
	CorrelationID string  `json:"correlationId"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	Processor     string  `json:"processor"`
	CreatedAt     string  `json:"createdAt"`
}

type HealthCheckStatus struct {
	Status       bool
	BackupTime   time.Time
}
