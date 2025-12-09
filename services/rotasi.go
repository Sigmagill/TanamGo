package services

import (
    "database/sql"
    "FUNGPRO/configs"
    "FUNGPRO/models"
)

// Bentuk JSON yang diharapkan frontend di /api/rekomendasi
type RekomendasiResponse struct {
    TanamanSekarang string `json:"tanaman_sekarang"`
    Rekomendasi     []struct {
        Nama string `json:"nama"`
    } `json:"rekomendasi"`
    Alasan string `json:"alasan"`
}

func GetRekomendasiRotasi(namaTanaman string) (RekomendasiResponse, error) {
    var rec models.RekomendasiRotasi

    err := configs.DB.QueryRow(`
        SELECT id, tanaman_awal, tanaman_rekomendasi, alasan
        FROM rekomendasi_rotasi
        WHERE tanaman_awal = $1
        LIMIT 1
    `, namaTanaman).Scan(&rec.ID, &rec.TanamanAwal, &rec.TanamanRekomendasi, &rec.Alasan)

    if err == sql.ErrNoRows {
        return RekomendasiResponse{
            TanamanSekarang: namaTanaman,
            Rekomendasi:     []struct{ Nama string `json:"nama"` }{{Nama: "(tidak ditemukan)"}},
            Alasan:          "Tidak ada rekomendasi rotasi untuk tanaman ini di database.",
        }, nil
    } else if err != nil {
        return RekomendasiResponse{}, err
    }

    return RekomendasiResponse{
        TanamanSekarang: namaTanaman,
        Rekomendasi:     []struct{ Nama string `json:"nama"` }{{Nama: rec.TanamanRekomendasi}},
        Alasan:          rec.Alasan,
    }, nil
}
