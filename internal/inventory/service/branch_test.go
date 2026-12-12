package service

import (
	"context"
	"errors"
	"testing"

	"github.com/JesusGCruz/internal/inventory/model"
)

// fakeBranchRepo implementa repository.Branch en memoria para probar service sin Neon.
type fakeBranchRepo struct {
	saved model.Branch
	calls int
	err   error
}

func (f *fakeBranchRepo) Create(_ context.Context, b model.Branch) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	f.saved = b
	return nil
}

// validBranchInput devuelve una sucursal válida base para modificar solo un campo por caso.
func validBranchInput() model.Branch {
	interior := "Local 4B"
	return model.Branch{
		Name:           "  Sucursal Centro  ",
		Neighborhood:   "Centro",
		Street:         "Av. Juárez",
		ExteriorNumber: "123-A",
		InteriorNumber: &interior,
		ZipCode:        "73160",
		State:          "Puebla",
		Municipality:   "Huauchinango",
		Locality:       "Huauchinango",
		PhoneNumber:    "7761234567",
		Email:          "centro@lacremosa.com",
	}
}

func TestBranchCreate_SuccessAndNormalization(t *testing.T) {
	spacesOnly := "    "
	repo := &fakeBranchRepo{}
	svc := NewBranch(repo)

	in := validBranchInput()
	in.ID = "id-falso-del-cliente" // service debe ignorarlo
	in.IsActive = false            // service debe forzar true
	in.ExteriorNumber = "  s/n  "  // debe normalizarse a "S/N"
	in.InteriorNumber = &spacesOnly

	created, err := svc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}

	if repo.calls != 1 {
		t.Fatalf("se esperaba 1 llamada al repo, hubo %d", repo.calls)
	}
	if created.ID == "" || created.ID == "id-falso-del-cliente" {
		t.Errorf("se esperaba un UUIDv7 generado, se obtuvo %q", created.ID)
	}
	if !created.IsActive {
		t.Errorf("la sucursal nueva debe quedar activa")
	}
	if created.Name != "Sucursal Centro" {
		t.Errorf("nombre esperado sin espacios extremos, se obtuvo %q", created.Name)
	}
	if created.ExteriorNumber != "S/N" {
		t.Errorf("exterior_number esperado 'S/N', se obtuvo %q", created.ExteriorNumber)
	}
	if created.InteriorNumber != nil {
		t.Errorf("interior_number con solo espacios debe ser nil, se obtuvo %q", *created.InteriorNumber)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Errorf("CreatedAt y UpdatedAt deben asignarse en service")
	}
}

func TestBranchCreate_ValidationErrors(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		mutate    func(*model.Branch)
		wantField string
	}{
		{
			name:      "nombre solo espacios",
			mutate:    func(b *model.Branch) { b.Name = "   " },
			wantField: "name",
		},
		{
			name:      "numero exterior solo diagonales",
			mutate:    func(b *model.Branch) { b.ExteriorNumber = "///" },
			wantField: "exterior_number",
		},
		{
			name:      "numero exterior sin digitos (Sin numero)",
			mutate:    func(b *model.Branch) { b.ExteriorNumber = "Sin numero" },
			wantField: "exterior_number",
		},
		{
			name:      "numero exterior con simbolos repetidos y digito",
			mutate:    func(b *model.Branch) { b.ExteriorNumber = "///12" },
			wantField: "exterior_number",
		},
		{
			name:      "numero interior con S/N rechazado",
			mutate:    func(b *model.Branch) { b.InteriorNumber = strPtr("s/n") },
			wantField: "interior_number",
		},
		{
			name:      "numero interior solo diagonales",
			mutate:    func(b *model.Branch) { b.InteriorNumber = strPtr("///") },
			wantField: "interior_number",
		},
		{
			name:      "codigo postal con 4 digitos",
			mutate:    func(b *model.Branch) { b.ZipCode = "7316" },
			wantField: "zip_code",
		},
		{
			name:      "codigo postal con letra",
			mutate:    func(b *model.Branch) { b.ZipCode = "7316A" },
			wantField: "zip_code",
		},
		{
			name:      "correo con acento (paso 73.a)",
			mutate:    func(b *model.Branch) { b.Email = "juán@lacremosa.com" },
			wantField: "email",
		},
		{
			name:      "correo sin dominio valido (paso 74.a)",
			mutate:    func(b *model.Branch) { b.Email = "centro@lacremosa" },
			wantField: "email",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeBranchRepo{}
			svc := NewBranch(repo)

			in := validBranchInput()
			tc.mutate(&in)

			_, err := svc.Create(context.Background(), in)
			if err == nil {
				t.Fatalf("se esperaba ValidationError en %q, pero pasó", tc.wantField)
			}

			var valErr *model.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("se esperaba *model.ValidationError, se obtuvo %T: %v", err, err)
			}
			if valErr.Field != tc.wantField {
				t.Errorf("campo esperado %q, se obtuvo %q (msg: %q)", tc.wantField, valErr.Field, valErr.Message)
			}
			if repo.calls != 0 {
				t.Errorf("el repo no debió llamarse cuando falla una validación")
			}
		})
	}
}

func TestBranchCreate_RepositoryInternalError(t *testing.T) {
	expectedMsg := "Ocurrió un error interno al guardar la sucursal. Intente nuevamente más tarde"
	repo := &fakeBranchRepo{
		err: &model.InternalError{Message: expectedMsg},
	}
	svc := NewBranch(repo)

	_, err := svc.Create(context.Background(), validBranchInput())
	var internalErr *model.InternalError
	if !errors.As(err, &internalErr) {
		t.Fatalf("se esperaba *model.InternalError, se obtuvo %T: %v", err, err)
	}
	if internalErr.Message != expectedMsg {
		t.Errorf("mensaje esperado %q, se obtuvo %q", expectedMsg, internalErr.Message)
	}
}