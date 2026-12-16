package main

import (
    "encoding/json"
    "log"
    "net/http"
	"os"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    json.NewEncoder(w).Encode(map[string]string{
        "message": "My first DevOps application deployed successfully!",
        "status":  "OK",
    })
}

func main() {
    http.HandleFunc("/", homeHandler)

    port := os.Getenv("PORT")

    if port == "" {
        port = "8080"
    }

    log.Println("Servidor iniciado en puerto " + port)

    log.Fatal(http.ListenAndServe(":"+port, nil))
}