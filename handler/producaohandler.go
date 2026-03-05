package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"producaoiot/model"
)

func BuscaProducaoHandler(w http.ResponseWriter, r *http.Request) {
    // inicio := r.URL.Query().Get("inicio")
    // fim    := r.URL.Query().Get("fim")

    // if inicio == "" || fim == "" {
    //     inicio = time.Now().AddDate(0, 0, -1).Format("2006-01-02")
    //     fim    = time.Now().Format("2006-01-02")
    // }

    producoes := model.GetProducaoAgrupadaPorPeriodo()

    var labels []string
    var valores []int
    var ciclos  []float64

    for _, p := range producoes {
        label := fmt.Sprintf("%s (ID: %d)", p.Intervalo, p.PostoID)
        labels = append(labels, label)
        valores = append(valores, p.Total)
        if p.TempoCiclo != 0 {
            ciclos = append(ciclos, p.TempoCiclo)
        } else {
            ciclos = append(ciclos, 0)
        }
    }

    data := map[string]interface{}{
        "LabelsGrafico": labels,
        "DadosGrafico":  valores,
        "DadosCiclo":    ciclos,
        "RankingPostos": producoes,
    }

    funcMap := template.FuncMap{
        "json": func(v interface{}) template.JS {
            b, _ := json.Marshal(v)
            return template.JS(b)
        },
    }

    tmpl := template.Must(
        template.New("base.html").Funcs(funcMap).ParseFiles(
            "templates/base.html",
            "templates/relatorioproducao.html",
        ),
    )

    err := tmpl.ExecuteTemplate(w, "base", data)
    if err != nil {
        log.Printf("Erro na renderização: %v", err)
    }
}