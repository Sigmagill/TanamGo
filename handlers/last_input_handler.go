package handlers

import (
    "encoding/json"
    "net/http"

    "FUNGPRO/configs"
    "FUNGPRO/models"
)

// GET /api/last-input
func LastInputHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    var t models.Tanaman
    err := configs.DB.QueryRow(`
        SELECT id, nama, lahan, umur_hari, jenis_lahan, kondisi_tanah, created_at
        FROM tanaman
        ORDER BY created_at DESC
        LIMIT 1
    `).Scan(&t.ID, &t.Nama, &t.Lahan, &t.UmurHari, &t.JenisLahan, &t.KondisiTanah, &t.CreatedAt)

    if err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":  "error",
            "message": "Belum ada data tanaman tersimpan",
        })
        return
    }

    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": "success",
        "data":   t,
    })
}
