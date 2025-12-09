package repositories

import (
    "FUNGPRO/configs"
    "FUNGPRO/models"
)

func GetAllTanaman() ([]models.Tanaman, error) {
    rows, err := configs.DB.Query("SELECT id, nama, kebutuhan_nutrisi, toleransi_ph, durasi_tanam, kategori FROM tanaman")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []models.Tanaman

    for rows.Next() {
        var t models.Tanaman
        if err := rows.Scan(&t.ID, &t.Nama, &t.Lahan, &t.UmurHari, &t.JenisLahan, &t.KondisiTanah, &t.CreatedAt); err != nil {
            return nil, err
        }
        result = append(result, t)
    }

    return result, nil
}
