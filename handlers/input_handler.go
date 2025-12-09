package handlers

import (
    "encoding/json"
    "fmt"
    "net/http"

    "FUNGPRO/configs"
    "FUNGPRO/models"
)

func InputTanamanHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    // Log sederhana biar kita tahu handler-nya kepanggil
    fmt.Println(">>> /api/input DIPANGGIL, method:", r.Method)

    if r.Method != http.MethodPost {
        http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
        return
    }

    var input models.InputTanaman
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        fmt.Println("ERROR JSON:", err)
        http.Error(w, "JSON tidak valid: "+err.Error(), http.StatusBadRequest)
        return
    }

    fmt.Printf("DATA DITERIMA: %#v\n", input)

    // Simpan ke tabel tanaman (struktur sesuai tanamgo.sql)
    _, err := configs.DB.Exec(`
        INSERT INTO tanaman (nama, lahan, umur_hari, jenis_lahan, kondisi_tanah, created_at)
        VALUES ($1, $2, $3, $4, $5, NOW())
    `, input.Nama, input.Lahan, input.UmurHari, input.JenisLahan, input.KondisiTanah)

    if err != nil {
        fmt.Println("SQL ERROR:", err)
        http.Error(w, "Gagal menyimpan ke database: "+err.Error(), http.StatusInternalServerError)
        return
    }

    fmt.Println(">>> DATA BERHASIL DISIMPAN")

    json.NewEncoder(w).Encode(map[string]interface{}{
        "status":  "success",
        "message": "Data berhasil disimpan",
        "data":    input,
    })
}
