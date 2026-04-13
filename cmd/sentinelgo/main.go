package main

import (
	"SentinelGo/internal/api"
	"SentinelGo/internal/audit"
	"SentinelGo/internal/engine"
	"SentinelGo/internal/policy"
	"log"
	"net/http"
)

func main() {
	store, err := policy.Load("policy.json")
	if err != nil {
		log.Fatalf("failed to load policy: %v", err)
	}

	evaluator := engine.New(store)
	logger := audit.New()

	handler := &api.Handler{
		Evaluator: evaluator,
		Logger:    logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/evaluate", handler.Evaluate)
	mux.HandleFunc("/audit", handler.Audit)
	mux.HandleFunc("/audit/verify", handler.Verify)

	log.Println("SentinelGo running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
