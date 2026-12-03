package main

import (
	"MonitoreoArchivos/config"
	"MonitoreoArchivos/models"
	"MonitoreoArchivos/watcher"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/kardianos/service"
)

type Program struct{}

func (p *Program) Start(s service.Service) error {
	go p.run()
	return nil
}

func (p *Program) Stop(s service.Service) error {
	log.Println("Servicio detenido")
	return nil
}

func (p *Program) run() {
	log.Println("Servicio iniciado")
	go iniciarAPI()
	inicializarMonitoreo()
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
			"Existe: SI | Nombre: %s | Tamaño: %d bytes | Ruta: %s | Modificado: %s",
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

func inicializarMonitoreo() {
	leerArchivosExistentes(
		config.DirectorioMonitoreado,
	)

	fswatcher, err := fsnotify.NewWatcher()

	if err != nil {
		log.Fatal(err)
	}

	defer fswatcher.Close()

	err = fswatcher.Add(
		config.DirectorioMonitoreado,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Printf(
		"Monitoreando carpeta: %s",
		config.DirectorioMonitoreado,
	)

	for {
		select {
		case event, ok := <-fswatcher.Events:
			if !ok {
				return
			}

			watcher.ProcesarEvento(event)
		case err, ok := <-fswatcher.Errors:
			if !ok {
				return
			}

			log.Printf(
				"ERROR: %v",
				err,
			)
		}
	}

}

func validarArchivos(sentencias []models.Sentencia) {
	var total int
	var existentes int
	var noExistentes int

	for _, sentencia := range sentencias {
		total++
		ruta := sentencia.URLArchivo
		info, err := os.Stat(ruta)

		if err != nil {
			if os.IsNotExist(err) {
				noExistentes++
				log.Printf(
					"[NO EXISTE] ID = %s | Documento = %s | Ruta = %s",
					sentencia.IDSentencia,
					sentencia.NoDocto,
					ruta,
				)
			} else {
				log.Printf(
					"[ERROR] %s => %v",
					ruta,
					err,
				)
			}
			continue
		}

		existentes++
		log.Printf(
			"[OK] ID = %s | Documento = %s | Nombre = %s | Tamaño = %d bytes | Modificado = %s",
			sentencia.IDSentencia,
			sentencia.NoDocto,
			info.Name(),
			info.Size(),
			info.ModTime().Format("2006-01-02 15:04:05"),
		)
	}
	log.Println("========== RESUMEN ============")
	log.Printf("Total registros: %d", total)
	log.Printf("Existentes: %d", existentes)
	log.Printf("No existentes: %d", noExistentes)
}

/*func verificarArchivo() {
	var ruta string
	fmt.Print("Ingrese la ruta completa del archivo: ")
	// Para el soporte de rutas largas y con espacios
	reader := bufio.NewReader(os.Stdin)

	ruta, _ = reader.ReadString('\n')
	ruta = strings.TrimSpace(ruta)

	// fmt.Scanln(&ruta)

	// Si es una URL
	if strings.HasPrefix(strings.ToLower(ruta), "http://") || strings.HasPrefix(strings.ToLower(ruta), "https://") {
		if existeURL(ruta) {
			fmt.Println("✅ La URL existe y es accesible")
			log.Printf(
				"Existe: SI | URL: %s",
				ruta,
			)
		} else {
			fmt.Println("❌ La URL no existe o no es accesible")
			log.Printf(
				"Existe: NO | URL: %s",
				ruta,
			)
		}
		return
	}

	// Si es una ruta física
	info, err := os.Stat(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf(
				"Existe: NO | Ruta: %s",
				ruta,
			)
			fmt.Println("❌ El archivo no existe")
			return
		}
		log.Printf(
			"Error consultando %s: %v",
			ruta,
			err,
		)
		return
	}

	fmt.Println("✅ El archivo existe")
	log.Printf(
		"Existe: SI | Nombre: %s | Tamaño: %d bytes | Ruta: %s | Modificado: %s",
		info.Name(),
		info.Size(),
		ruta,
		info.ModTime().Format("2006-01-02 15:04:05"),
	)

	fmt.Printf("Nombre: %s\n", info.Name())
	fmt.Printf("Tamaño: %d bytes\n", info.Size())
	fmt.Printf("Ruta: %s\n", ruta)
	fmt.Printf(
		"Modificado: %s\n",
		info.ModTime().Format("2006-01-02 15:04:05"),
	)
}*/

func existeURL(url string) bool {
	resp, err := http.Head(url)
	if err != nil {
		log.Printf(
			"Error consultando URL %s: %v",
			url,
			err,
		)
		return false
	}

	defer resp.Body.Close()
	log.Printf(
		"URL: %s | StatusCode: %d",
		url,
		resp.StatusCode,
	)
	return resp.StatusCode == http.StatusOK
}

func iniciarAPI() {
	http.HandleFunc(
		"/api/verificar",
		verificarArchivoHandler,
	)

	log.Println(
		"API iniciada en puerto 8080",
	)

	err := http.ListenAndServe(
		":8080",
		nil,
	)

	if err != nil {
		log.Printf(
			"ERROR API: %v",
			err,
		)
	}
}
