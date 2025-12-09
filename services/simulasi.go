package services

import (
    "FUNGPRO/configs"
    "FUNGPRO/models"
)

// Bentuk JSON yang diharapkan frontend di /api/simulasi
type SimulasiOutput struct {
    TanamanSaatIni   models.Tanaman `json:"tanaman_sekarang"`
    RotasiBerikutnya string         `json:"rotasi_berikutnya"`
    TotalUmurRotasi  int            `json:"total_umur_hari"`
}

// Simulasi menghitung rotasi berikutnya + total umur
func Simulasi(namaTanaman, jenisLahan string) (SimulasiOutput, error) {
    var t models.Tanaman

    // Ambil data tanaman terakhir
    err := configs.DB.QueryRow(`
        SELECT id, nama, lahan, umur_hari, jenis_lahan, kondisi_tanah, created_at
        FROM tanaman
        WHERE nama = $1 AND jenis_lahan = $2
        ORDER BY created_at DESC
        LIMIT 1
    `, namaTanaman, jenisLahan).Scan(
        &t.ID, &t.Nama, &t.Lahan, &t.UmurHari, &t.JenisLahan, &t.KondisiTanah, &t.CreatedAt,
    )
    if err != nil {
        return SimulasiOutput{}, err
    }

    // Ambil rotasi dari tabel
    var nextTanaman string
    err = configs.DB.QueryRow(`
        SELECT tanaman_rekomendasi
        FROM rekomendasi_rotasi
        WHERE tanaman_awal = $1
        LIMIT 1
    `, namaTanaman).Scan(&nextTanaman)
    if err != nil {
        nextTanaman = "(tidak ditemukan)"
    }

    totalUmur := t.UmurHari + 90 // default tambahan 90 hari

    return SimulasiOutput{
        TanamanSaatIni:   t,
        RotasiBerikutnya: nextTanaman,
        TotalUmurRotasi:  totalUmur,
    }, nil
}
