package services

import (
    "log"
    "FUNGPRO/models"
)

type InputTanaman struct {
    Nama         string `json:"nama"`
    Lahan        string `json:"lahan"`
    UmurHari     int    `json:"umur_hari"`
    JenisLahan   string `json:"jenis_lahan"`
    KondisiTanah string `json:"kondisi_tanah"`
}

func SimpanInput(input models.InputTanaman) {
    log.Println("Input diterima:", input)
}