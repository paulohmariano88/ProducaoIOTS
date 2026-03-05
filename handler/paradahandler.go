package handler

import (
    "encoding/json"
    "html/template"
    "log"
    "net/http"
    "producaoiot/model"
)

func RelatorioParadaViewHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Lê os dados direto do banco via Model
    paradas, err := model.GetAllParadas() // Ou model.GetParadasDoDia(), se você criou
    if err != nil {
        log.Printf("Erro ao buscar paradas: %v", err)
        paradas = []model.Parada{} // Manda vazio para o gráfico não quebrar se der erro
    }

    // 2. Prepara a variável para injetar no HTML
    data := map[string]interface{}{
        "Paradas": paradas,
    }

    // 3. Prepara as funções do template (para converter struct em JSON)
    funcMap := template.FuncMap{
        "json": func(v interface{}) template.JS {
            b, _ := json.Marshal(v)
            return template.JS(b)
        },
    }

    // 4. Faz o Parse dos arquivos HTML
    tmpl := template.Must(
        template.New("base.html").Funcs(funcMap).ParseFiles(
            "templates/base.html",
            "templates/relatorioparada.html",
        ),
    )

    // 5. Renderiza a página enviando os dados do banco
    err = tmpl.ExecuteTemplate(w, "base", data)
    if err != nil {
        log.Printf("Erro na renderização: %v", err)
        http.Error(w, "Erro interno", http.StatusInternalServerError)
    }
}