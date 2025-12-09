package models

type SimulasiOutput struct {
    TanamanSaatIni  Tanaman `json:"tanaman_saat_ini"`
    TanamanRotasi   Tanaman `json:"tanaman_rotasi"`
    TotalUmurHari   int     `json:"total_umur_hari"`
    KesesuaianLahan string  `json:"kesesuaian_lahan"`
    Catatan         string  `json:"catatan"`
}
