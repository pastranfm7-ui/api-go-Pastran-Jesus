package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Equipo struct {
	ID        int     `json:"id"`
	Serial    string  `json:"serial"`
	Nombre    string  `json:"nombre"`
	Marca     string  `json:"marca"`
	PrecioUSD float64 `json:"precio_usd"`
}

var equipos = []Equipo{
	{ID: 1, Serial: "SN-001", Nombre: "Laptop", Marca: "Dell", PrecioUSD: 600},
	{ID: 2, Serial: "SN-002", Nombre: "Monitor", Marca: "ASUS", PrecioUSD: 180},
	{ID: 3, Serial: "SN-003", Nombre: "Teclado", Marca: "Logitech", PrecioUSD: 90},
}

func recursos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(equipos)
}

func main() {
	http.HandleFunc("/recursos", recursos)
	fmt.Println("Servidor en http://localhost:8080/recursos")
	http.ListenAndServe(":8080", nil)
}