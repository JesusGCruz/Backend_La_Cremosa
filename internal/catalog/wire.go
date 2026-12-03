package catalog

import (
	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/platform/database"
)

func Wire(db database.Provider) {
	categoryRep := repository.NewCategory(db)
	createCategoryS := service.NewCreateCategoryUseCase(categoryRep)
	createCategoryH := handler.NewCategory(createCategoryS)

	_ = createCategoryH
}
