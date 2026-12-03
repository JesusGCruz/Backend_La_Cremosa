package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/JesusGCruz/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Verificación en tiempo de compilación de que cumplen las interfaces.
var (
	_ Provider   = (*pgProvider)(nil)
	_ Tx         = (*pgTx)(nil)
	_ UnitOfWork = (*unitOfWork)(nil)
)

// ctxTxKey es la clave privada usada para almacenar y recuperar una Tx activa en context.Context.
type ctxTxKey struct{}

// pgProvider implementa Provider envolviendo un *pgxpool.Pool real.
type pgProvider struct {
	pool *pgxpool.Pool
}

// Open abre el pool de conexiones y devuelve la interfaz Provider (no *pgxpool.Pool).
func Open(ctx context.Context, cfg config.Database) (Provider, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse config: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = int32(cfg.MaxConns)
	}
	if cfg.MinConns > 0 {
		poolCfg.MinConns = int32(cfg.MinConns)
	}
	//Evita que el servidor se quede colgado indefinidamente al arrancar si la base de datos no responde
	connCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	//fuerza a probar la red y las credenciales en ese instante. Si falla cierra el pool para no dejar fugas
	pool, err := pgxpool.NewWithConfig(connCtx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: create pool: %w", err)
	}

	if err := pool.Ping(connCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: ping failed: %w", err)
	}
	//returna el pool real en el struct privado y lo regresa como provider
	return &pgProvider{pool: pool}, nil
}

// GetExecutor inspecciona el contexto buscando una transacción activa;
// si existe la devuelve para que la operación participe en ella, de lo contrario usa el pool.
func (p *pgProvider) GetExecutor(ctx context.Context) Executor {
	if tx, ok := ctx.Value(ctxTxKey{}).(Executor); ok {
		return tx
	}
	return p.pool
}

// BeginTx inicia una nueva transacción en PostgreSQL con las opciones indicadas.
func (p *pgProvider) BeginTx(ctx context.Context, opts pgx.TxOptions) (Tx, error) {
	tx, err := p.pool.BeginTx(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	return &pgTx{Tx: tx}, nil
}

// Begin inicia una nueva transacción en PostgreSQL con las opciones por defecto.
func (p *pgProvider) Begin(ctx context.Context) (Tx, error) {
	return p.BeginTx(ctx, pgx.TxOptions{})
}

// Ping comprueba la conectividad con PostgreSQL usando el pool.
func (p *pgProvider) Ping(ctx context.Context) error {
	return p.pool.Ping(ctx)
}

// Close cierra de forma segura el pool de conexiones si fue inicializado.
func (p *pgProvider) Close() {
	if p.pool != nil {
		p.pool.Close()
	}
}


// pgTx adapta pgx.Tx para satisfacer la interfaz Tx del paquete database.
type pgTx struct{ pgx.Tx }

// Exec ejecuta una sentencia SQL dentro de la transacción.
func (t *pgTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return t.Tx.Exec(ctx, sql, args...)
}

// Query ejecuta una consulta SQL dentro de la transacción y devuelve múltiples filas.
func (t *pgTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return t.Tx.Query(ctx, sql, args...)
}

// QueryRow ejecuta una consulta SQL dentro de la transacción y devuelve una sola fila.
func (t *pgTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return t.Tx.QueryRow(ctx, sql, args...)
}

// Commit confirma la transacción en PostgreSQL.
func (t *pgTx) Commit(ctx context.Context) error { return t.Tx.Commit(ctx) }

// Rollback revierte la transacción en PostgreSQL.
func (t *pgTx) Rollback(ctx context.Context) error { return t.Tx.Rollback(ctx) }


// unitOfWork implementa UnitOfWork usando un Provider para abrir y cerrar transacciones.
type unitOfWork struct {
	client Provider
}

// NewUnitOfWork crea un manejador de transacciones inyectadas por contexto.
func NewUnitOfWork(client Provider) UnitOfWork {
	return &unitOfWork{client: client}
}

// Do inicia una transacción, la inyecta en el contexto y ejecuta fn.
// Si fn falla o devuelve error, revierte la transacción; si tiene éxito, la confirma.
func (u *unitOfWork) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := u.client.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin transaction: %w", err)
	}
	ctx = context.WithValue(ctx, ctxTxKey{}, tx)
	if err := fn(ctx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			slog.Error("postgres: rollback failed", "error", rbErr)
		}
		return err
	}
	return tx.Commit(ctx)
}