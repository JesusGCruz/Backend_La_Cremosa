package catalog

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/platform/database"
)

func Wire(db database.Provider) {
	rows, err := db.GetExecutor(context.Background()).Query(context.Background(), "SELECT * FROM catalog.categories")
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