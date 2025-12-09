package main

import (
    "log"
    "net/http"

    "FUNGPRO/configs"
    "FUNGPRO/handlers"
)

func main() {
    configs.Connect()

    // ROUTE API
    http.HandleFunc("/api/input",       handlers.InputTanamanHandler)
    http.HandleFunc("/api/analisis",    handlers.AnalisisHandler)
    http.HandleFunc("/api/rekomendasi", handlers.RekomendasiHandler)
    http.HandleFunc("/api/simulasi",    handlers.SimulasiHandler)

    // ROUTE FRONTEND (serve file HTML, CSS, JS)
    fs := http.FileServer(http.Dir("./frontend"))
    http.Handle("/", fs)

    log.Println("Server running at :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
