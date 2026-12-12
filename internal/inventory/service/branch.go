package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/JesusGCruz/internal/inventory/model"
	"github.com/JesusGCruz/internal/inventory/repository"
	"github.com/JesusGCruz/internal/inventory/util"
)

// Branch define el contrato para las operaciones del negocio
type Branch interface {
	Create(ctx context.Context, in model.Branch) (model.Branch, error)
}

// branch es la implementacion privada del servicio de sucursales
type branch struct {
	repo repository.Branch
}

// Verificación en tiempo de compilación de que *branch implementa Branch
var _ Branch = (*branch)(nil)

// NewBranch arma el servicio de sucursales recibiendo la interfaz de repository.Branch
func NewBranch(repo repository.Branch) Branch {
	return &branch{repo: repo}
}

// Create ejecuta el caso de uso CU-INV-001: valida y normaliza los compos de captura, genera el UUIDv7,
// asigna el estado activo, las fechas UTC, y persiste la sucursal en el repositorio
func (s *branch) Create(ctx context.Context, in model.Branch) (model.Branch, error) {
	cleaned, err := validateAndNormalizeBranch(in)

	if err != nil {
		return model.Branch{}, err
	}

	now := time.Now().UTC()
	b := model.Branch{
		ID:             util.NewID(),
		Name:           cleaned.Name,
		Neighborhood:   cleaned.Neighborhood,
		Street:         cleaned.Street,
		ExteriorNumber: cleaned.ExteriorNumber,
		InteriorNumber: cleaned.InteriorNumber,
		ZipCode:        cleaned.ZipCode,
		State:          cleaned.State,
		Municipality:   cleaned.Municipality,
		Locality:       cleaned.Locality,
		PhoneNumber:    cleaned.PhoneNumber,
		Email:          cleaned.Email,
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.Create(ctx, b); err != nil {
		return model.Branch{}, err
	}

	slog.InfoContext(ctx, "sucursal registrada", "branch_id", b.ID)
	return b, nil

}

// validateAndNormalizeBranch aplica las validaciones de cada campo que indica el caso de uso en un orden secuencial
// esta función devuelve los campos ya limpios.
func validateAndNormalizeBranch(in model.Branch) (model.Branch, error) {
	var out model.Branch
	var err error

	out.Name, err = validateRequiredText("name", in.Name, 1, 100, util.MatchesAlphaNumSpaceDotHyphen,
		"El nombre de la sucursal es obligatorio y no puede estar vacio",
		"El nombre de la sucursal debe tener entre 1 y 100 caracteres",
		"El nombre de la sucursal solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), números (0-9), espacios, puntos (.) y guiones (-)")

	if err != nil {
		return model.Branch{}, err
	}

	out.Neighborhood, err = validateRequiredText("neighborhood", in.Neighborhood, 1, 100, util.MatchesAlphaNumSpaceDotHyphen,
		"La colonia es obligatoria y no puede estar vacía",
		"La colonia debe tener entre 1 y 100 caracteres",
		"La colonia solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), números (0-9), espacios, puntos (.) y guiones (-)")

	if err != nil {
		return model.Branch{}, err
	}

	out.Street, err = validateRequiredText("street", in.Street, 1, 100, util.MatchesAlphaNumSpaceDotHyphen,
		"La calle es obligatoria y no puede estar vacía",
		"La calle debe tener entre 1 y 100 caracteres",
		"La calle solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), números (0-9), espacios, puntos (.) y guiones (-)")

	if err != nil {
		return model.Branch{}, err
	}

	out.ExteriorNumber, err = validateExteriorNumber(in.ExteriorNumber)
	if err != nil {
		return model.Branch{}, err
	}

	out.InteriorNumber, err = validateInteriorNumber(in.InteriorNumber)
	if err != nil {
		return model.Branch{}, err
	}

	out.ZipCode, err = validateExactDigits("zip_code", in.ZipCode, 5,
		"El código postal es obligatorio y no puede estar vacío",
		"El código postal debe tener exactamente 5 caracteres numéricos",
		"El código postal solo debe contener caracteres numéricos (0-9)")

	if err != nil {
		return model.Branch{}, err
	}

	out.State, err = validateRequiredText("state", in.State, 1, 100, util.MatchesAlphaSpaceDot,
		"El estado es obligatorio y no puede estar vacío",
		"El estado debe tener entre 1 y 100 caracteres",
		"El estado solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), espacios y puntos (.)")

	if err != nil {
		return model.Branch{}, err
	}

	out.Municipality, err = validateRequiredText("municipality", in.Municipality, 1, 100, util.MatchesAlphaSpaceDot,
		"El municipio es obligatorio y no puede estar vacío",
		"El municipio debe tener entre 1 y 100 caracteres",
		"El municipio solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), espacios y puntos (.)")

	if err != nil {
		return model.Branch{}, err
	}

	out.Locality, err = validateRequiredText("locality", in.Locality, 1, 100, util.MatchesAlphaNumSpaceDot,
		"La localidad es obligatoria y no puede estar vacía",
		"La localidad debe tener entre 1 y 100 caracteres",
		"La localidad solamente puede contener letras (a-z, A-Z, acentos, ñ/Ñ), números (0-9), espacios y puntos (.)")

	if err != nil {
		return model.Branch{}, err
	}

	out.PhoneNumber, err = validateExactDigits("phone_number", in.PhoneNumber, 10,
		"El teléfono es obligatorio y no puede estar vacío",
		"El teléfono debe tener exactamente 10 caracteres numéricos",
		"El teléfono solo debe contener caracteres numéricos (0-9)")

	if err != nil {
		return model.Branch{}, err
	}

	out.Email, err = validateEmail(in.Email)
	if err != nil {
		return model.Branch{}, err
	}

	return out, nil

}

// validateRequiredText limpia los espacios extremos y verifica obligatoriedad, la longitud y los caracteres permitidos usando la funcion
// matchFn de util
func validateRequiredText(field string, raw string, min, max int, matchFn func(string) bool, emptyMsg, lenMsg, charsMsg string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", &model.ValidationError{Field: field, Message: emptyMsg}
	}

	if !util.HasLengthBetween(cleaned, min, max) {
		return "", &model.ValidationError{Field: field, Message: lenMsg}
	}

	if !matchFn(cleaned) {
		return "", &model.ValidationError{Field: field, Message: charsMsg}
	}

	return cleaned, nil
}

// validateExteriorNumber verifica que el campo contenga "S/N" no importa si son mayúsculas o minúsculas, normalizándolo a "S/N"
// o un número exterior valido con al menos un dígito o símbolos bien formados.
func validateExteriorNumber(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", &model.ValidationError{
			Field:   "exterior_number",
			Message: "El número exterior es obligatorio y no puede estar vacío; si la dirección no cuenta con número exterior, escriba S/N",
		}
	}

	if !util.HasLengthBetween(cleaned, 1, 15) {
		return "", &model.ValidationError{
			Field:   "exterior_number",
			Message: "El número exterior debe tener entre 1 y 15 caracteres",
		}
	}

	if strings.EqualFold(cleaned, "S/N") {
		return "S/N", nil
	}

	if !util.MatchesAddressNumberChars(cleaned) {
		return "", &model.ValidationError{
			Field:   "exterior_number",
			Message: "El número exterior solamente puede contener números (0-9), letras (a-z, A-Z, acentos, ñ/Ñ), espacios, barra diagonal (/), puntos (.) y guiones (-)",
		}
	}

	if !util.HasDigit(cleaned) || !util.HasCleanAddressSymbols(cleaned) {
		return "", &model.ValidationError{
			Field:   "exterior_number",
			Message: "El número exterior debe contener al menos un dígito y un formato válido (por ejemplo: 123, 45-A, Km 4.5); si no cuenta con número, escriba S/N",
		}
	}

	return cleaned, nil

}

// validateInteriorNumber aplica para el campo numero interior, si el valor es nulo o solo contiene espacios,
// se normaliza a nil y omite validaciones
func validateInteriorNumber(raw *string) (*string, error) {
	cleaned := util.NormalizeOptional(raw)
	if cleaned == nil {
		return nil, nil
	}

	if !util.HasLengthBetween(*cleaned, 1, 15) {
		return nil, &model.ValidationError{
			Field:   "interior_number",
			Message: "El número interior debe tener entre 1 y 15 caracteres",
		}
	}

	if !util.MatchesAddressNumberChars(*cleaned) {
		return nil, &model.ValidationError{
			Field:   "interior_number",
			Message: "El número interior solamente puede contener números (0-9), letras (a-z, A-Z, acentos, ñ/Ñ), espacios, barra diagonal (/), puntos (.) y guiones (-)",
		}
	}

	if strings.EqualFold(*cleaned, "S/N") {
		return nil, &model.ValidationError{
			Field:   "interior_number",
			Message: "El número interior es opcional; si la dirección no cuenta con número interior, deje el campo vacío en lugar de escribir S/N",
		}
	}

	if !util.HasAlphanumeric(*cleaned) || !util.HasCleanAddressSymbols(*cleaned) {
		return nil, &model.ValidationError{
			Field:   "interior_number",
			Message: "El número interior debe tener un formato válido (por ejemplo: 4B, Depto 2, Local A, PB)",
		}
	}

	return cleaned, nil

}

// validateExactDigits limpia espacios extremos y valida la obligatoriedad, longitud exacta y que todos los caracteres sean
// digitos numericos (0-9)
func validateExactDigits(field, raw string, exactLen int, emptyMsg, lenMsg, digitMsg string) (string, error) {
	cleaned := strings.TrimSpace(raw)

	if cleaned == "" {
		return "", &model.ValidationError{
			Field:   field,
			Message: emptyMsg,
		}
	}

	if !util.HasExactLength(cleaned, exactLen) {
		return "", &model.ValidationError{
			Field:   field,
			Message: lenMsg,
		}
	}

	if !util.IsOnlyDigits(cleaned) {
		return "", &model.ValidationError{
			Field:   field,
			Message: digitMsg,
		}
	}

	return cleaned, nil
}

// validateEmail limpia esapcios extremos y valida la obligatoriedad, la longitud, los caracteres perimitos para el campo
// y el formato estandar para el correo elctronico
func validateEmail(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)

	if cleaned == "" {
		return "", &model.ValidationError{
			Field:   "email",
			Message: "El correo electrónico es obligatorio y no puede estar vacío",
		}
	}

	if !util.HasLengthBetween(cleaned, 1, 100) {
		return "", &model.ValidationError{
			Field:   "email",
			Message: "El correo electrónico debe tener entre 1 y 100 caracteres",
		}
	}

	if !util.HasAllowedEmailChars(cleaned) {
		return "", &model.ValidationError{
			Field:   "email",
			Message: "El correo electrónico solamente puede contener letras sin acento (a-z, A-Z), números (0-9), puntos (.), guiones (-), guiones bajos (_) y un símbolo de arroba (@)",
		}
	}

	if !util.IsValidEmailFormat(cleaned) {
		return "", &model.ValidationError{
			Field:   "email",
			Message: "Ingrese un correo electrónico con el formato correcto, por ejemplo: usuario@dominio.com",
		}
	}

	return cleaned, nil
}
