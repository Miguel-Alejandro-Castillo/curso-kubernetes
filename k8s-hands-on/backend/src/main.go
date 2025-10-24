package main

import (
    "encoding/json"
    "net/http"
	"time"
	"os"
	"log"
)

type Response struct {
    Time time.Time `json:"time"`
    Hostname string `json:"hostname"`
}

func ServerHTTP(w http.ResponseWriter, r *http.Request) {
    // Configurar encabezados CORS
    w.Header().Set("Access-Control-Allow-Origin", "*") // Permitir todos los orígenes
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

    // Manejar solicitudes OPTIONS (preflight)
    if r.Method == http.MethodOptions {
        w.WriteHeader(http.StatusOK)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    // Crear una respuesta JSON
    response := Response{Time: time.Now(), Hostname: os.Getenv("HOSTNAME")} 
    json.NewEncoder(w).Encode(response)
}

func main() {
	log.Println("Iniciando el servidor en el puerto 9090...")

    // Registrar el endpoint
    http.HandleFunc("/", ServerHTTP)

	// Iniciar el servidor y manejar errores
	if err := http.ListenAndServe(":9090", nil); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}