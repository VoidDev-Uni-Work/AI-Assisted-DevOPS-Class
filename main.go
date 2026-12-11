package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Simple struct {
	Name        string
	Description string
	Url         string
}

func SimpleFactory(host string) Simple {
	return Simple{
		Name:        "Hello",
		Description: "World",
		Url:         host,
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	simple := SimpleFactory(r.Host)
	jsonOutput, err := json.Marshal(simple)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, string(jsonOutput))
}

func main() {
	const address = ":4444"

	fmt.Println("Server started on port " + address[1:])
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(address, nil))
}
