package main

const (
	commandDPD             = "dpd"
	commandSearch          = "search"
	commandNoticia         = "noticia"
	commandDudaLinguistica = "duda-linguistica"
	commandEspanolAlDia    = "espanol-al-dia"

	helpCommandRoot            = "dlexa"
	helpCommandDudaLinguistica = "dlexa duda-linguistica"
	helpCommandEspanolAlDia    = "dlexa espanol-al-dia"

	syntaxRoot            = "dlexa <comando> [argumentos]"
	syntaxDPD             = "dlexa dpd <termino>[#fragmento] [--excerpt <texto>]"
	syntaxDPDSearch       = "dlexa dpd search <termino-de-busqueda>"
	syntaxNoticia         = "dlexa noticia <slug>"
	syntaxDudaLinguistica = "dlexa duda-linguistica <slug>"
	syntaxEspanolAlDia    = "dlexa espanol-al-dia <slug>"
)
