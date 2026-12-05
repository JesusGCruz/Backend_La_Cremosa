package service

import "errors"

var (

	ErrInvalidSession = errors.New("sesion Invalida");
	ErrSaleInProgress = errors.New("ya tienes una venta en curso o cancelala antes de iniciar otra")
)