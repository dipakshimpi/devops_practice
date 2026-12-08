package main

import (
    "fmt"
    "net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello! Go Application V2 - Successfully built using GitHub Actions CI Pipeline.")
}

func main() {
    http.HandleFunc("/", homeHandler)

    fmt.Println("Go server starting on port 8080")

    http.ListenAndServe(":8080", nil)
}
