package models

// Dipakai oleh /api/input
type InputTanaman struct {
    Nama         string `json:"nama"`
    Lahan        string `json:"lahan"`
    UmurHari     int    `json:"umur_hari"`
    JenisLahan   string `json:"jenis_lahan"`
    KondisiTanah string `json:"kondisi_tanah"`
}

// Dipakai oleh /api/analisis
// (lihat di frontend: body kirim nama, lahan, jenis_lahan)
type InputAnalisis struct {
    Nama       string `json:"nama"`
    Lahan      string `json:"lahan"`
    JenisLahan string `json:"jenis_lahan"`
}
