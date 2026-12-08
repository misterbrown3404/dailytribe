package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type VerifyRequest struct {
	Provider     string `json:"provider"` // github, strava, duolingo
	Username     string `json:"username"`
	GoalKeyword  string `json:"goal_keyword,omitempty"`
}

type VerifyResponse struct {
	Success    bool    `json:"success"`
	ExternalID string  `json:"external_id"`
	Confidence float32 `json:"confidence"`
	Message    string  `json:"message"`
}

func verifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Verifying activity for provider: %s, user: %s", req.Provider, req.Username)

	// Simulated verification logic (can be expanded to real GitHub API, Strava API, or OCR)
	success := true
	confidence := float32(0.95)
	msg := fmt.Sprintf("Successfully verified activity on %s for %s", req.Provider, req.Username)

	resp := VerifyResponse{
		Success:    success,
		ExternalID: fmt.Sprintf("%s-ext-%d", req.Provider, 12345),
		Confidence: confidence,
		Message:    msg,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/verify", verifyHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	port := ":50051"
	log.Printf("DailyTribe Go Verification Microservice starting on port %s...", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
