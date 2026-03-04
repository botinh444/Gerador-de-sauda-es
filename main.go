package main

import (
    "encoding/json"
    "log"
    "math/rand"
    "net/http"
    "time"
)

type Saudacao struct {
    Saudacao string `json:"saudação"`
}

var saudacoes = []Saudacao{
    {Saudacao: "Olá"},
    {Saudacao: "Oi"},
    {Saudacao: "E aí"},
    {Saudacao: "Bom dia"},
    {Saudacao: "Boa tarde"},
    {Saudacao: "Boa noite"},
    {Saudacao: "Saudações"},
    {Saudacao: "Fala"},
    {Saudacao: "Como vai"},
}

func main() {
    // Inicializar gerador aleatório
    rand.Seed(time.Now().UnixNano())

    // Configurar rotas
    http.HandleFunc("/api/saudacoes/aleatorio", saudacaoAleatoriaHandler)
    http.HandleFunc("/api/saudacoes", cadastrarSaudacaoHandler)

    // Middleware CORS
    handler := corsMiddleware(http.DefaultServeMux)

    log.Println("🚀 Servidor de Saudações rodando em http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", handler))
}

func saudacaoAleatoriaHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
        return
    }

    saudacaoAleatoria := saudacoes[rand.Intn(len(saudacoes))]
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(saudacaoAleatoria)
}

func cadastrarSaudacaoHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
        return
    }

    var novaSaudacao Saudacao
    err := json.NewDecoder(r.Body).Decode(&novaSaudacao)
    if err != nil {
        http.Error(w, "Dados inválidos", http.StatusBadRequest)
        return
    }

    saudacoes = append(saudacoes, novaSaudacao)

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "mensagem": "Saudação cadastrada com sucesso!",
        "saudacao": novaSaudacao,
    })
}

func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}