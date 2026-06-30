package main

import (
  "fmt"
  "net/http"
)

func main() {
  response, err := http.Get("http://service-b:8080/api/v1/data")
  if err!= nil {
    fmt.Println("Error:", err)
    return
  }
  defer response.Body.Close()
  fmt.Println("Response:", response.Status)
}