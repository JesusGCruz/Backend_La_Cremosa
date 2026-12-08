package util

import "regexp"

var (

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos y guiones
	reAlphaNumSpaceDotHyphen = regexp.MustCompile(`^[a-zA-Z0-9áéíóóÁÉÍÓÚüÜñÑ .-]+$`)

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos y guiones
	reAddressNumberChars = regexp.MustCompile(`^[a-zA-Z0-9áéíóóÁÉÍÓÚüÜñÑ /.-]+$`)

	//Busca cadenas que solo contengan letras, espacios, puntos
	reAlphaSpaceDot = regexp.MustCompile(`^[a-zA-ZáéíóóÁÉÍÓÚüÜñÑ  .]+$`)

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos
	reAlphaNumSpaceDot = regexp.MustCompile(`^[a-zA-Z0-9áéíóóÁÉÍÓÚüÜñÑ .]+$`)

	//Caracteres permitidos en un correo electronico (sin acentos)
	reEmailAllowedChars = regexp.MustCompile(`^[a-zA-Z0-9._@-]+$`)

	//Formato estandar de correo electronico
	reEmailFormat = regexp.MustCompile(`^[a-zA-Z0-9_-]+(\.[a-zA-Z0-9_-]+)*@([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

)
