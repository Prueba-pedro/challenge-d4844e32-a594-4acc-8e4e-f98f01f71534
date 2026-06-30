package main

import (
  "fmt"
  "net/http"
)

func main() {
  http.HandleFunc("/api/v1/data", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Data from Service B")
  })
  http.ListenAndServe(":8080", nil)
}