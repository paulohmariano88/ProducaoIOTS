package model

import (
    "database/sql" // Importante adicionar para usar sql.NullTime
    "producaoiot/connection"
    "time"
)

type Parada struct {
    ID         int          `json:"id"`
    DTInicial  time.Time    `json:"dt_inicial"`
    // Usamos sql.NullTime para que o Go entenda valores NULL vindos do banco sem dar erro
    DTFinal    sql.NullTime `json:"dt_final"` 
    TipoParada int16        `json:"tipo_parada"`
    IDPosto    Posto        `json:"id_posto"`
}

func InsertParada(parada Parada) (int64, error) {
    db := connection.CreateConnectionSQL()
    defer db.Close()

    // 2. Padronizei o nome da tabela para 'parada_posto' e 'id_posto'
    query := "INSERT INTO parada_posto(dt_inicial, tipo_parada, id_posto) VALUES (?, ?, ?)"
    response, err := db.Exec(query, parada.DTInicial, parada.TipoParada, parada.IDPosto.ID)
    if err != nil {
        return 0, err
    }
    return response.LastInsertId()
}

func GetAllParadas() ([]Parada, error) {
    db := connection.CreateConnectionSQL()
    defer db.Close()

    query := "SELECT id, dt_inicial, dt_final, tipo_parada, id_posto FROM parada_posto ORDER BY dt_inicial DESC"
    rows, err := db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var paradas []Parada
    for rows.Next() {
        var p Parada
        // Graças ao sql.NullTime lá na struct, esse Scan não vai mais quebrar se dt_final for nulo
        err := rows.Scan(&p.ID, &p.DTInicial, &p.DTFinal, &p.TipoParada, &p.IDPosto.ID)
        if err != nil {
            return nil, err
        }
        paradas = append(paradas, p)
    }
    return paradas, nil
}

func FinalizarParada(posto_id int, dtFinal time.Time) error {
    db := connection.CreateConnectionSQL()
    defer db.Close()

    // 1. Padronizei tabela para parada_posto e coluna para id_posto
    query := "UPDATE parada_posto SET dt_final = ? WHERE id_posto = ? AND dt_final IS NULL"
    
    // 2. Corrigida a ordem dos argumentos (primeiro o dtFinal, depois o posto_id)
    _, err := db.Exec(query, dtFinal, posto_id)
    return err
}