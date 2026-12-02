package main

import (
	"MonitoreoArchivos/config"
	"MonitoreoArchivos/watcher"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

func main() {
	err := os.MkdirAll("logs", os.ModePerm)
	if err != nil {
		log.Fatal(err)
	}

	logFile, err := os.OpenFile(
		config.LogFile,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	if err != nil {
		log.Fatal(err)
	}

	defer logFile.Close()

	log.SetOutput(logFile)

	log.Println("==========================")
	log.Println("Servicio iniciado")
	log.Println("==========================")

	fswatcher, err := fsnotify.NewWatcher()

	if err != nil {
		log.Fatal(err)
	}

	defer fswatcher.Close()

	err = fswatcher.Add(config.DirectorioMonitoreado)

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Monitoreando carpeta: %s\n", config.DirectorioMonitoreado)
	leerArchivosExistentes(config.DirectorioMonitoreado)

	for {
		select {
		case event, ok := <-fswatcher.Events:
			if !ok {
				return
			}
			log.Printf("Evento detectado: %+v\n", event)
			watcher.ProcesarEvento(event)
		case err, ok := <-fswatcher.Errors:
			if !ok {
				return
			}
			log.Printf("ERROR: %v\n", err)
		}
	}
}

func leerArchivosExistentes(ruta string) {
	files, err := os.ReadDir(ruta)

	if err != nil {
		log.Printf("Error leyendo directorio: %v", err)
		return
	}

	var totalArchivos int
	var totalDocumentos int
	var totalPdf int
	var totalDoc int
	var totalDocx int
	var archivosExistentes int
	var archivosNoExistentes int
	var tamanoTotal int64

	log.Println("======= ARCHIVOS EXISTENTES =======")

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		totalArchivos++

		ext := strings.ToLower(
			filepath.Ext(file.Name()),
		)

		switch ext {
		case ".pdf":
			totalPdf++
		case ".doc":
			totalDoc++
		case ".docx":
			totalDocx++
		default:
			continue
		}

		if ext != ".pdf" && ext != ".doc" && ext != ".docx" {
			continue
		}

		totalDocumentos++

		rutaCompleta := filepath.Join(
			ruta,
			file.Name(),
		)

		info, err := os.Stat(rutaCompleta)

		if err != nil {
			if os.IsNotExist(err) {
				archivosNoExistentes++
				log.Printf(
					"Existe: NO | Ruta: %s", rutaCompleta,
				)
			} else {
				log.Printf(
					"Error consultando %s: %v",
					rutaCompleta,
					err,
				)
			}
			continue
		}

		archivosExistentes++
		tamanoTotal += info.Size()

		log.Printf(
			"Existe: SI | Nombre: %s | Tamaño: %d bytes | Ruta: %s",
			info.Name(),
			info.Size(),
			rutaCompleta,
			info.ModTime(),
		)
	}
	log.Println("========== RESUMEN ==========")
	log.Printf("Total de archivos encontrados: %d", totalArchivos)
	log.Printf("Total PDF/DOC/DOCX: %d", totalDocumentos)
	log.Printf("Total PDF: %d", totalPdf)
	log.Printf("Total DOC: %d", totalDoc)
	log.Printf("Total DOCX: %d", totalDocx)
	log.Printf("Archivos existentes: %d", archivosExistentes)
	log.Printf("Archvios no existentes: %d", archivosNoExistentes)
	log.Printf("Tamaño total: %d bytes", tamanoTotal)
	log.Println("======== FIN LISTADO ========")
}
