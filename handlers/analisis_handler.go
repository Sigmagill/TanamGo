package handlers

import (
    "encoding/json"
    "net/http"

    "FUNGPRO/configs"
    "FUNGPRO/models"
    "FUNGPRO/services"
)

// POST /api/analisis
func AnalisisHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
        return
    }

    var input models.InputAnalisis
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "JSON tidak valid", http.StatusBadRequest)
        return
    }

    var k models.KarakteristikLahan
    err := configs.DB.QueryRow(`
        SELECT id, jenis_lahan, pH_min, pH_max, drainase, kesuburan, rekomendasi
        FROM karakteristik_lahan
        WHERE jenis_lahan = $1
        LIMIT 1
    `, input.JenisLahan).Scan(
        &k.ID, &k.JenisLahan, &k.PHMin, &k.PHMax, &k.Drainase, &k.Kesuburan, &k.Rekomendasi,
    )
    if err != nil {
        http.Error(w, "Gagal mengambil data karakteristik lahan: "+err.Error(), http.StatusInternalServerError)
        return
    }

    hasil := services.AnalisisLahan(input, k)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": "success",
        "hasil":  hasil,
    })
}
