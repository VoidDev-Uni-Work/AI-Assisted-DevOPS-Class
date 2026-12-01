package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
)

type Simple struct {
    First        string
    Second       string
    Url          string
}

func handler(w http.ResponseWriter, r *http.Request) {
    simple := Simple{"Today is Yesterday's Tomorrow", "As Tomorrow Become Yesterday", r.Host}

    jsonOutput, _ := json.Marshal(simple)

    w.Header().Set("Content-Type", "application/json")

    fmt.Fprintln(w, string(jsonOutput))
}

func main() {
    fmt.Println("Server started on port 4444")
    http.HandleFunc("/", handler)
    log.Fatal(http.ListenAndServe(":4444", nil))
}
