package main

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ulvinamazow/go-backend-project/internal/auth"
	"github.com/ulvinamazow/go-backend-project/internal/config"
	authhandler "github.com/ulvinamazow/go-backend-project/internal/handler/authHandler"
	categoryhandler "github.com/ulvinamazow/go-backend-project/internal/handler/categoryHandler"
	producthandler "github.com/ulvinamazow/go-backend-project/internal/handler/productHandler"
	userhandler "github.com/ulvinamazow/go-backend-project/internal/handler/userHandler"
	"github.com/ulvinamazow/go-backend-project/internal/middleware"
	categoryrepository "github.com/ulvinamazow/go-backend-project/internal/repository/categoryRepository"
	productrepository "github.com/ulvinamazow/go-backend-project/internal/repository/productRepository"
	refreshtokenrepository "github.com/ulvinamazow/go-backend-project/internal/repository/refreshTokenRepository"
	userrepository "github.com/ulvinamazow/go-backend-project/internal/repository/userRepository"
	authservice "github.com/ulvinamazow/go-backend-project/internal/service/authService"
	categoryservice "github.com/ulvinamazow/go-backend-project/internal/service/categoryService"
	productservice "github.com/ulvinamazow/go-backend-project/internal/service/productService"
	userservice "github.com/ulvinamazow/go-backend-project/internal/service/userService"
)

func main() {
	ctx := context.Background()

	gin.SetMode(gin.ReleaseMode)

	if err := config.LoadEnv(); err != nil {
		panic("environment variables can not load")
	}

	cfg, err := config.Load()
	if err != nil {
		panic("error")
	}

	connPool, err := config.GetConnectionPool(ctx, *cfg)

	if err != nil {
		panic("error")
	}

	r := gin.New()

	r.Use(gin.Logger(), gin.Recovery())

	authCfg := auth.TokenConfig{
		SecretKey:  []byte(os.Getenv("JWT_SECRET_KEY")),
		Issuer:     "ecommerce-api",
		Audience:   "ecommerce-client",
		AccessTTL:  20 * time.Minute,
		RefreshTTL: 14 * 24 * time.Hour,
	}

	userRepository := userrepository.NewPostgresUserRepository(connPool)
	productRepository := productrepository.NewPostgresProductRepository(connPool)
	categoryRepository := categoryrepository.NewPostgresCategoryRepository(connPool)
	refreshRepository := refreshtokenrepository.NewTokenRepository(connPool)

	userService := userservice.NewUserService(userRepository)
	productService := productservice.NewProductService(productRepository)
	categoryService := categoryservice.NewCategoryService(categoryRepository)
	authService := authservice.NewAuthService(userRepository, refreshRepository, authCfg)

	userHandler := userhandler.NewUserHandler(userService, authService)
	productHandler := producthandler.NewProductHandler(productService)
	categoryHandler := categoryhandler.NewCategoryController(categoryService)
	authHandler := authhandler.NewAuthHandler(authService)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.GET("/", productHandler.ListProducts)
	r.GET("/products", productHandler.ListProducts)
	r.GET("/products/:id", productHandler.GetProductByID)
	r.POST("/users", userHandler.CreateUser)
	authGroup := r.Group("/auth")
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refresh", authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)

	protected := r.Group("/api")

	protected.Use(middleware.AuthMiddleware(authCfg))
	protected.POST("/products", productHandler.CreateProduct)
	protected.PUT("/products/:id", productHandler.UpdateProduct)
	protected.DELETE("/products/:id", productHandler.DeleteProduct)
	protected.POST("/logout-all", authHandler.LogoutAll)

	protected.GET("/users/:id", userHandler.GetUserByID)
	protected.PUT("/users/:id", userHandler.UpdateUser)
	protected.DELETE("/users/:id", userHandler.DeleteUser)

	protected.POST("category", categoryHandler.CreateCategory)
	protected.GET("/categories", categoryHandler.ListCategories)
	protected.GET("/category/:id", categoryHandler.GetCategoryByID)
	protected.PUT("/category/:id", categoryHandler.UpdateCategory)
	protected.DELETE("/category/:id", categoryHandler.DeleteCategory)

	r.Run(":8080")

}
