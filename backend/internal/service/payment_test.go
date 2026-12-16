package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type fakePaymentStore struct {
	mu             sync.Mutex
	inTx           atomic.Bool
	nextOrderID    int
	orders         map[int]*m.Order
	variantStocks  map[uint]int
	savePIErr      error
	createOrderErr error

	// Hooks for concurrency coordination
	beforeSavePI     func()
	beforeCancelLock func()
}

func newFakePaymentStore(initialStocks map[uint]int) *fakePaymentStore {
	stocks := make(map[uint]int, len(initialStocks))
	for k, v := range initialStocks {
		stocks[k] = v
	}
	return &fakePaymentStore{
		nextOrderID:   1,
		orders:        make(map[int]*m.Order),
		variantStocks: stocks,
	}
}

func (f *fakePaymentStore) CreateOrder(_ context.Context, order *e.Order, _ OrderPricingConfig, _ time.Time) error {
	f.mu.Lock()
	f.inTx.Store(true)
	defer func() {
		f.inTx.Store(false)
		f.mu.Unlock()
	}()

	if f.createOrderErr != nil {
		return f.createOrderErr
	}

	// Deduct limited stock
	var items []m.OrderItem
	var totalCents int64
	for _, item := range order.Items {
		stock, limited := f.variantStocks[uint(item.VariantID)]
		deducted := 0
		if limited {
			if stock < item.Quantity {
				return ErrInsufficientStock
			}
			f.variantStocks[uint(item.VariantID)] = stock - item.Quantity
			deducted = item.Quantity
		}
		items = append(items, m.OrderItem{
			VariantID:        uint(item.VariantID),
			Quantity:         item.Quantity,
			StockDeductedQty: deducted,
		})
		totalCents += int64(item.Quantity) * 1000
	}

	orderID := f.nextOrderID
	f.nextOrderID++
	orderNum := fmt.Sprintf("ORD-%04d", orderID)

	order.ID = orderID
	order.OrderNumber = orderNum
	order.TotalCents = totalCents
	order.Status = e.OrderStatusUnpaid

	om := &m.Order{
		OrderNum: orderNum,
		BuyerID:  uint(order.BuyerID),
		Status:   uint(e.OrderStatusUnpaid),
		Items:    items,
	}
	om.ID = uint(orderID)
	f.orders[orderID] = om
	return nil
}

func (f *fakePaymentStore) SavePaymentIntentID(_ context.Context, orderID int, paymentIntentID string) error {
	if f.beforeSavePI != nil {
		f.beforeSavePI()
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if f.savePIErr != nil {
		return f.savePIErr
	}
	om, ok := f.orders[orderID]
	if !ok {
		return ErrOrderNotFound
	}
	if e.OrderStatus(om.Status) != e.OrderStatusUnpaid {
		return ErrOrderStateInvalid
	}
	pi := paymentIntentID
	om.PaymentIntentID = &pi
	return nil
}

func (f *fakePaymentStore) FindOrderForCancel(_ context.Context, orderID int) (*m.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	om, ok := f.orders[orderID]
	if !ok {
		return nil, ErrOrderNotFound
	}
	cp := *om
	if om.PaymentIntentID != nil {
		pi := *om.PaymentIntentID
		cp.PaymentIntentID = &pi
	}
	return &cp, nil
}

func (f *fakePaymentStore) CancelUnpaidOrder(ctx context.Context, buyerID, orderID int, requireBuyer bool, requireEmptyPI bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if f.beforeCancelLock != nil {
		f.beforeCancelLock()
	}

	f.mu.Lock()
	f.inTx.Store(true)
	defer func() {
		f.inTx.Store(false)
		f.mu.Unlock()
	}()

	om, ok := f.orders[orderID]
	if !ok {
		if !requireBuyer {
			return "", nil
		}
		return "", ErrOrderNotFound
	}
	if requireBuyer && int(om.BuyerID) != buyerID {
		return "", ErrOrderNotFound
	}

	switch e.OrderStatus(om.Status) {
	case e.OrderStatusCancelled:
		return "", nil
	case e.OrderStatusUnpaid:
		if requireEmptyPI && om.PaymentIntentID != nil && *om.PaymentIntentID != "" {
			return *om.PaymentIntentID, errPaymentIntentAttached
		}
		for _, item := range om.Items {
			if item.StockDeductedQty > 0 {
				if cur, ok := f.variantStocks[item.VariantID]; ok {
					f.variantStocks[item.VariantID] = cur + item.StockDeductedQty
				}
			}
		}
		om.Status = uint(e.OrderStatusCancelled)
		now := time.Now()
		om.CanceledAt = &now
		return "", nil
	default:
		if !requireBuyer {
			return "", nil
		}
		return "", ErrOrderStateInvalid
	}
}

func (f *fakePaymentStore) getStock(variantID uint) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.variantStocks[variantID]
}

func (f *fakePaymentStore) getOrder(orderID int) *m.Order {
	f.mu.Lock()
	defer f.mu.Unlock()
	om := f.orders[orderID]
	if om == nil {
		return nil
	}
	cp := *om
	return &cp
}

func (f *fakePaymentStore) setOrderStatus(orderID int, status e.OrderStatus) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if om, ok := f.orders[orderID]; ok {
		om.Status = uint(status)
	}
}

type fakePaymentGateway struct {
	mu               sync.Mutex
	configured       bool
	store            *fakePaymentStore
	createFn         func(ctx context.Context, amountCents int64, currency string, orderID int, orderNumber string) (*PaymentIntentResult, error)
	cancelFn         func(ctx context.Context, paymentIntentID string) error
	createCalls      int
	cancelCalls      []string
	calledInsideDBTx bool
}

func (g *fakePaymentGateway) IsConfigured() bool {
	return g.configured
}

func (g *fakePaymentGateway) CreatePaymentIntent(ctx context.Context, amountCents int64, currency string, orderID int, orderNumber string) (*PaymentIntentResult, error) {
	if g.store != nil && g.store.inTx.Load() {
		g.mu.Lock()
		g.calledInsideDBTx = true
		g.mu.Unlock()
	}
	g.mu.Lock()
	g.createCalls++
	fn := g.createFn
	g.mu.Unlock()

	if fn != nil {
		return fn(ctx, amountCents, currency, orderID, orderNumber)
	}
	return &PaymentIntentResult{
		ID:           fmt.Sprintf("pi_%s", orderNumber),
		ClientSecret: fmt.Sprintf("pi_%s_secret", orderNumber),
	}, nil
}

func (g *fakePaymentGateway) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	if g.store != nil && g.store.inTx.Load() {
		g.mu.Lock()
		g.calledInsideDBTx = true
		g.mu.Unlock()
	}
	g.mu.Lock()
	g.cancelCalls = append(g.cancelCalls, paymentIntentID)
	fn := g.cancelFn
	g.mu.Unlock()

	if fn != nil {
		return fn(ctx, paymentIntentID)
	}
	return nil
}

func (g *fakePaymentGateway) GetPaymentIntentStatus(_ context.Context, _ string) (string, error) {
	return "succeeded", nil
}

func (g *fakePaymentGateway) ParseWebhookEvent(_ []byte, _ string) (*WebhookEvent, error) {
	return nil, nil
}

func newTestPaymentService(store *fakePaymentStore, gw *fakePaymentGateway) *PaymentServiceImp {
	return &PaymentServiceImp{
		store:    store,
		gateway:  gw,
		currency: "usd",
		nowFunc:  time.Now,
	}
}

func TestCreatePaymentIntent_SuccessOutsideDBTx(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	gw := &fakePaymentGateway{configured: true, store: store}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 1,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 3}},
	}

	res, err := svc.CreatePaymentIntent(context.Background(), order)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gw.calledInsideDBTx {
		t.Fatalf("expected gateway.CreatePaymentIntent to be called outside DB transaction")
	}
	if res.OrderID != 1 || res.ClientSecret == "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got := store.getStock(8); got != 7 {
		t.Fatalf("expected stock 7, got %d", got)
	}
	saved := store.getOrder(res.OrderID)
	if saved == nil || saved.PaymentIntentID == nil || *saved.PaymentIntentID != "pi_ORD-0001" {
		t.Fatalf("expected payment_intent_id to be saved, got %+v", saved)
	}
}

func TestCreatePaymentIntent_StripeCreateFailsRestoresStock(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	stripeErr := errors.New("stripe upstream timeout")
	ctx, cancel := context.WithCancel(context.Background())

	gw := &fakePaymentGateway{
		configured: true,
		store:      store,
		createFn: func(_ context.Context, _ int64, _ string, _ int, _ string) (*PaymentIntentResult, error) {
			// 模拟请求上下文在 Stripe 调用超时/取消时已被 cancel，验证补偿事务仍能执行
			cancel()
			return nil, stripeErr
		},
	}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 1,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 4}},
	}

	res, err := svc.CreatePaymentIntent(ctx, order)
	if !errors.Is(err, stripeErr) {
		t.Fatalf("expected stripe error, got res=%+v err=%v", res, err)
	}
	if gw.calledInsideDBTx {
		t.Fatalf("expected gateway.CreatePaymentIntent to be called outside DB transaction")
	}
	if got := store.getStock(8); got != 10 {
		t.Fatalf("expected limited stock to be restored to 10, got %d", got)
	}
	saved := store.getOrder(order.ID)
	if saved == nil || e.OrderStatus(saved.Status) != e.OrderStatusCancelled {
		t.Fatalf("expected order status CANCELLED after compensation, got %+v", saved)
	}
	if len(gw.cancelCalls) != 0 {
		t.Fatalf("expected no CancelPaymentIntent calls when create failed, got %v", gw.cancelCalls)
	}
}

func TestCreatePaymentIntent_SavePaymentIntentIDFailsTriggersCompensation(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	dbErr := errors.New("db write connection lost")
	store.savePIErr = dbErr

	gw := &fakePaymentGateway{configured: true, store: store}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 1,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 2}},
	}

	res, err := svc.CreatePaymentIntent(context.Background(), order)
	if !errors.Is(err, dbErr) {
		t.Fatalf("expected db write error, got res=%+v err=%v", res, err)
	}
	if len(gw.cancelCalls) != 1 || gw.cancelCalls[0] != "pi_ORD-0001" {
		t.Fatalf("expected compensation to cancel orphan PaymentIntent pi_ORD-0001, got %v", gw.cancelCalls)
	}
	if got := store.getStock(8); got != 10 {
		t.Fatalf("expected limited stock to be restored to 10, got %d", got)
	}
	saved := store.getOrder(order.ID)
	if saved == nil || e.OrderStatus(saved.Status) != e.OrderStatusCancelled {
		t.Fatalf("expected order status CANCELLED after compensation, got %+v", saved)
	}
}

func TestCancelOrderPayment_DuplicateAndConcurrentIdempotent(t *testing.T) {
	t.Run("duplicate sequential cancel is idempotent and restores stock once", func(t *testing.T) {
		store := newFakePaymentStore(map[uint]int{8: 10})
		gw := &fakePaymentGateway{configured: true, store: store}
		svc := newTestPaymentService(store, gw)

		order := &e.Order{
			BuyerID: 7,
			Items:   []e.OrderItem{{VariantID: 8, Quantity: 3}},
		}
		res, err := svc.CreatePaymentIntent(context.Background(), order)
		if err != nil {
			t.Fatalf("CreatePaymentIntent failed: %v", err)
		}
		if got := store.getStock(8); got != 7 {
			t.Fatalf("expected stock 7 after create, got %d", got)
		}

		// First cancel
		if err := svc.CancelOrderPayment(context.Background(), 7, res.OrderID); err != nil {
			t.Fatalf("first CancelOrderPayment failed: %v", err)
		}
		if gw.calledInsideDBTx {
			t.Fatalf("expected gateway.CancelPaymentIntent to be called outside DB transaction")
		}
		if got := store.getStock(8); got != 10 {
			t.Fatalf("expected stock 10 after first cancel, got %d", got)
		}

		// Second cancel (already canceled) -> returns nil without calling Stripe or restoring stock again
		if err := svc.CancelOrderPayment(context.Background(), 7, res.OrderID); err != nil {
			t.Fatalf("second CancelOrderPayment failed: %v", err)
		}
		if len(gw.cancelCalls) != 1 {
			t.Fatalf("expected Stripe cancel to be called once, got %d", len(gw.cancelCalls))
		}
		if got := store.getStock(8); got != 10 {
			t.Fatalf("expected stock to remain 10 after duplicate cancel, got %d", got)
		}
	})

	t.Run("concurrent cancels restore stock exactly once", func(t *testing.T) {
		store := newFakePaymentStore(map[uint]int{8: 10})

		// Barrier so both goroutines enter CancelPaymentIntent while order is still UNPAID
		var arrived atomic.Int32
		bothArrived := make(chan struct{})
		gw := &fakePaymentGateway{
			configured: true,
			store:      store,
			cancelFn: func(_ context.Context, _ string) error {
				if arrived.Add(1) == 2 {
					close(bothArrived)
				}
				<-bothArrived
				return nil
			},
		}
		svc := newTestPaymentService(store, gw)

		order := &e.Order{
			BuyerID: 7,
			Items:   []e.OrderItem{{VariantID: 8, Quantity: 5}},
		}
		res, err := svc.CreatePaymentIntent(context.Background(), order)
		if err != nil {
			t.Fatalf("CreatePaymentIntent failed: %v", err)
		}

		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				errs[idx] = svc.CancelOrderPayment(context.Background(), 7, res.OrderID)
			}(i)
		}
		wg.Wait()

		for i, err := range errs {
			if err != nil {
				t.Fatalf("concurrent cancel %d returned error: %v", i, err)
			}
		}
		if gw.calledInsideDBTx {
			t.Fatalf("expected gateway.CancelPaymentIntent to be called outside DB transaction")
		}
		if got := store.getStock(8); got != 10 {
			t.Fatalf("expected stock to be restored exactly once to 10, got %d", got)
		}
		saved := store.getOrder(res.OrderID)
		if saved == nil || e.OrderStatus(saved.Status) != e.OrderStatusCancelled {
			t.Fatalf("expected order status CANCELLED, got %+v", saved)
		}
	})
}

func TestCancelOrderPayment_StateAndOwnershipGuards(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	gw := &fakePaymentGateway{configured: true, store: store}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 7,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 2}},
	}
	res, err := svc.CreatePaymentIntent(context.Background(), order)
	if err != nil {
		t.Fatalf("CreatePaymentIntent failed: %v", err)
	}

	// Wrong buyer returns ErrOrderNotFound
	if err := svc.CancelOrderPayment(context.Background(), 999, res.OrderID); !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("expected ErrOrderNotFound for wrong buyer, got %v", err)
	}

	// Paid order returns ErrOrderStateInvalid without calling Stripe
	store.setOrderStatus(res.OrderID, e.OrderStatusPaid)
	if err := svc.CancelOrderPayment(context.Background(), 7, res.OrderID); !errors.Is(err, ErrOrderStateInvalid) {
		t.Fatalf("expected ErrOrderStateInvalid for paid order, got %v", err)
	}
	if len(gw.cancelCalls) != 0 {
		t.Fatalf("expected no Stripe cancel call for paid order, got %v", gw.cancelCalls)
	}
}

func TestCreatePaymentIntent_ConcurrentCancelAndSavePICompensation(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	ctx, cancel := context.WithCancel(context.Background())

	gw := &fakePaymentGateway{
		configured: true,
		store:      store,
		createFn: func(_ context.Context, _ int64, _ string, _ int, orderNumber string) (*PaymentIntentResult, error) {
			// 模拟在回写 payment_intent_id 前订单已被并发取消且请求 ctx 也被取消
			store.setOrderStatus(1, e.OrderStatusCancelled)
			cancel()
			return &PaymentIntentResult{
				ID:           "pi_" + orderNumber,
				ClientSecret: "pi_" + orderNumber + "_secret",
			}, nil
		},
	}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 7,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 2}},
	}
	_, err := svc.CreatePaymentIntent(ctx, order)
	if !errors.Is(err, ErrOrderStateInvalid) {
		t.Fatalf("expected ErrOrderStateInvalid when order canceled before SavePaymentIntentID, got %v", err)
	}
	if len(gw.cancelCalls) != 1 || gw.cancelCalls[0] != "pi_ORD-0001" {
		t.Fatalf("expected orphan PI pi_ORD-0001 to be canceled despite ctx cancel, got %v", gw.cancelCalls)
	}
}

func TestCancelOrderPayment_GatewayFailureKeepsOrderUnpaidAndStockDeducted(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	stripeErr := errors.New("stripe cancel failed")
	gw := &fakePaymentGateway{
		configured: true,
		store:      store,
		cancelFn: func(_ context.Context, _ string) error {
			return stripeErr
		},
	}
	svc := newTestPaymentService(store, gw)

	order := &e.Order{
		BuyerID: 7,
		Items:   []e.OrderItem{{VariantID: 8, Quantity: 3}},
	}
	res, err := svc.CreatePaymentIntent(context.Background(), order)
	if err != nil {
		t.Fatalf("CreatePaymentIntent failed: %v", err)
	}

	if err := svc.CancelOrderPayment(context.Background(), 7, res.OrderID); !errors.Is(err, stripeErr) {
		t.Fatalf("expected stripe cancel error, got %v", err)
	}
	if got := store.getStock(8); got != 7 {
		t.Fatalf("expected stock to remain 7 when gateway cancel fails, got %d", got)
	}
	saved := store.getOrder(res.OrderID)
	if saved == nil || e.OrderStatus(saved.Status) != e.OrderStatusUnpaid {
		t.Fatalf("expected order to remain UNPAID, got %+v", saved)
	}
}

func TestCancelOrderPayment_HandlesConcurrentlyAttachedPaymentIntent(t *testing.T) {
	store := newFakePaymentStore(map[uint]int{8: 10})
	gw := &fakePaymentGateway{configured: true, store: store}
	svc := newTestPaymentService(store, gw)

	createEntered := make(chan struct{})
	proceedSavePI := make(chan struct{})
	cancelEnteredLock := make(chan struct{})
	var lockHookOnce sync.Once

	gw.createFn = func(_ context.Context, _ int64, _ string, _ int, orderNumber string) (*PaymentIntentResult, error) {
		close(createEntered)
		<-proceedSavePI
		return &PaymentIntentResult{
			ID:           "pi_" + orderNumber,
			ClientSecret: "pi_" + orderNumber + "_secret",
		}, nil
	}
	store.beforeSavePI = func() {
		<-cancelEnteredLock
	}
	store.beforeCancelLock = func() {
		lockHookOnce.Do(func() {
			close(cancelEnteredLock)
			// 等到 CreatePaymentIntent 完成 SavePaymentIntentID 后再继续加锁
			for {
				om := store.getOrder(1)
				if om != nil && om.PaymentIntentID != nil && *om.PaymentIntentID != "" {
					return
				}
				time.Sleep(1 * time.Millisecond)
			}
		})
	}

	var createErr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		order := &e.Order{
			BuyerID: 7,
			Items:   []e.OrderItem{{VariantID: 8, Quantity: 2}},
		}
		_, createErr = svc.CreatePaymentIntent(context.Background(), order)
	}()

	<-createEntered
	// 此时订单已落库且 payment_intent_id 为空；先触发 CancelOrderPayment 使其预检读到空 PI，再放行 Create 写入 PI
	var cancelErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		cancelErr = svc.CancelOrderPayment(context.Background(), 7, 1)
	}()

	<-cancelEnteredLock
	close(proceedSavePI)
	wg.Wait()

	if createErr != nil {
		t.Fatalf("CreatePaymentIntent failed: %v", createErr)
	}
	if cancelErr != nil {
		t.Fatalf("CancelOrderPayment failed: %v", cancelErr)
	}
	if len(gw.cancelCalls) != 1 || gw.cancelCalls[0] != "pi_ORD-0001" {
		t.Fatalf("expected concurrently attached PI pi_ORD-0001 to be canceled, got %v", gw.cancelCalls)
	}
	if got := store.getStock(8); got != 10 {
		t.Fatalf("expected stock to be restored to 10, got %d", got)
	}
	saved := store.getOrder(1)
	if saved == nil || e.OrderStatus(saved.Status) != e.OrderStatusCancelled {
		t.Fatalf("expected order status CANCELLED, got %+v", saved)
	}
}
