package model

import (
	"log"
	"producaoiot/connection"
)

type Fabrica struct {
	ID     int    `json:"id"`
	Nome   string `json:"nome"`
	Status bool   `json:"status"`
}

func NewFabrica(nome string, status bool) int64 {

	db := connection.CreateConnectionSQL()
	defer db.Close()
	query := "INSERT INTO fabrica(nome) VALUES(?)"
	response, err := db.Exec(query, nome)
	if err != nil {
		log.Printf("Erro ao inserir fábrica: %v", err)
		return 0
	}
	id, _ := response.LastInsertId()
	return id
}

func GetFabricaByID(id int) (Fabrica, error) {

	db := connection.CreateConnectionSQL()
	defer db.Close()
	var fabrica Fabrica
	query := "SELECT id, nome, status FROM fabrica WHERE id = ?"
	response := db.QueryRow(query, id)
	response.Scan(&fabrica.ID, &fabrica.Nome, &fabrica.Status)
	return fabrica, nil
}

func GetAllFabricas() []Fabrica {
    db := connection.CreateConnectionSQL()
    defer db.Close()

    var fabricas []Fabrica
    query := "SELECT id, nome, status FROM fabrica"
    
    rows, err := db.Query(query)
    if err != nil {
        log.Printf("Erro ao buscar fábricas: %v", err)
        return nil
    }
    defer rows.Close()

    for rows.Next() {
        var f Fabrica
        // Mapeia cada linha do banco para a struct
        err := rows.Scan(&f.ID, &f.Nome, &f.Status)
        if err != nil {
            log.Printf("Erro ao escanear linha: %v", err)
            continue
        }
        fabricas = append(fabricas, f)
    }

    return fabricas
}
