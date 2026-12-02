package models

type Sentencia struct {
	IDSentencia string `json:"id_sentencia"`
	NoDocto     string `json:"noDocto"`
	Dependencia string `json:"dependencia"`
	URLArchivo  string `json:"url_archivo"`
}

type RespuestaSentencias struct {
	Status  bool        `json:"status"`
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Data    []Sentencia `json:"data"`
}

type ResultadoValidacion struct {
	IDSentencia string
	NoDocto     string
	Existe      bool
	Nombre      string
	Tamano      int64
	Ruta        string
}
