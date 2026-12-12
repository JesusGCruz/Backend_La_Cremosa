package util

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos y guiones
	reAlphaNumSpaceDotHyphen = regexp.MustCompile(`^[a-zA-Z0-9'áéíóúÁÉÍÓÚüÜñÑ .-]+$`)

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos, guiones y diagonales
	reAddressNumberChars = regexp.MustCompile(`^[a-zA-Z0-9áéíóúÁÉÍÓÚüÜñÑ /.-]+$`)

	//Busca cadenas que solo contengan letras, espacios, puntos
	reAlphaSpaceDot = regexp.MustCompile(`^[a-zA-ZáéíóúÁÉÍÓÚüÜñÑ .]+$`)

	//Busca cadenas que solo contengan letras, numeros, espacios, puntos
	reAlphaNumSpaceDot = regexp.MustCompile(`^[a-zA-Z0-9áéíóúÁÉÍÓÚüÜñÑ .]+$`)

	//Caracteres permitidos en un correo electronico (sin acentos)
	reEmailAllowedChars = regexp.MustCompile(`^[a-zA-Z0-9._@-]+$`)

	//Formato estandar de correo electronico
	reEmailFormat = regexp.MustCompile(`^[a-zA-Z0-9_-]+(\.[a-zA-Z0-9_-]+)*@([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)
)

// Limpia un puntero a texto opcional
func NormalizeOptional(s *string) *string {
	//Si el puntero es nulo, retorna nulo
	if s == nil {
		return nil
	}

	//Si solo contiene espacios, retorna nulo
	cleaned := strings.TrimSpace(*s)
	if cleaned == "" {
		return nil
	}

	return &cleaned
}

// Valida que la longitud de una cadena este entre un minimo y un maximo
func HasLengthBetween(s string, min, max int) bool {
	length := utf8.RuneCountInString(s)

	return length >= min && length <= max

}

// Valida que la longitud de una cadena sea exactamente igual a un valor
func HasExactLength(s string, length int) bool {
	return utf8.RuneCountInString(s) == length

}

// Valida que la cadena no este vacia y que solo contenga digitos ASCII
func IsOnlyDigits(s string) bool {
	if s == "" {
		return false
	}

	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

// Valida que una cadena solo contenga letras (con acentos e incluyendo la ñ), numeros, espacios, puntos y guiones
func MatchesAlphaNumSpaceDotHyphen(s string) bool {
	return reAlphaNumSpaceDotHyphen.MatchString(s)
}

// Valida que una cadena solo contenga letras (con acentos e incluyendo la ñ), numeros, espacios, puntos, diagonales y guiones
func MatchesAddressNumberChars(s string) bool {
	return reAddressNumberChars.MatchString(s)
}

// Valida que una cadena solo contenga letras (con acentos  e incluyendo la ñ), espacios y puntos
func MatchesAlphaSpaceDot(s string) bool {
	return reAlphaSpaceDot.MatchString(s)
}

// Valida que una cadena solo contenga letras (con acentos e incluyendo la ñ), numeros, espacios y puntos
func MatchesAlphaNumSpaceDot(s string) bool {
	return reAlphaNumSpaceDot.MatchString(s)
}

// Valida que el correo electronico solo contenga caracteres permitidos y que tenga un solo @
func HasAllowedEmailChars(s string) bool {
	if strings.Count(s, "@") > 1 {
		return false
	}

	return reEmailAllowedChars.MatchString(s)

}

// Valida que el correo electronico tenga un formato estandar
func IsValidEmailFormat(s string) bool {
	return reEmailFormat.MatchString(s)
}

// HasDigit valida que la cadena contenga al menos un digito ACII (0-9)
func HasDigit(s string) bool {
	for i := 0; i < len(s); i++ {

		if s[i] >= '0' && s[i] <= '9' {
			return true
		}
	}

	return false
}

// HasAlphanumeric valida que la cadena contenga al menos una letra (incluyendo acentos y ñ) o un digito
func HasAlphanumeric(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// HasCleanAddressSymbols valida quue la cadena no inicie ni termine con simbolos (/, -, .)
// y que no tenga dos symbolos seguidos (ni separados solo por espacios)
func HasCleanAddressSymbols(s string) bool {
	runes := []rune(s)

	if len(runes) == 0 {
		return false
	}

	if isAddressSymbol(runes[0]) || isAddressSymbol(runes[len(runes)-1]) {
		return false
	}

	prevWasSymbol := false
	for _, r := range runes {
		if r == ' ' {
			continue
		}

		if isAddressSymbol(r) {
			if prevWasSymbol {
				return false
			}
			prevWasSymbol = true
		} else {
			prevWasSymbol = false
		}
	}
	return true
}

func isAddressSymbol(r rune) bool {
	return r == '/' || r == '-' || r == '.'
}
