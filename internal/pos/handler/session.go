package handler

import (
	"net/http"

	"github.com/JesusGCruz/internal/pos/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Session es lo que POS necesita saber de quien hace la petición.
// No sabe si viene de un token real o de uno falso.
type Session struct{
	CashierID uuid.UUID
	BranchID uuid.UUID
}

// SessionResolver obtiene la sesión de una petición. Hoy hay una implementación
// falsa; cuando exista AUTH, otra que lea y valide el token.
type SessionResolver interface {
	Resolve(c *gin.Context) (Session,error)
}
//sessionKey es privado para que ningun otro paquete pueda acceder a los valores
type sessionKey struct{}

func RequiereSession(resolver SessionResolver) gin.HandlerFunc  {
	return func(c *gin.Context) {
		ses,err:=resolver.Resolve(c)
		if err!=nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "sesion inválida"})
			return 
		}
		c.Set(sessionKey{},ses)
		c.Next()
	}
} 

func SessionFrom(c *gin.Context) (Session, bool)  {
	v,ok:=c.Get(sessionKey{})
	if !ok {
		return Session{},false
	}
	sess,ok := v.(Session)
	return sess,ok
}