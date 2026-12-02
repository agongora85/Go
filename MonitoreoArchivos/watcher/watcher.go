package watcher

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

func EsDocumentoValido(nombre string) bool {
	extension := strings.ToLower(filepath.Ext(nombre))

	switch extension {
	case ".pdf", ".doc", ".docx":
		return true
	default:
		return false
	}
}

func ProcesarEvento(event fsnotify.Event) {
	log.Printf("Procesando evento: %s\n", event.Name)
	if !EsDocumentoValido(event.Name) {
		log.Printf("Archivo ignorado: %s\n", event.Name)
		return
	}

	switch {
	case event.Op&fsnotify.Create == fsnotify.Create:
		log.Printf("[CREADO] %s\n", event.Name)

	case event.Op&fsnotify.Write == fsnotify.Write:
		log.Printf("[MODIFICADO] %s\n", event.Name)

	case event.Op&fsnotify.Remove == fsnotify.Remove:
		log.Printf("[ELIMINADO] %s\n", event.Name)

	case event.Op&fsnotify.Rename == fsnotify.Rename:
		log.Printf("[RENOMBRADO] %s\n", event.Name)

	case event.Op&fsnotify.Chmod == fsnotify.Chmod:
		log.Printf("[PERMISOS] %s\n", event.Name)
	}
}

func ExisteArchivo(ruta string) bool {
	info, err := os.Stat(ruta)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
