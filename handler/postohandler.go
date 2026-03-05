package handler

import (
	"net/http"
	"producaoiot/model"
	"strconv"
	"text/template"
)

// Exibe o formulário de cadastro de postos
func CadastroPostoHandler(w http.ResponseWriter, r *http.Request) {
	// Precisamos das fábricas para preencher o <select>
	fabricas := model.GetAllFabricas()

	data := map[string]interface{}{
		"Fabricas": fabricas,
	}

	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/cadastroposto.html"))
	tmpl.ExecuteTemplate(w, "base", data)
}

// Exibe o formulário de cadastro de postos
func PostoHandler(w http.ResponseWriter, r *http.Request) {
	// Precisamos das fábricas para preencher o <select>
	postos := model.GetAllPostos()

	data := map[string]interface{}{
		"Postos": postos,
	}

	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/postos.html"))
	tmpl.ExecuteTemplate(w, "base", data)
}

// Salva o posto no banco
func SalvarPostoHandler(w http.ResponseWriter, r *http.Request) {
	var posto model.Posto

	if r.Method == http.MethodPost {
		posto.Nome = r.FormValue("nome")
		posto.Status = r.FormValue("status") == "on"
		posto.FabricaID, _ = strconv.Atoi(r.FormValue("fabrica_id"))

		model.InsertPostoTrabalho(posto)

		// Redireciona para o dashboard ou lista de postos
		http.Redirect(w, r, "/?sucesso_posto=true", http.StatusSeeOther)
	}
}
