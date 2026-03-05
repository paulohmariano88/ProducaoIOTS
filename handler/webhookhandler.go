package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"producaoiot/model"
	"time"
)

type WisePayload struct {
	Time   string `json:"time"`
	Device string `json:"device"`
	Tags   []struct {
		Name  string  `json:"name"`
		Value float64 `json:"value"`
	} `json:"tags"`
}

type WiseParadaPayload struct {
	Time   string `json:"time"`
	Device string `json:"device"`
	Tags   []struct {
		Name   string  `json:"name"`
		Value  float64 `json:"value"`
		Signal int16   `json:"signal"`
	} `json:"tags"`
}

func WebhookWiseHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Erro ao ler corpo: %v", err)
		return
	}
	defer r.Body.Close()

	var data WisePayload
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("Erro no Unmarshal: %v", err)
		return
	}

	agora := time.Now()

	for _, tag := range data.Tags {
		posto := model.GetPostoByChannel(tag.Name)

		if posto.ID != 0 {
			novaProd := model.Producao{
				PostoID:    posto.ID,
				Quantidade: int(tag.Value),
				Tempo:      agora,
			}

			model.NewProducao(novaProd)
		}
	}

	w.WriteHeader(http.StatusOK)
}

func WebhookParadaHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Chegou")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Erro ao ler corpo: %v", err)
		return
	}

	defer r.Body.Close()

	var data WiseParadaPayload
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("Erro no Unmarshal: %v", err)
		return
	}

	agora := time.Now()

	for _, tag := range data.Tags {
		posto := model.GetPostoByChannel(tag.Name)

		if posto.ID != 0 {
			novaParada := model.Parada{
				DTInicial:  agora,
				IDPosto:    posto,
				TipoParada: 1,
			}
            log.Printf("Erro no Unmarshal: %v", err)
			if tag.Value == 1 {
				model.InsertParada(novaParada)
			} else {
				model.FinalizarParada(posto.ID, agora)
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}
