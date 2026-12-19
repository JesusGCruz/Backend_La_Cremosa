package repository

import (
	"context"
	"errors"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/google/uuid"
)

//error si ya existe alguna venta con el cajero
var (
	ErrSaleExists = errors.New("repository: sale already exists for chashier")
	// ErrSaleNotFound: el cajero no tiene ninguna venta guardada.
	ErrSaleNotFound = errors.New("repository: sale not found for cashier")
)

//Sale es el contrato de almacenamiento de la venta en curso
type Sale interface {
	//create guarda la venta solo si el cajero no tiene otra
	//si ya existe otra, devuelve ErrSaleExists
	Create(ctx context.Context, s model.Sale)error
	// Update modifica la venta del cajero de forma atómica. Entrega a fn una copia
	// de la venta; si fn devuelve nil, esa copia queda guardada, y si devuelve un
	// error, no se guarda nada y el error se propaga tal cual.
	//
	// fn corre con la venta bloqueada: debe ser rápida y no llamar a otros módulos.
	// Si el cajero no tiene venta, devuelve ErrSaleNotFound sin llamar a fn.
	Update(ctx context.Context, cashierID uuid.UUID, fn func(*model.Sale)error)(model.Sale, error)

	Get(ctx context.Context,CashierID uuid.UUID)(model.Sale,error)
	// Delete elimina la venta del cajero solo si guard devuelve nil. guard recibe
	// una copia de la venta y corre con el bloqueo tomado, así la comprobación y el
	// borrado son una sola operación. Si guard devuelve un error, no se borra nada
	// y el error se propaga. Si el cajero no tiene venta, devuelve ErrSaleNotFound
	// sin llamar a guard.
	Delete(ctx context.Context,cashierID uuid.UUID,guard func (s model.Sale)error)error

}