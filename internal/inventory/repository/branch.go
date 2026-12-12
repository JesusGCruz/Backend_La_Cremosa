package repository

import (
	"context"
	"log/slog"

	"github.com/JesusGCruz/internal/inventory/model"
	"github.com/JesusGCruz/internal/platform/database"
)

// mensaje de error para la excepcion del caso de uso, se tiene en privado para evitar errores
const msgInternalSaveBranch = "Ocurrió un error interno al guardar la sucursal. Intentelo más tarde"

// Branch define el contrato de persistencia para las sucursales.
type Branch interface {
	Create(ctx context.Context, b model.Branch) error
}

// branch es la implementación concreta respaldada por PostgreSQL
type branch struct {
	db database.Provider
}

// Verficacón en tiempo de copilación de que branch cumpla con la interfaz de Branch
var _ Branch = (*branch)(nil)

// La función de fabrica recibe la interfaz de database.provider y regresa la interfaz Branch
func NewBranch(db database.Provider) Branch {
	return &branch{db: db}

}

// Create inserta una nueva sucursal en la base de datos
func (r *branch) Create(ctx context.Context, b model.Branch) error {
	const q = `INSERT INTO inventory.branches
			(id, name, neighborhood, street, exterior_number, interior_number, zip_code, state, municipality, locality, phone_number,
			email, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		b.ID, b.Name, b.Neighborhood, b.Street, b.ExteriorNumber, b.InteriorNumber, b.ZipCode, b.State, b.Municipality, b.Locality,
		b.PhoneNumber, b.Email, b.IsActive, b.CreatedAt, b.UpdatedAt)

	if err != nil {
		//slog imprime un log estructurado con pares clave: valor
		slog.ErrorContext(ctx, "error al guardar sucursal en base de datos", "branch_id", b.ID, "error", err)

		//No se muestra un error tecnico, se muestra un error propio de errors.go
		return &model.InternalError{Message: msgInternalSaveBranch}
	}

	return nil
}
