package main

import (
    "encoding/json"
    "log"
    "net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    json.NewEncoder(w).Encode(map[string]string{
        "message": "Hola desde mi primera API DevOps!",
        "status":  "OK",
    })
}

func main() {
    http.HandleFunc("/", homeHandler)

    log.Println("Servidor iniciado en puerto 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}