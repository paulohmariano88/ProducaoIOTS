package main

import (
	"fmt"
	"html/template" // Use html/template para segurança contra XSS
	"log"
	"net/http"
	"producaoiot/handler"
	"producaoiot/model"
	"producaoiot/service"
)

// IndexHandler renderiza a página inicial com o layout base
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/index.html"))

	err := tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Exibe a página de cadastro
func FabricaHandler(w http.ResponseWriter, r *http.Request) {
	sucesso := r.URL.Query().Get("sucesso") == "true"

	// Agora recebemos a lista completa
	listaDeFabricas := model.GetAllFabricas()

	data := map[string]interface{}{
		"Fabricas":      listaDeFabricas,
		"ExibirSucesso": sucesso,
	}

	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/fabricas.html"))
	tmpl.ExecuteTemplate(w, "base", data)
}

// Exibe a página de cadastro
func FabricaCadastroHandler(w http.ResponseWriter, r *http.Request) {
	sucesso := r.URL.Query().Get("sucesso") == "true"

	// Agora recebemos a lista completa
	listaDeFabricas := model.GetAllFabricas()

	data := map[string]interface{}{
		"Fabricas":      listaDeFabricas,
		"ExibirSucesso": sucesso,
	}

	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/cadastrofabrica.html"))
	tmpl.ExecuteTemplate(w, "base", data)
}

// Processa o envio do formulário
func SalvarFabricaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		nome := r.FormValue("nome")
		// No HTML, checkbox só envia valor se estiver marcado
		status := r.FormValue("status") == "on"

		// Chama a função que você já criou no model!
		response := service.CriarFabrica(nome, status)

		if response > 0 {
			http.Redirect(w, r, "/fabricas?sucesso=true", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/fabricas?sucesso=false", http.StatusSeeOther)
		}
	}
}

func main() {
	// 1. Configura o servidor de arquivos estáticos (CSS, JS do Bootstrap)
	// Isso permite que o navegador acesse /static/css/bootstrap.min.css
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// 2. Define as rotas do sistema
	http.HandleFunc("/", IndexHandler)

	// Adicione as outras rotas conforme for criando os handlers
	http.HandleFunc("/fabricas", FabricaHandler)
	http.HandleFunc("/cadastrofabrica", FabricaCadastroHandler)
	http.HandleFunc("/salvar-fabrica", SalvarFabricaHandler)
	http.HandleFunc("/cadastroposto", handler.CadastroPostoHandler)
	http.HandleFunc("/postos", handler.PostoHandler)
	http.HandleFunc("/postos/salvar", handler.SalvarPostoHandler)
	http.HandleFunc("/api/v1/wise/webhook", handler.WebhookWiseHandler)
	http.HandleFunc("/api/v1/wise/webhookparada", handler.WebhookParadaHandler)
	http.HandleFunc("/relatorios", handler.BuscaProducaoHandler)
	http.HandleFunc("/relatorios/producao/dados", handler.BuscaProducaoHandler)
	http.HandleFunc("/relatorios/parada", handler.RelatorioParadaViewHandler)

	// 3. Inicia o servidor
	port := ":8080"
	fmt.Printf("🚀 Servidor rodando em http://localhost%s\n", port)

	err := http.ListenAndServe("0.0.0.0:8080", nil)
	if err != nil {
		log.Fatal("Erro ao iniciar o servidor: ", err)
	}
}
