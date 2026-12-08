package main

import (
    "fmt"
    "net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello! Go application is running inside Docker and Kubernetes.")
}

func main() {
    http.HandleFunc("/", homeHandler)

    fmt.Println("Go server starting on port 8080")

    http.ListenAndServe(":8080", nil)
}
