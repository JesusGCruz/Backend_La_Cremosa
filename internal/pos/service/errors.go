package service

import "errors"

var (

	ErrInvalidSession = errors.New("sesion Invalida");
	ErrSaleInProgress = errors.New("Ya existe una venta en curso activa asociada a tu sesión")
	
	ErrEmptyVariantCode = errors.New("Ingresa un identificador válido")

	ErrSaleNotModifiable = errors.New("No es posible modificar la venta porque no se encuentra en curso o tiene un pago en proceso")
	ErrVariantNotFound = errors.New("Variante no encontrada")
	ErrVariantInactive = errors.New("La variante no está activa")
	ErrInvalidPrice    = errors.New("La variante no tiene un precio válido. Informe al administrador")
	ErrInsufficientStock = errors.New("No hay existencias suficientes para agregar esta cantidad. Reduce la cantidad solicitada o verifica la disponibilidad en la sucursal")	
	ErrBranchID = errors.New("Verificar la sucursal desde donde se consulta")
	ErrInvalidQuantity = errors.New("Ingrese una cantidad entera mayor que cero")
	ErrItemNotInSale = errors.New("Variante no encontrada en la venta")
	ErrRemoveFailed = errors.New("No fue posible eliminar la variante. Intente nuevamente")
)

const WarningNegativeStock = "Sin existencias suficientes registradas en el sistema. Puedes continuar con la venta; informa al administrador"