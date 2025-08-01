package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"rinhadebackend/internal/core"
	"io"
	"time"
)

var errorMessageFetching = "Error fetching health check:" 
var errorMessageReading = "Error reading health check response body:"
var errorMessageParsing = "Error parsing health check response:"

func GetHealthCheckDefault() string {
	var defaultHealthCheck core.HealthCheckStatus
	url := os.Getenv("PAYMENT_PROCESSOR_DEFAULT_URL")
	res, err := http.Get(url + "/payments/service-health")
	checkError(err, errorMessageFetching)	

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	checkError(err, errorMessageReading)	

	err = json.Unmarshal(body, &defaultHealthCheck)
	checkError(err, errorMessageParsing)

	return isValidStatus(defaultHealthCheck.Status, defaultHealthCheck.BackupTime)

}

func GetHealthCheckFallback() string {
	var fallbackHealthCheck core.HealthCheckStatus
	url := os.Getenv("PAYMENT_PROCESSOR_FALLBACK_URL")
	res, err := http.Get(url + "/payments/service-health")
	checkError(err, errorMessageFetching)

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	checkError(err, errorMessageReading)

	err = json.Unmarshal(body, &fallbackHealthCheck)
	checkError(err, errorMessageParsing)
	
	return isValidStatus(fallbackHealthCheck.Status, fallbackHealthCheck.BackupTime)
}

func isValidStatus(failing bool, timeout time.Time) string {
	if !failing {
		return "HEALTHY"
	} 
	return "" + timeout.String()
}


func checkError(err error, errorMessage string) {
	if err != nil {
		fmt.Println(errorMessage, err)
	}
}