package services

import (
    "FUNGPRO/models"
)

// AnalisisResult = bentuk data yang dipakai frontend:
// data.hasil.Kesesuaian, data.hasil.Alasan, data.hasil.Karakteristik
type AnalisisResult struct {
    Kesesuaian    string                    `json:"Kesesuaian"`
    Alasan        string                    `json:"Alasan"`
    Karakteristik models.KarakteristikLahan `json:"Karakteristik"`
}

// AnalisisLahan menilai kesesuaian tanaman terhadap karakteristik lahan.
func AnalisisLahan(input models.InputAnalisis, lahan models.KarakteristikLahan) AnalisisResult {
    hasil := "Cocok"
    alasan := "Jenis lahan sesuai dengan karakteristik pada database."

    if input.JenisLahan != "" && input.JenisLahan != lahan.JenisLahan {
        hasil = "Kurang cocok"
        alasan = "Jenis lahan pada input berbeda dengan data karakteristik."
    }

    if lahan.Rekomendasi != "" {
        if alasan != "" {
            alasan += " "
        }
        alasan += "Rekomendasi: " + lahan.Rekomendasi
    }

    return AnalisisResult{
        Kesesuaian:    hasil,
        Alasan:        alasan,
        Karakteristik: lahan,
    }
}
