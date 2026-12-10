package service

import "errors"

var (

	ErrInvalidSession = errors.New("sesion Invalida");
	ErrSaleInProgress = errors.New("Ya existe una venta en curso activa asociada a tu sesión")
)