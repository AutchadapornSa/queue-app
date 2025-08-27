package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNextTicketLogic(t *testing.T) {
	q := &QueueState{lastChar: 'A', lastNumber: -1}

	for i := 0; i < 10; i++ {
		expected := fmt.Sprintf("A%d", i)
		actual := q.nextTicket()
		if actual != expected {
			t.Errorf("Expected %s, but got %s", expected, actual)
		}
	}
	expectedB0 := "B0"
	actualB0 := q.nextTicket()
	if actualB0 != expectedB0 {
		t.Errorf("Expected rollover to %s, but got %s", expectedB0, actualB0)
	}

	q.lastChar = 'Z'
	q.lastNumber = 8
	q.nextTicket()

	expectedA0 := "A0"
	actualA0 := q.nextTicket()
	if actualA0 != expectedA0 {
		t.Errorf("Expected rollover from Z9 to %s, but got %s", expectedA0, actualA0)
	}
}

func TestResetLogic(t *testing.T) {
	q := &QueueState{lastChar: 'C', lastNumber: 5}
	q.reset()

	expected := "A0"
	actual := q.nextTicket()
	if actual != expected {
		t.Errorf("After reset, expected next ticket to be %s, but got %s", expected, actual)
	}
}

func TestNextQueueHandler(t *testing.T) {

	queue.reset()

	req, err := http.NewRequest("POST", "/api/next-queue", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(nextQueueHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Could not parse response JSON: %v", err)
	}

	expectedTicket := "A0"
	if response["ticketNumber"] != expectedTicket {
		t.Errorf("handler returned unexpected body: got %v want %v", response["ticketNumber"], expectedTicket)
	}
}

func TestResetQueueHandler(t *testing.T) {
	queue.lastChar = 'F'
	queue.lastNumber = 2

	req, err := http.NewRequest("POST", "/api/reset-queue", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(resetQueueHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	nextTicket := queue.nextTicket()
	if nextTicket != "A0" {
		t.Errorf("Queue was not reset. Expected next ticket to be A0, but got %s", nextTicket)
	}
}
