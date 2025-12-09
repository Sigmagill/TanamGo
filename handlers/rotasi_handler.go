package handlers

import (
    "encoding/json"
    "net/http"

    "FUNGPRO/services"
)

// GET /api/rekomendasi?tanaman=Nama
func RekomendasiHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    tanaman := r.URL.Query().Get("tanaman")
    if tanaman == "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":  "error",
            "message": "Parameter 'tanaman' diperlukan",
        })
        return
    }

    result, err := services.GetRekomendasiRotasi(tanaman)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":  "error",
            "message": "Gagal mengambil rekomendasi: " + err.Error(),
        })
        return
    }

    // Frontend langsung pakai field-nya
    json.NewEncoder(w).Encode(result)
}
