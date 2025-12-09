package models

// Tanaman merepresentasikan record pada tabel "tanaman".
type Tanaman struct {
    ID           int    `json:"id"`
    Nama         string `json:"nama"`
    Lahan        string `json:"lahan"`
    UmurHari     int    `json:"umur_hari"`
    JenisLahan   string `json:"jenis_lahan"`
    KondisiTanah string `json:"kondisi_tanah"`
    CreatedAt    string `json:"created_at"`
}

// RekomendasiRotasi merepresentasikan record pada tabel "rekomendasi_rotasi".
type RekomendasiRotasi struct {
    ID                 int    `json:"id"`
    TanamanAwal        string `json:"tanaman_awal"`
    TanamanRekomendasi string `json:"tanaman_rekomendasi"`
    Alasan             string `json:"alasan"`
}

// KarakteristikLahan merepresentasikan record pada tabel "karakteristik_lahan".
type KarakteristikLahan struct {
    ID          int     `json:"id"`
    JenisLahan  string  `json:"jenis_lahan"`
    PHMin       float64 `json:"pH_min"`
    PHMax       float64 `json:"pH_max"`
    Drainase    string  `json:"drainase"`
    Kesuburan   string  `json:"kesuburan"`
    Rekomendasi string  `json:"rekomendasi"`
}
