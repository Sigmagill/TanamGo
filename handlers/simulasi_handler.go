package handlers

import (
    "encoding/json"
    "net/http"

    "FUNGPRO/services"
)

// GET /api/simulasi?tanaman=Nama&jenis_lahan=Jenis
func SimulasiHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    tanaman := r.URL.Query().Get("tanaman")
    jenisLahan := r.URL.Query().Get("jenis_lahan")

    if tanaman == "" || jenisLahan == "" {
        http.Error(w, "tanaman dan jenis_lahan wajib diisi", http.StatusBadRequest)
        return
    }

    result, err := services.Simulasi(tanaman, jenisLahan)
    if err != nil {
        http.Error(w, "Gagal menjalankan simulasi: "+err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(result)
}
