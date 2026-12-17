package main

import (
	"flag"
	"log"

	"github.com/gin-gonic/gin"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	"github.com/n3xtchen/gin-3at/internal/dao"
	"github.com/n3xtchen/gin-3at/internal/handler"
	"github.com/n3xtchen/gin-3at/internal/infrastructure/payment"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/pkg"
	"github.com/n3xtchen/gin-3at/internal/router"
	"github.com/n3xtchen/gin-3at/internal/seed"
	"github.com/n3xtchen/gin-3at/internal/service"

	shared "github.com/n3xtchen/gin-3at/internal/infrastructure/shared"
)

// @title           Gin 3at
// @version         1.0
// @description     This is a server for Gin 3at API.
// @termsOfService  http://swagger.io/terms/

// @contact.name   n3xtchen
// @contact.url    http://n3xtchen.github.io/n3xtchen
// @contact.email  echenwen@gmail.com

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	seedFlag := flag.Bool("seed", false, "Seed initial test data when tables are empty (disallowed in production)")
	flag.Parse()

	appConf := conf.InitConfig()
	if err := conf.ValidateConfig(appConf); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	if (*seedFlag || appConf.SeedData) && conf.IsProduction(appConf.Env) {
		log.Fatal("Refusing to seed test data in production environment.")
	}

	// Initialize Database
	mysqlConf := appConf.MySQL
	db := pkg.InitMySQL(mysqlConf.User, mysqlConf.Password, mysqlConf.Host, mysqlConf.Port, mysqlConf.Database)
	if err := m.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	if *seedFlag || appConf.SeedData {
		if err := seed.SeedIfEmpty(db); err != nil {
			log.Fatalf("Failed to seed database: %v", err)
		}
		log.Println("Test data seeding completed.")
	}
	redisConf := appConf.Redis
	cache := pkg.InitCache(redisConf.Host, redisConf.Port, redisConf.Password, redisConf.Database)

	// dao
	userRepository := dao.NewUserDao(db)
	orderRepository := dao.NewOrderDao(db)
	categoryRepository := dao.NewCategoryDao(db)
	productRepository := dao.NewProductDao(db, cache)
	cartRepository := dao.NewCartDao(db)
	favoriteRepository := dao.NewFavoriteDao(db)

	// service
	pricing := service.OrderPricingConfig{
		TaxRate:                 appConf.TaxRate,
		DeliveryFeeCents:        appConf.DeliveryFeeCents,
		MinDeliverySubtotalCent: appConf.MinDeliverySubtotalCents,
		TaxIncludesDeliveryFee:  appConf.TaxIncludesDeliveryFee,
		Env:                     appConf.Env,
	}
	paymentGateway := payment.NewStripeGateway(appConf.Stripe.SecretKey, appConf.Stripe.WebhookSecret)
	userService := service.NewUserService(userRepository)
	orderService := service.NewOrderServiceWithPricing(db, orderRepository, pricing)
	categoryService := service.NewCategoryService(categoryRepository)
	productService := service.NewProductService(productRepository)
	cartService := service.NewCartService(cartRepository, productRepository)
	favoriteService := service.NewFavoriteService(favoriteRepository, productRepository)
	paymentService := service.NewPaymentServiceWithPricing(db, paymentGateway, appConf.Stripe.Currency, pricing)
	storeService := service.NewStoreService(productRepository, service.StoreConfig{
		Name:                     appConf.StoreName,
		ShortName:                appConf.StoreShortName,
		Address:                  appConf.StoreAddress,
		Phone:                    appConf.StorePhone,
		Timezone:                 appConf.StoreTimezone,
		PickupPrepMinMinutes:     appConf.PickupPrepMinMinutes,
		PickupPrepMaxMinutes:     appConf.PickupPrepMaxMinutes,
		DeliveryETAMinMinutes:    appConf.DeliveryETAMinMinutes,
		DeliveryETAMaxMinutes:    appConf.DeliveryETAMaxMinutes,
		DeliveryFeeCents:         appConf.DeliveryFeeCents,
		MinDeliverySubtotalCents: appConf.MinDeliverySubtotalCents,
		TaxRate:                  appConf.TaxRate,
		Env:                      appConf.Env,
	})

	// handler
	userHandler := handler.NewUserHandlerWithEnv(userService, appConf.Env)
	orderHandler := handler.NewOrderHandler(orderService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)
	cartHandler := handler.NewCartHandler(cartService)
	favoriteHandler := handler.NewFavoriteHandler(favoriteService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	storeHandler := handler.NewStoreHandler(storeService)

	// session
	store := shared.NewEncryptedCookieStore(appConf.Secret)
	shared.ConfigureSessionStore(store, shared.BuildSessionOptions(appConf.Env, appConf.SessionMaxAge))
	session := shared.NewCookieSession("session", store)

	// router
	if conf.IsProduction(appConf.Env) {
		gin.SetMode(gin.ReleaseMode)
	}
	r, err := router.SetupRouterWithOptions(
		router.RouterOptions{
			Env:            appConf.Env,
			TrustedProxies: appConf.TrustedProxies,
		},
		session.MiddleWares(),
		userHandler,
		orderHandler,
		categoryHandler,
		productHandler,
		cartHandler,
		favoriteHandler,
		paymentHandler,
		storeHandler,
	)
	if err != nil {
		log.Fatalf("Failed to configure trusted proxies: %v", err)
	}

	if err := r.Run(":" + appConf.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
