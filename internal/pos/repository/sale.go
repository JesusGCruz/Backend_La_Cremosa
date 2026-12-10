package repository

import (
	"context"
	"errors"

	"github.com/JesusGCruz/internal/pos/model"
)

//error si ya existe alguna venta con el cajero
var ErrSaleExists = errors.New("repository: sale already exists for chashier")

//Sale es el contrato de almacenamiento de la venta en curso
type Sale interface {
	//create guarda la venta solo si el cajero no tiene otra
	//si ya existe otra, devuelve ErrSaleExists
	Create(ctx context.Context, s model.Sale)error
}