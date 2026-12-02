package wire

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func withCatalog(db *pgxpool.Pool) {
	rows, err := db.Query(context.Background(), "SELECT * FROM playing_with_neon")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int32
		var name string
		var value float32
		if err := rows.Scan(&id, &name, &value); err != nil {
			panic(err)
		}
		fmt.Printf("%d | %s | %f\n", id, name, value)
	}
}
