package model

import (
	"log"
	"producaoiot/connection"
	"time"
)

type Producao struct {
	ID         int       `json:"id"`
	PostoID    int       `json:"posto_id"`
	Quantidade int       `json:"quantidade"`
	Tempo      time.Time `json:"tempo"`
}

type ProducaoAgrupada struct {
	Intervalo  string // Recebe o FROM_UNIXTIME como string formatada
	PostoID    int
	Total      int
	TempoCiclo float64
}

func NewProducao(producao Producao) int64 {
	db := connection.CreateConnectionSQL()
	defer db.Close()
	query := "INSERT INTO producao(posto_id, quantidade, tempo) VALUES(?, ?, ?)"
	response, err := db.Exec(query, producao.PostoID, producao.Quantidade, producao.Tempo)
	if err != nil {
		log.Printf("Erro ao inserir produção: %v", err)
		return 0
	}
	id, _ := response.LastInsertId()
	return id
}

func GetAllProducao() []Producao {
	db := connection.CreateConnectionSQL()
	defer db.Close()

	// 1. Definir a Query
	query := "SELECT id, posto_id, quantidade, tempo FROM producao ORDER BY tempo DESC"

	// 2. Executar a busca
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Erro ao buscar produções: %v", err)
		return nil
	}
	defer rows.Close()

	// 3. Criar a lista que armazenará os resultados
	var producoes []Producao

	// 4. Iterar sobre as linhas do banco
	for rows.Next() {
		var p Producao
		// O Scan preenche a struct. O driver SQL converte o TIMESTAMP para time.Time automaticamente
		err := rows.Scan(&p.ID, &p.PostoID, &p.Quantidade, &p.Tempo)
		if err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			continue
		}
		producoes = append(producoes, p)
	}

	return producoes
}

func GetProducaoByPosto(postoID int) []Producao {
	db := connection.CreateConnectionSQL()
	defer db.Close()

	// 1. Query com filtro WHERE
	query := "SELECT id, posto_id, quantidade, tempo FROM producao WHERE posto_id = ? ORDER BY tempo DESC"

	// 2. Passamos o postoID como argumento para evitar SQL Injection
	rows, err := db.Query(query, postoID)
	if err != nil {
		log.Printf("Erro ao filtrar produções por posto: %v", err)
		return nil
	}
	defer rows.Close()

	var producoes []Producao

	for rows.Next() {
		var p Producao
		err := rows.Scan(&p.ID, &p.PostoID, &p.Quantidade, &p.Tempo)
		if err != nil {
			log.Printf("Erro ao escanear linha: %v", err)
			continue
		}
		producoes = append(producoes, p)
	}

	return producoes
}

func GetProducaoAgrupadaPorPeriodo() []ProducaoAgrupada {
	db := connection.CreateConnectionSQL()
	defer db.Close()
	query := `
        SELECT 
            FROM_UNIXTIME(FLOOR(UNIX_TIMESTAMP(tempo) / 3600) * 3600, '%d/%m/%y %H:%i') AS intervalo,
            posto_id,
            SUM(quantidade) AS total,
			(((3600 / 60) * 60) / NULLIF(SUM(quantidade), 0)) AS templo_ciclo
        FROM 
            producao
        GROUP BY 
            FLOOR(UNIX_TIMESTAMP(tempo) / 3600),
			intervalo, 
            posto_id
        ORDER BY 
            FLOOR(UNIX_TIMESTAMP(tempo) / 3600) DESC
		LIMIT 24;`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Erro ao buscar produções agrupadas: %v", err)
		return nil
	}
	defer rows.Close()

	var resultados []ProducaoAgrupada

	for rows.Next() {
		var res ProducaoAgrupada
		// Agora o Scan bate exatamente com as 3 colunas da Query
		err := rows.Scan(&res.Intervalo, &res.PostoID, &res.Total, &res.TempoCiclo)
		if err != nil {
			log.Printf("Erro ao escanear linha agrupada: %v", err)
			continue
		}
		resultados = append(resultados, res)
	}

	return resultados
}
