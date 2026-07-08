package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"gateway-transfer-go/database"
	"gateway-transfer-go/handler"
)

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func main() {
	database.Connect()

	mux := http.NewServeMux()
	mux.HandleFunc("/inquiry_account", handler.InquiryAccountHandler)
	mux.HandleFunc("/transfer", handler.TransferHandler)
	mux.HandleFunc("/check_status", handler.CheckStatusHandler)
	mux.HandleFunc("/reversal", handler.ReversalHandler)

	mux.HandleFunc("/trx_gateway_log", handler.TrxGatewayLogHandler)

	port := env("APP_PORT", "8095")

	log.Printf("Gateway Transfer service running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}