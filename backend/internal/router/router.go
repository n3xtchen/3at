package router

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	docs "github.com/n3xtchen/gin-3at/docs"    // swagger docs
	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware

	"github.com/n3xtchen/gin-3at/internal/config"
	"github.com/n3xtchen/gin-3at/internal/handler"
	"github.com/n3xtchen/gin-3at/internal/middleware"
)

// ParseTrustedProxies parses a comma-separated list of proxy IPs/CIDRs.
// Defaults to ["127.0.0.1"] when empty.
func ParseTrustedProxies(raw string) []string {
	parts := strings.Split(raw, ",")
	proxies := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			proxies = append(proxies, trimmed)
		}
	}
	if len(proxies) == 0 {
		return []string{"127.0.0.1"}
	}
	return proxies
}

// RouterOptions configures environment-dependent router behavior.
type RouterOptions struct {
	Env            string
	TrustedProxies string
}

func SetupRouter(middlewares []gin.HandlerFunc, userHandler *handler.UserHandler, orderHandler *handler.OrderHandler, categoryHandler *handler.CategoryHandler, productHandler *handler.ProductHandler, cartHandler *handler.CartHandler, favoriteHandler *handler.FavoriteHandler, paymentHandler *handler.PaymentHandler, storeHandlers ...*handler.StoreHandler) *gin.Engine {
	r, err := SetupRouterWithOptions(
		RouterOptions{
			Env:            os.Getenv("APP_ENV"),
			TrustedProxies: os.Getenv("TRUSTED_PROXIES"),
		},
		middlewares,
		userHandler,
		orderHandler,
		categoryHandler,
		productHandler,
		cartHandler,
		favoriteHandler,
		paymentHandler,
		storeHandlers...,
	)
	if err != nil {
		panic(fmt.Errorf("failed to configure trusted proxies: %w", err))
	}
	return r
}

// SetupRouterWithOptions builds the Gin engine with explicit environment and
// trusted-proxy configuration, returning any SetTrustedProxies error.
func SetupRouterWithOptions(opts RouterOptions, middlewares []gin.HandlerFunc, userHandler *handler.UserHandler, orderHandler *handler.OrderHandler, categoryHandler *handler.CategoryHandler, productHandler *handler.ProductHandler, cartHandler *handler.CartHandler, favoriteHandler *handler.FavoriteHandler, paymentHandler *handler.PaymentHandler, storeHandlers ...*handler.StoreHandler) (*gin.Engine, error) {

	router := gin.Default()
	if err := router.SetTrustedProxies(ParseTrustedProxies(opts.TrustedProxies)); err != nil {
		return nil, err
	}

	// session
	// router.Use(sessions.Sessions("session", store))
	router.Use(middlewares...)

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	{
		v1 := router.Group("api/v1")

		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "pong",
			})
		})

		// User
		v1.POST("/users/register", userHandler.RegisterUser)
		v1.POST("/users/login", userHandler.LoginUser)
		v1.POST("/users/logout", userHandler.LogoutUser)
		// Deprecated: kept for compatibility while frontend migrates to POST /api/v1/users/logout.
		v1.GET("/users/logout", userHandler.LogoutUser)
		v1.POST("/users/guest", userHandler.CreateGuest)

		// Categories
		v1.GET("/categories/:id", categoryHandler.GetCategoryByID)
		v1.GET("/categories", categoryHandler.GetAllCategories)
		v1.GET("/category/list", categoryHandler.GetAllCategories)

		// Products
		v1.GET("/products/:id", productHandler.GetProductByID)
		v1.GET("/products", productHandler.GetAllProducts)
		v1.GET("/product/list", productHandler.GetAllProducts)

		// Store Info & Order Quote
		if len(storeHandlers) > 0 && storeHandlers[0] != nil {
			v1.GET("/store/info", storeHandlers[0].GetInfo)
		}
		v1.POST("/orders/quote", orderHandler.Quote)

		// Stripe Webhook (public, verified via Stripe-Signature)
		v1.POST("/webhooks/stripe", paymentHandler.Webhook)

		sessionAuthed := v1.Group("/")
		sessionAuthed.Use(middleware.GuestOrAuthRequired())
		{
			sessionAuthed.GET("/users/me", userHandler.CurrentUser)
			sessionAuthed.POST("/users/guest/upgrade", userHandler.UpgradeGuest)

			// Carts
			sessionAuthed.GET("/carts/list", cartHandler.List)
			sessionAuthed.POST("/carts/create", cartHandler.Add)
			sessionAuthed.POST("/carts/update", cartHandler.Update)
			sessionAuthed.POST("/carts/delete", cartHandler.Delete)
			sessionAuthed.POST("/carts/clear", cartHandler.Clear)

			// Orders
			sessionAuthed.GET("/orders", orderHandler.List)
			sessionAuthed.GET("/orders/:id", orderHandler.Detail)
			sessionAuthed.POST("/orders", orderHandler.Save)

			// Payments
			sessionAuthed.POST("/payments/create-intent", paymentHandler.CreateIntent)
			sessionAuthed.POST("/payments/:id/cancel", paymentHandler.Cancel)
			sessionAuthed.POST("/payments/:id/sync", paymentHandler.Sync)
		}

		authed := v1.Group("/")
		authed.Use(middleware.AuthRequired())
		{
			authed.POST("/user/reset_password", userHandler.ResetPassword)

			// Favorites
			authed.GET("/favorites/list", favoriteHandler.List)
			authed.POST("/favorites/create", favoriteHandler.Add)
			authed.POST("/favorites/delete", favoriteHandler.Delete)
		}
	}

	if !config.IsProduction(opts.Env) {
		docs.SwaggerInfo.BasePath = "/api/v1"
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	return router, nil
}
