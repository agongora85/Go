package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type ResultadoArchivo struct {
	Existe            bool   `json:"existe"`
	Nombre            string `json:"nombre"`
	Ruta              string `json:"ruta"`
	Tamano            int64  `json:"tamano"`
	FechaModificacion string `json:"fecha_modificacion"`
	Mensaje           string `json:"mensaje"`
}

func verificarArchivoHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	ruta := r.URL.Query().Get(
		"ruta",
	)

	if ruta == "" {
		http.Error(
			w,
			"Parámetro ruta requerido",
			http.StatusBadRequest,
		)
		return
	}

	resultado := ResultadoArchivo{
		Ruta: ruta,
	}

	// URL
	if strings.HasPrefix(
		strings.ToLower(ruta),
		"http",
	) {
		if existeURL(ruta) {
			resultado.Existe = true
			resultado.Mensaje =
				"URL válida"
		} else {
			resultado.Existe = false
			resultado.Mensaje =
				"URL no encontrada"
		}

		json.NewEncoder(w).Encode(
			resultado,
		)
		return
	}

	// Archivo físico
	info, err := os.Stat(
		ruta,
	)

	if err != nil {
		resultado.Existe = false
		resultado.Mensaje = "Archivo no encontrado"

		json.NewEncoder(w).Encode(
			resultado,
		)

		return
	}

	resultado.Existe = true
	resultado.Nombre = info.Name()
	resultado.Tamano = info.Size()

	resultado.FechaModificacion =
		info.ModTime().Format(
			"2006-01-02 15:04:05",
		)

	resultado.Mensaje = "OK"

	json.NewEncoder(w).Encode(resultado)

}
