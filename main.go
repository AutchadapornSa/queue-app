package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type QueueState struct {
	mu         sync.Mutex
	lastChar   rune
	lastNumber int
}

var queue = &QueueState{
	lastChar:   'Z',
	lastNumber: 9,
}

func (q *QueueState) nextTicket() string {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.lastNumber++

	if q.lastNumber > 9 {
		q.lastNumber = 0
		q.lastChar++
	}

	if q.lastChar > 'Z' {
		q.lastChar = 'A'
	}

	return fmt.Sprintf("%c%d", q.lastChar, q.lastNumber)
}

func (q *QueueState) reset() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.lastChar = 'Z'
	q.lastNumber = 9
}

func nextQueueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	ticket := queue.nextTicket()
	response := map[string]string{
		"ticketNumber": ticket,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func resetQueueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	queue.reset()
	response := map[string]string{
		"message": "Queue has been reset successfully.",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/next-queue", nextQueueHandler)
	mux.HandleFunc("/api/reset-queue", resetQueueHandler)

	handler := corsMiddleware(mux)

	fmt.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
