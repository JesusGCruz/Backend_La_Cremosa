
package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Executor define las operaciones básicas de consulta y ejecución SQL.
// Es la interfaz compartida entre el pool de conexiones y una transacción activa,
// permitiendo que los repositorios ejecuten queries sin saber si están dentro de una tx.
type Executor interface {
	// Exec ejecuta una sentencia SQL que no devuelve filas (INSERT, UPDATE, DELETE).
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	// Query ejecuta una consulta SQL que devuelve múltiples filas.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	// QueryRow ejecuta una consulta SQL que se espera devuelva como máximo una fila.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Tx representa una transacción activa de base de datos.
// Extiende Executor agregando el control explícito de confirmación o reversión.
type Tx interface {
	Executor
	// Commit confirma todos los cambios realizados dentro de la transacción.
	Commit(ctx context.Context) error
	// Rollback revierte todos los cambios realizados dentro de la transacción.
	Rollback(ctx context.Context) error
}

// Provider es la interfaz principal de conexión a la base de datos que reciben
// los módulos y repositorios en lugar de depender directamente de *pgxpool.Pool.
type Provider interface {
	// GetExecutor devuelve una transacción activa si existe en el contexto,
	// o el pool de conexiones en caso contrario.
	GetExecutor(ctx context.Context) Executor
	// Begin inicia una nueva transacción con las opciones por defecto.
	Begin(ctx context.Context) (Tx, error)
	// BeginTx inicia una nueva transacción con opciones personalizadas (ej. nivel de aislamiento).
	BeginTx(ctx context.Context, opts pgx.TxOptions) (Tx, error)
	// Ping verifica que la conexión con la base de datos siga activa.
	Ping(ctx context.Context) error
	// Close cierra el pool de conexiones y libera sus recursos.
	Close()
}

// UnitOfWork coordina múltiples operaciones de repositorio dentro de una única
// transacción propagada a través del context.Context.
type UnitOfWork interface {
	// Do ejecuta fn dentro de una transacción; hace Commit si fn retorna nil
	// o Rollback automático si fn retorna un error.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}