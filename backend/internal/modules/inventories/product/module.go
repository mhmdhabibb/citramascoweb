package product

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductModule struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewProductModule(db *gorm.DB) *ProductModule {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)
	return &ProductModule{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *ProductModule) RegisterRoutes(r *gin.RouterGroup) {
	// Product Categories (with Initial) — strictly gated by role permissions (product_categories.*)
	cats := r.Group("/product-categories")
	cats.Use(middlewares.AuthMiddleware())
	cats.GET("", middlewares.PermissionMiddleware("product_categories.view", "product_categories.read"), m.Handler.ListCategories)
	cats.GET("/:id", middlewares.PermissionMiddleware("product_categories.read", "product_categories.view"), m.Handler.GetCategoryById)
	cats.POST("", middlewares.PermissionMiddleware("product_categories.create"), m.Handler.CreateCategory)
	cats.PUT("/:id", middlewares.PermissionMiddleware("product_categories.update"), m.Handler.UpdateCategory)
	cats.PATCH("/:id", middlewares.PermissionMiddleware("product_categories.update"), m.Handler.UpdateCategory)
	cats.DELETE("/:id", middlewares.PermissionMiddleware("product_categories.delete"), m.Handler.DeleteCategory)

	// Product Units (Satuan) — strictly gated by role permissions (product_units.*)
	units := r.Group("/product-units")
	units.Use(middlewares.AuthMiddleware())
	units.GET("", middlewares.PermissionMiddleware("product_units.view", "product_units.read"), m.Handler.ListUnits)
	units.GET("/:id", middlewares.PermissionMiddleware("product_units.read", "product_units.view"), m.Handler.GetUnitById)
	units.POST("", middlewares.PermissionMiddleware("product_units.create"), m.Handler.CreateUnit)
	units.PUT("/:id", middlewares.PermissionMiddleware("product_units.update"), m.Handler.UpdateUnit)
	units.PATCH("/:id", middlewares.PermissionMiddleware("product_units.update"), m.Handler.UpdateUnit)
	units.DELETE("/:id", middlewares.PermissionMiddleware("product_units.delete"), m.Handler.DeleteUnit)

	// Master Products — strictly gated by role permissions (products.*)
	prods := r.Group("/products")
	prods.Use(middlewares.AuthMiddleware())
	prods.GET("", middlewares.PermissionMiddleware("products.view", "products.read"), m.Handler.ListProducts)
	prods.GET("/:id", middlewares.PermissionMiddleware("products.read", "products.view"), m.Handler.GetProductById)
	prods.POST("", middlewares.PermissionMiddleware("products.create"), m.Handler.CreateProduct)
	prods.PUT("/:id", middlewares.PermissionMiddleware("products.update"), m.Handler.UpdateProduct)
	prods.PATCH("/:id", middlewares.PermissionMiddleware("products.update"), m.Handler.UpdateProduct)
	prods.DELETE("/:id", middlewares.PermissionMiddleware("products.delete"), m.Handler.DeleteProduct)
}
