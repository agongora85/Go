package main

import (
	"fmt"
	"log"
	"os"

	"github.com/kardianos/service"
)

func main() {

	os.MkdirAll("logs", os.ModePerm)

	logFile, err := os.OpenFile(
		"logs\\monitor.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	fmt.Println("Argumentos recibidos: ", os.Args)

	if err != nil {
		panic(err)
	}

	log.SetOutput(logFile)

	svcConfig := &service.Config{
		Name:        "MonitoreoArchivos",
		DisplayName: "Monitoreo de Archivos",
		Description: "Monitor de PDFs y Word",
	}

	prg := &Program{}

	s, err := service.New(
		prg,
		svcConfig,
	)

	if err != nil {
		log.Fatal(err)
	}

	if len(os.Args) > 1 {

		switch os.Args[1] {

		case "install":
			err = s.Install()

		case "uninstall":
			err = s.Uninstall()

		case "start":
			err = s.Start()

		case "stop":
			err = s.Stop()

		case "validarurl":

			if len(os.Args) < 3 {
				fmt.Println("Uso:")
				fmt.Println("MonitoreoArchivos.exe validarurl https://sitio.com/archivo.pdf")
				return
			}

			url := os.Args[2]

			if existeURL(url) {

				log.Printf(
					"EXISTE: %s",
					url,
				)

				fmt.Println("✅ URL válida")

			} else {

				log.Printf(
					"NO EXISTE: %s",
					url,
				)

				fmt.Println("❌ URL no encontrada")

			}

			return
		default:
			fmt.Printf(
				"Comando no reconocido: %s\n",
				os.Args[1],
			)
		}

		if err != nil {
			log.Fatal(err)
		}

		return
	}

	err = s.Run()

	if err != nil {
		log.Fatal(err)
	}

}
