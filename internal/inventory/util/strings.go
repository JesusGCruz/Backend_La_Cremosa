package util

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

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


//Limpia un puntero a texto opcional
func NormalizeOptional(s *string) *string{
	//Si el puntero es nulo, retorna nulo
	if s == nil{
		return nil
	}

	//Si solo contiene espacios, retorna nulo
	cleaned := strings.TrimSpace(*s)
	if cleaned == "" {
		return nil
	}

	return &cleaned
}

//Valida que la longitud de una cadena este entre un minimo y un maximo
func HasLengthBetween(s string, min, max int) bool{
	length := utf8.RuneCountInString(s)


	return length >= min && length <= max

}

//Valida que la longitud de una cadena sea exactamente igual a un valor
func HasExactLength(s string, length int) bool{
	return utf8.RuneCountInString(s) == length

}