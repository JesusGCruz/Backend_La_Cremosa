package catalog

import (
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/platform/database"
)

func Wire(db database.Provider) {
	categoryRep := repository.NewCategory(db)

	_ = categoryRep
}
