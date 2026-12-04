package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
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

var proximoID = 4

func responderJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(datos); err != nil {
		http.Error(w, `{"error":"error al codificar JSON"}`, http.StatusInternalServerError)
	}
}

func manejarRecursos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		obtenerEquipos(w)
	case http.MethodPost:
		crearEquipo(w, r)
	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}

func manejarRecursoPorID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID inválido"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		obtenerEquipoPorID(w, id)
	case http.MethodPut:
		actualizarEquipo(w, r, id)
	case http.MethodDelete:
		eliminarEquipo(w, id)
	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}

func obtenerEquipos(w http.ResponseWriter) {
	responderJSON(w, http.StatusOK, equipos)
}

func obtenerEquipoPorID(w http.ResponseWriter, id int) {
	for _, eq := range equipos {
		if eq.ID == id {
			responderJSON(w, http.StatusOK, eq)
			return
		}
	}
	responderJSON(w, http.StatusNotFound, map[string]string{"error": "Equipo no encontrado"})
}

func crearEquipo(w http.ResponseWriter, r *http.Request) {
	var nuevo Equipo
	if err := json.NewDecoder(r.Body).Decode(&nuevo); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON mal formado"})
		return
	}

	nuevo.ID = proximoID
	proximoID++
	equipos = append(equipos, nuevo)
	responderJSON(w, http.StatusCreated, nuevo)
}

func actualizarEquipo(w http.ResponseWriter, r *http.Request, id int) {
	var actualizado Equipo
	if err := json.NewDecoder(r.Body).Decode(&actualizado); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON mal formado"})
		return
	}

	for i := range equipos {
		if equipos[i].ID == id {
			actualizado.ID = id
			equipos[i] = actualizado
			responderJSON(w, http.StatusOK, equipos[i])
			return
		}
	}

	responderJSON(w, http.StatusNotFound, map[string]string{"error": "Equipo no encontrado"})
}

func eliminarEquipo(w http.ResponseWriter, id int) {
	for i, eq := range equipos {
		if eq.ID == id {
			equipos = append(equipos[:i], equipos[i+1:]...)
			responderJSON(w, http.StatusOK, map[string]string{"mensaje": "Equipo eliminado"})
			return
		}
	}

	responderJSON(w, http.StatusNotFound, map[string]string{"error": "Equipo no encontrado"})
}

func main() {
	http.HandleFunc("/recursos", manejarRecursos)
	http.HandleFunc("/recursos/{id}", manejarRecursoPorID)

	fmt.Println("Servidor en http://localhost:8080/recursos")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
