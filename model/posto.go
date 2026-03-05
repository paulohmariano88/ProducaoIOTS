package model

import (
	"log"
	"producaoiot/connection"
)

type Posto struct {
	ID        int    `json:"id"`
	FabricaID int    `json:"fabrica_id"`
	Nome      string `json:"nome"`
	Status    bool   `json:"status"`
}

func InsertPostoTrabalho(posto Posto) int64 {

	db := connection.CreateConnectionSQL()
	defer db.Close()
	query := "INSERT INTO posto(fabrica_id, nome) VALUES(?, ?)"
	response, err := db.Exec(query, posto.FabricaID, posto.Nome)
	if err != nil {
		log.Printf("Erro ao inserir posto: %v", err)
		return 0
	}
	id, _ := response.LastInsertId()
	return id
}

func GetAllPostos() []Posto {
	db := connection.CreateConnectionSQL()
	defer db.Close()

	var postos []Posto
	query := "SELECT id, nome, status, fabrica_id FROM posto"

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Erro ao buscar postos: %v", err)
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var p Posto
		// Mapeia cada linha do banco para a struct
		err := rows.Scan(&p.ID, &p.Nome, &p.Status, &p.FabricaID)
		if err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			continue
		}
		postos = append(postos, p)
	}

	return postos
}

func GetPostoByChannel(channel string) Posto {
	db := connection.CreateConnectionSQL()
	defer db.Close()

	var p Posto
	query := "SELECT id, nome, status, fabrica_id FROM posto where nome = ?"
	row := db.QueryRow(query, channel)
	row.Scan(&p.ID, &p.Nome, &p.Status, &p.FabricaID)

	return p
}


func GetPostosByFabrica(fabricaID int) []Posto {
	db := connection.CreateConnectionSQL()
	defer db.Close()

	var postos []Posto
	// Filtramos pelo ID da fábrica
	query := "SELECT id, nome, status, fabrica_id FROM posto WHERE fabrica_id = ?"

	rows, err := db.Query(query, fabricaID)
	if err != nil {
		log.Printf("Erro ao buscar postos da fábrica %d: %v", fabricaID, err)
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var p Posto
		// Importante: a ordem no Scan deve ser a mesma do SELECT acima
		err := rows.Scan(&p.ID, &p.Nome, &p.Status, &p.FabricaID)
		if err != nil {
			log.Printf("Erro ao escanear linha do posto: %v", err)
			continue
		}
		postos = append(postos, p)
	}

	return postos
}