package test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/n3xtchen/gin-3at/internal/dao"
	"github.com/n3xtchen/gin-3at/internal/handler"
	"github.com/n3xtchen/gin-3at/internal/infrastructure/payment"
	"github.com/n3xtchen/gin-3at/internal/pkg"
	"github.com/n3xtchen/gin-3at/internal/router"
	"github.com/n3xtchen/gin-3at/internal/seed"
	"github.com/n3xtchen/gin-3at/internal/service"
	"github.com/n3xtchen/gin-3at/internal/testutils"

	shared "github.com/n3xtchen/gin-3at/internal/infrastructure/shared"
)

// DB is the global database client
var (
	db             *gorm.DB
	r              *gin.Engine
	loginCookie    []*http.Cookie
	paymentGateway = &testPaymentGateway{configured: true}
)

type testPaymentGateway struct {
	configured bool
	nextID     int
	canceled   []string
}

func (g *testPaymentGateway) IsConfigured() bool {
	return g.configured
}

func (g *testPaymentGateway) CreatePaymentIntent(_ context.Context, _ int64, _ string, orderID int, _ string) (*service.PaymentIntentResult, error) {
	if !g.configured {
		return nil, service.ErrPaymentNotConfigured
	}
	g.nextID++
	id := "pi_test_" + string(rune('0'+g.nextID)) + "_" + string(rune('0'+(orderID%10)))
	return &service.PaymentIntentResult{
		ID:           id,
		ClientSecret: id + "_secret_test",
	}, nil
}

func (g *testPaymentGateway) CancelPaymentIntent(_ context.Context, paymentIntentID string) error {
	if !g.configured {
		return service.ErrPaymentNotConfigured
	}
	g.canceled = append(g.canceled, paymentIntentID)
	return nil
}

func (g *testPaymentGateway) GetPaymentIntentStatus(_ context.Context, _ string) (string, error) {
	if !g.configured {
		return "", service.ErrPaymentNotConfigured
	}
	return "succeeded", nil
}

func (g *testPaymentGateway) ParseWebhookEvent(payload []byte, signature string) (*service.WebhookEvent, error) {
	if !g.configured {
		return nil, service.ErrPaymentNotConfigured
	}
	if signature != "valid-test-sig" {
		return nil, payment.ErrInvalidWebhookSignature
	}
	var ev service.WebhookEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, payment.ErrInvalidWebhookSignature
	}
	return &ev, nil
}

func loginAndGetCookie(username, password string) []*http.Cookie {
	loginData := map[string]string{
		"username": username,
		"password": password,
	}

	jsonLoginBody, _ := json.Marshal(loginData)
	reqLogin, _ := http.NewRequest("POST", "/api/v1/users/login", bytes.NewBuffer(jsonLoginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	respLogin := httptest.NewRecorder()
	r.ServeHTTP(respLogin, reqLogin)
	return respLogin.Result().Cookies() // Store the login cookie for logout test
}

func setupTestServer() *gin.Engine {

	appConf := testutils.InitTestConfig()

	db = testutils.InitTestDB(&appConf.MySQL)
	redisConf := appConf.Redis
	cache := pkg.InitCache(redisConf.Host, redisConf.Port, redisConf.Password, redisConf.Database)

	// Seed Categories
	testutils.SeedTestDB(db)

	store := cookie.NewStore([]byte(appConf.Secret))
	sessionInitor := shared.NewCookieSession("session", store)

	// dao
	orderRepository := dao.NewOrderDao(db.Debug())
	userRepository := dao.NewUserDao(db.Debug())
	categoryRepository := dao.NewCategoryDao(db.Debug())
	productRepository := dao.NewProductDao(db.Debug(), cache)
	cartRepository := dao.NewCartDao(db.Debug())
	favoriteRepository := dao.NewFavoriteDao(db.Debug())

	// service
	pricing := service.OrderPricingConfig{
		DeliveryFeeCents:        300,
		MinDeliverySubtotalCent: service.DefaultMinDeliverySubtotalCents,
	}
	orderService := service.NewOrderServiceWithPricing(db, orderRepository, pricing)
	userService := service.NewUserService(userRepository)
	categoryService := service.NewCategoryService(categoryRepository)
	productService := service.NewProductService(productRepository)
	cartService := service.NewCartService(cartRepository, productRepository)
	favoriteService := service.NewFavoriteService(favoriteRepository, productRepository)
	paymentService := service.NewPaymentServiceWithPricing(db, paymentGateway, "usd", pricing)
	storeService := service.NewStoreService(productRepository, service.StoreConfig{
		Name:                     "Test Kitchen",
		Address:                  "100 Test Ave, Newark, NJ 07102",
		Phone:                    "(973) 555-0100",
		DeliveryFeeCents:         300,
		MinDeliverySubtotalCents: service.DefaultMinDeliverySubtotalCents,
		TaxRate:                  service.DefaultNJSalesTaxRate,
	})

	// handler
	orderHandler := handler.NewOrderHandler(orderService)
	userHandler := handler.NewUserHandler(userService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)
	cartHandler := handler.NewCartHandler(cartService)
	favoriteHandler := handler.NewFavoriteHandler(favoriteService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	storeHandler := handler.NewStoreHandler(storeService)

	r := router.SetupRouter(sessionInitor.MiddleWares(), userHandler, orderHandler, categoryHandler, productHandler, cartHandler, favoriteHandler, paymentHandler, storeHandler)

	return r
}

func TestMain(m *testing.M) {
	r = setupTestServer()
	user := seed.UserSeed[0] // Use the first user from the seed data for login
	loginCookie = loginAndGetCookie(user.Username, user.Password)
	code := m.Run()
	testutils.TeardownDB(db)
	os.Exit(code)
}
