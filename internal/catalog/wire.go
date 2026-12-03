package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/JesusGCruz/internal/platform/database"
)

func Wire(db database.Provider) {
	rows, err := db.GetExecutor(context.Background()).Query(context.Background(), "SELECT * FROM catalog.categories")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id string
			name string
			is_active bool
			created_at time.Time
			created_by string
			updated_at time.Time
			updated_by string
		)
		if err := rows.Scan(&id, &name, &is_active, &created_at, &created_by, &updated_at, &updated_by); err != nil {
			panic(err)
		}
		fmt.Printf("%v\n%v\n%v\n%v\n%v\n%v\n%v\n", id, name, is_active, created_at, created_by, updated_at, updated_by)
	}
}