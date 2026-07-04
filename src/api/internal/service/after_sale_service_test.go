package service

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/cardhash"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type afterSaleTestEnv struct {
	db               *gorm.DB
	svc              *AfterSaleService
	cfg              *config.Config
	afterRepo        repository.AfterSaleRepository
	orderRepo        repository.OrderRepository
	cardRepo         repository.CardSecretRepository
	eventRepo        repository.StockEventRepository
	notificationRepo repository.InAppNotificationRepository
	supplierRepo     repository.SupplierRepository
}

func setupAfterSaleServiceTest(t *testing.T, enabled bool) afterSaleTestEnv {
	t.Helper()
	dsn := fmt.Sprintf("file:after_sale_service_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Admin{},
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.ProductSKU{},
		&models.Supplier{},
		&models.SupplierProductPermission{},
		&models.Order{},
		&models.OrderItem{},
		&models.Fulfillment{},
		&models.CardSecret{},
		&models.CardSecretBatch{},
		&models.StockEvent{},
		&models.SupplierDailyReset{},
		&models.AfterSaleTicket{},
		&models.AfterSaleMessage{},
		&models.AfterSaleStatusHistory{},
		&models.AfterSaleAttachment{},
		&models.InAppNotification{},
	); err != nil {
		t.Fatalf("auto migrate after-sale tables: %v", err)
	}
	category := models.Category{
		Slug:     "after-sale-category",
		NameJSON: models.JSON{"zh-CN": "after sale"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	for i := 0; i < 2; i++ {
		admin := models.Admin{
			Username:     fmt.Sprintf("after_sale_admin_%d", i+1),
			PasswordHash: "hash",
			IsSuper:      i == 0,
		}
		if err := db.Create(&admin).Error; err != nil {
			t.Fatalf("seed admin: %v", err)
		}
	}

	cfg := &config.Config{
		Features: config.FeatureConfig{
			AfterSaleEnabled: enabled,
		},
	}
	afterRepo := repository.NewAfterSaleRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	cardRepo := repository.NewCardSecretRepository(db)
	eventRepo := repository.NewStockEventRepository(db)
	notificationRepo := repository.NewInAppNotificationRepository(db)
	adminRepo := repository.NewAdminRepository(db)
	supplierRepo := repository.NewSupplierRepository(db)
	return afterSaleTestEnv{
		db:               db,
		svc:              NewAfterSaleService(cfg, afterRepo, orderRepo, cardRepo, eventRepo, notificationRepo, adminRepo, supplierRepo),
		cfg:              cfg,
		afterRepo:        afterRepo,
		orderRepo:        orderRepo,
		cardRepo:         cardRepo,
		eventRepo:        eventRepo,
		notificationRepo: notificationRepo,
		supplierRepo:     supplierRepo,
	}
}

func TestAfterSaleCreateUserTicketMatchesSoldCardAndNotifies(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-create-user")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_create_user", models.SupplierStatusActive)
	grantAfterSalePermission(t, env.supplierRepo, supplier.ID, product.ID)
	user := seedAfterSaleUser(t, env.db, "after-sale-user@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-USER-001", user.ID, "", "", product.ID, sku.ID)
	card := seedAfterSaleSoldCard(t, env.db, &supplier.ID, order.ID, product.ID, sku.ID, "ticket-user-card")

	ticket, err := env.svc.CreateTicket(AfterSaleCreateInput{
		UserID:            user.ID,
		OrderNo:           order.OrderNo,
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		CardSecret:        " ticket-user-card ",
		ContactEmail:      "after-sale-user@example.com",
		Reason:            "invalid_card",
		Description:       "card cannot be used",
		DesiredResolution: "replace",
		RequestID:         "req-create-user",
	})
	if err != nil {
		t.Fatalf("create user after-sale ticket: %v", err)
	}
	if ticket.SupplierID == nil || *ticket.SupplierID != supplier.ID {
		t.Fatalf("supplier was not matched from sold card")
	}
	if ticket.Status != models.AfterSaleStatusWaitingSupplier {
		t.Fatalf("status = %q, want waiting_supplier", ticket.Status)
	}
	if ticket.CardSecretID == nil || *ticket.CardSecretID != card.ID {
		t.Fatalf("card secret id was not linked")
	}
	if ticket.CardHash == "" || ticket.CardHash == card.Secret {
		t.Fatalf("card hash was not stored safely")
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientAdmin, 0, AfterSaleNotificationCreated); count != 2 {
		t.Fatalf("admin notifications = %d, want 2", count)
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientSupplier, supplier.ID, AfterSaleNotificationCreated); count != 1 {
		t.Fatalf("supplier notifications = %d, want 1", count)
	}
	if messages := listAfterSaleMessages(t, env, ticket.ID, nil); len(messages) != 1 || messages[0].MessageType != models.AfterSaleMessageTypeUser {
		t.Fatalf("initial message not written correctly")
	}
	if histories := listAfterSaleHistories(t, env, ticket.ID); len(histories) != 1 || histories[0].ToStatus != models.AfterSaleStatusWaitingSupplier {
		t.Fatalf("initial status history not written correctly")
	}
	refreshed := getAfterSaleCard(t, env, card.ID)
	if refreshed.AfterSaleStatus != models.CardSecretAfterSaleStatusReported {
		t.Fatalf("card after-sale status = %q, want reported", refreshed.AfterSaleStatus)
	}
}

func TestAfterSaleCreateTicketDoesNotDeadlockWithSingleSQLiteConnection(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	sqlDB, err := env.db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-single-conn")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_single_conn", models.SupplierStatusActive)
	grantAfterSalePermission(t, env.supplierRepo, supplier.ID, product.ID)
	user := seedAfterSaleUser(t, env.db, "after-sale-single-conn@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-SINGLE-CONN-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, &supplier.ID, order.ID, product.ID, sku.ID, "ticket-single-conn-card")

	done := make(chan error, 1)
	go func() {
		ticket, err := env.svc.CreateTicket(AfterSaleCreateInput{
			UserID:            user.ID,
			OrderNo:           order.OrderNo,
			ProductID:         product.ID,
			SKUID:             sku.ID,
			OrderItemID:       item.ID,
			CardSecret:        "ticket-single-conn-card",
			ContactEmail:      "after-sale-single-conn@example.com",
			Reason:            "invalid_card",
			Description:       "single connection regression",
			DesiredResolution: "replace",
		})
		if err == nil && (ticket == nil || ticket.ID == 0) {
			err = fmt.Errorf("ticket was not created")
		}
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("create ticket with single sqlite connection: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("create ticket deadlocked with single sqlite connection")
	}

	if count := countAfterSaleNotifications(t, env, afterSaleRecipientAdmin, 0, AfterSaleNotificationCreated); count != 2 {
		t.Fatalf("admin notifications = %d, want 2", count)
	}
}

func TestAfterSaleCreateGuestTicketAndAccessControl(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-create-guest")
	order, item := seedAfterSaleOrder(t, env.db, "AS-GUEST-001", 0, "guest@example.com", "guest-pass", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-guest-card")

	ticket, err := env.svc.CreateTicket(AfterSaleCreateInput{
		OrderNo:           order.OrderNo,
		GuestEmail:        "guest@example.com",
		GuestPassword:     "guest-pass",
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		CardSecret:        "ticket-guest-card",
		ContactEmail:      "guest@example.com",
		Reason:            "cannot_login",
		Description:       "guest ticket details",
		DesiredResolution: "replace",
	})
	if err != nil {
		t.Fatalf("create guest after-sale ticket: %v", err)
	}
	if ticket.ReporterType != AfterSaleActorGuest || ticket.UserID != nil {
		t.Fatalf("guest reporter fields not set correctly")
	}
	if _, err := env.svc.GetTicketForGuest(ticket.TicketNo, order.OrderNo, "guest@example.com", "guest-pass"); err != nil {
		t.Fatalf("guest should access own ticket: %v", err)
	}
	if _, err := env.svc.GetTicketForGuest(ticket.TicketNo, order.OrderNo, "guest@example.com", "wrong-pass"); !errors.Is(err, ErrAfterSaleNotFound) {
		t.Fatalf("wrong guest password err = %v, want ErrAfterSaleNotFound", err)
	}
	if _, err := env.svc.GetTicketForUser(ticket.TicketNo, 99); !errors.Is(err, ErrAfterSaleNotFound) {
		t.Fatalf("registered user access to guest ticket err = %v, want ErrAfterSaleNotFound", err)
	}
}

func TestAfterSaleCreateRejectsWrongCardAndDuplicateOpenTicket(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-duplicate")
	user := seedAfterSaleUser(t, env.db, "after-sale-duplicate@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-DUP-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-duplicate-card")

	baseInput := AfterSaleCreateInput{
		UserID:            user.ID,
		OrderNo:           order.OrderNo,
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		ContactEmail:      "after-sale-duplicate@example.com",
		Reason:            "invalid_card",
		Description:       "duplicate guard",
		DesiredResolution: "replace",
	}
	wrongInput := baseInput
	wrongInput.CardSecret = "wrong-card"
	if _, err := env.svc.CreateTicket(wrongInput); !errors.Is(err, ErrAfterSaleCardMismatch) {
		t.Fatalf("wrong card err = %v, want ErrAfterSaleCardMismatch", err)
	}

	baseInput.CardSecret = "ticket-duplicate-card"
	if _, err := env.svc.CreateTicket(baseInput); err != nil {
		t.Fatalf("create first ticket: %v", err)
	}
	if _, err := env.svc.CreateTicket(baseInput); !errors.Is(err, ErrAfterSaleDuplicateOpen) {
		t.Fatalf("duplicate ticket err = %v, want ErrAfterSaleDuplicateOpen", err)
	}
}

func TestAfterSaleAdminListReplyAssignAndStatus(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-admin")
	user := seedAfterSaleUser(t, env.db, "after-sale-admin@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-ADMIN-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-admin-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-admin-card")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_admin_supplier", models.SupplierStatusActive)
	grantAfterSalePermission(t, env.supplierRepo, supplier.ID, product.ID)

	items, total, err := env.svc.ListForAdmin(AfterSaleListInput{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list admin after-sale tickets: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != ticket.ID {
		t.Fatalf("admin list total=%d items=%d, want ticket", total, len(items))
	}
	message, err := env.svc.AddAdminMessage(AfterSaleMessageInput{
		TicketID:   ticket.ID,
		ActorID:    1,
		Content:    "admin public reply",
		Visibility: models.AfterSaleVisibilityPublic,
	})
	if err != nil {
		t.Fatalf("admin add public message: %v", err)
	}
	if message.MessageType != models.AfterSaleMessageTypeAdmin || message.Visibility != models.AfterSaleVisibilityPublic {
		t.Fatalf("admin message fields not set correctly")
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientUser, user.ID, AfterSaleNotificationAdminReply); count != 1 {
		t.Fatalf("user reply notifications = %d, want 1", count)
	}

	assigned, err := env.svc.AssignSupplier(AfterSaleAssignSupplierInput{
		TicketID:   ticket.ID,
		SupplierID: supplier.ID,
		AdminID:    1,
		Remark:     "assign for handling",
	})
	if err != nil {
		t.Fatalf("assign supplier: %v", err)
	}
	if assigned.SupplierID == nil || *assigned.SupplierID != supplier.ID || assigned.Status != models.AfterSaleStatusWaitingSupplier {
		t.Fatalf("assignment not applied")
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientSupplier, supplier.ID, AfterSaleNotificationAssignedSupplier); count != 1 {
		t.Fatalf("supplier assignment notifications = %d, want 1", count)
	}

	updated, err := env.svc.UpdateStatus(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Status:    models.AfterSaleStatusProcessing,
		Remark:    "processing",
	})
	if err != nil {
		t.Fatalf("update ticket status: %v", err)
	}
	if updated.Status != models.AfterSaleStatusProcessing {
		t.Fatalf("status = %q, want processing", updated.Status)
	}
	if histories := listAfterSaleHistories(t, env, ticket.ID); len(histories) < 3 {
		t.Fatalf("status histories = %d, want at least 3", len(histories))
	}
}

func TestAfterSaleAssignSupplierRequiresHandlePermission(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-assign-permission")
	user := seedAfterSaleUser(t, env.db, "after-sale-assign-permission@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-ASSIGN-PERM-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-assign-permission-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-assign-permission-card")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_assign_no_permission", models.SupplierStatusActive)

	if _, err := env.svc.AssignSupplier(AfterSaleAssignSupplierInput{
		TicketID:   ticket.ID,
		SupplierID: supplier.ID,
		AdminID:    1,
	}); !errors.Is(err, ErrSupplierPermissionDenied) {
		t.Fatalf("assign without permission err = %v, want ErrSupplierPermissionDenied", err)
	}
}

func TestAfterSaleSupplierIsolationAndReplies(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-supplier")
	supplierA := seedAfterSaleSupplier(t, env.db, "after_sale_supplier_a", models.SupplierStatusActive)
	supplierB := seedAfterSaleSupplier(t, env.db, "after_sale_supplier_b", models.SupplierStatusActive)
	grantAfterSalePermission(t, env.supplierRepo, supplierA.ID, product.ID)
	grantAfterSalePermission(t, env.supplierRepo, supplierB.ID, product.ID)
	user := seedAfterSaleUser(t, env.db, "after-sale-supplier@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-SUPPLIER-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, &supplierA.ID, order.ID, product.ID, sku.ID, "ticket-supplier-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-supplier-card")

	items, total, err := env.svc.ListForSupplier(AfterSaleListInput{SupplierID: supplierA.ID, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list supplier A tickets: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != ticket.ID {
		t.Fatalf("supplier A list total=%d items=%d, want own ticket", total, len(items))
	}
	items, total, err = env.svc.ListForSupplier(AfterSaleListInput{SupplierID: supplierB.ID, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list supplier B tickets: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("supplier B saw another supplier ticket")
	}
	detail, err := env.svc.GetTicketForSupplier(ticket.ID, supplierA.ID)
	if err != nil {
		t.Fatalf("supplier A detail: %v", err)
	}
	if detail.Card == nil || detail.Card.ID == 0 {
		t.Fatalf("supplier detail did not include linked problem card metadata")
	}
	if !detail.CanHandle || detail.HandleDisabledReason != "" {
		t.Fatalf("supplier A handle state = %v reason=%q, want can handle", detail.CanHandle, detail.HandleDisabledReason)
	}
	if _, err := env.svc.GetTicketForSupplier(ticket.ID, supplierB.ID); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("supplier B detail err = %v, want ErrAfterSaleForbidden", err)
	}
	if _, err := env.svc.AddSupplierMessage(AfterSaleMessageInput{
		TicketID: ticket.ID,
		ActorID:  supplierA.ID,
		Content:  "supplier reply",
	}); err != nil {
		t.Fatalf("supplier add message: %v", err)
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientAdmin, 0, AfterSaleNotificationSupplierReply); count != 2 {
		t.Fatalf("admin supplier-reply notifications = %d, want 2", count)
	}
	updated, err := env.svc.SupplierMarkResolved(AfterSaleMessageInput{
		TicketID: ticket.ID,
		ActorID:  supplierA.ID,
		Content:  "resolved by supplier",
	})
	if err != nil {
		t.Fatalf("supplier mark resolved: %v", err)
	}
	if updated.Status != models.AfterSaleStatusSupplierResolved {
		t.Fatalf("status = %q, want supplier_resolved", updated.Status)
	}
	if _, err := env.svc.AddSupplierMessage(AfterSaleMessageInput{TicketID: ticket.ID, ActorID: supplierB.ID, Content: "no access"}); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("supplier B message err = %v, want ErrAfterSaleForbidden", err)
	}
}

func TestAfterSaleSupplierMarkResolvedDoesNotDeadlockWithSingleSQLiteConnection(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	sqlDB, err := env.db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-resolve-single-conn")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_resolve_single_conn", models.SupplierStatusActive)
	grantAfterSalePermission(t, env.supplierRepo, supplier.ID, product.ID)
	user := seedAfterSaleUser(t, env.db, "after-sale-resolve-single-conn@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-RESOLVE-SINGLE-CONN-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, &supplier.ID, order.ID, product.ID, sku.ID, "ticket-resolve-single-conn-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-resolve-single-conn-card")

	done := make(chan error, 1)
	go func() {
		updated, err := env.svc.SupplierMarkResolved(AfterSaleMessageInput{
			TicketID: ticket.ID,
			ActorID:  supplier.ID,
			Content:  "resolved with single sqlite connection",
		})
		if err == nil && (updated == nil || updated.Status != models.AfterSaleStatusSupplierResolved) {
			err = fmt.Errorf("ticket was not marked supplier_resolved")
		}
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("supplier mark resolved with single sqlite connection: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("supplier mark resolved deadlocked with single sqlite connection")
	}

	if count := countAfterSaleNotifications(t, env, afterSaleRecipientAdmin, 0, AfterSaleNotificationSupplierResolved); count != 2 {
		t.Fatalf("admin supplier-resolved notifications = %d, want 2", count)
	}
}

func TestAfterSaleSupplierCanViewOwnCardTicketWithoutHandlePermission(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-own-card-view")
	supplierA := seedAfterSaleSupplier(t, env.db, "after_sale_own_card_a", models.SupplierStatusActive)
	supplierB := seedAfterSaleSupplier(t, env.db, "after_sale_own_card_b", models.SupplierStatusActive)
	user := seedAfterSaleUser(t, env.db, "after-sale-own-card@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-OWN-CARD-001", user.ID, "", "", product.ID, sku.ID)
	card := seedAfterSaleSoldCard(t, env.db, &supplierA.ID, order.ID, product.ID, sku.ID, "ticket-own-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-own-card")

	if ticket.SupplierID != nil {
		t.Fatalf("ticket should not be assigned without can_handle_after_sale permission")
	}
	detail, err := env.svc.GetTicketForSupplier(ticket.ID, supplierA.ID)
	if err != nil {
		t.Fatalf("own-card supplier detail: %v", err)
	}
	if detail.Card == nil || detail.Card.ID != card.ID {
		t.Fatalf("detail card id = %#v, want %d", detail.Card, card.ID)
	}
	if detail.CanHandle || detail.HandleDisabledReason != "not_assigned" {
		t.Fatalf("handle state = %v reason=%q, want not assigned", detail.CanHandle, detail.HandleDisabledReason)
	}
	if _, err := env.svc.AddSupplierMessage(AfterSaleMessageInput{
		TicketID: ticket.ID,
		ActorID:  supplierA.ID,
		Content:  "should not handle",
	}); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("own-card supplier message err = %v, want ErrAfterSaleForbidden", err)
	}
	if _, err := env.svc.GetTicketForSupplier(ticket.ID, supplierB.ID); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("other supplier detail err = %v, want ErrAfterSaleForbidden", err)
	}
}

func TestAfterSaleMarkProblemCardWritesEventsAndMessage(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-problem")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_problem", models.SupplierStatusActive)
	user := seedAfterSaleUser(t, env.db, "after-sale-problem@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-PROBLEM-001", user.ID, "", "", product.ID, sku.ID)
	card := seedAfterSaleSoldCard(t, env.db, &supplier.ID, order.ID, product.ID, sku.ID, "ticket-problem-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-problem-card")

	updated, err := env.svc.MarkProblemCard(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Remark:    "confirmed",
	})
	if err != nil {
		t.Fatalf("mark problem card: %v", err)
	}
	if updated.Status != models.AfterSaleStatusProcessing {
		t.Fatalf("ticket status = %q, want processing", updated.Status)
	}
	refreshed := getAfterSaleCard(t, env, card.ID)
	if refreshed.ProblemStatus != models.CardSecretProblemStatusConfirmed || refreshed.AfterSaleStatus != models.CardSecretAfterSaleStatusConfirmed {
		t.Fatalf("problem card status not updated")
	}
	events := listAfterSaleStockEvents(t, env, supplier.ID, models.StockEventTypeMarkProblem)
	if len(events) != 1 || events[0].CardSecretID == nil || *events[0].CardSecretID != card.ID {
		t.Fatalf("mark-problem stock event not written correctly")
	}
	if messages := listAfterSaleMessages(t, env, ticket.ID, nil); len(messages) < 2 {
		t.Fatalf("system message not written for problem card")
	}
}

func TestAfterSaleReplaceCardIsTransactionalAndAudited(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-replace")
	supplier := seedAfterSaleSupplier(t, env.db, "after_sale_replace", models.SupplierStatusActive)
	user := seedAfterSaleUser(t, env.db, "after-sale-replace@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-REPLACE-001", user.ID, "", "", product.ID, sku.ID)
	original := seedAfterSaleSoldCard(t, env.db, &supplier.ID, order.ID, product.ID, sku.ID, "ticket-replace-original")
	replacement := seedAfterSaleAvailableCard(t, env.db, &supplier.ID, product.ID, sku.ID, "ticket-replace-next")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-replace-original")

	next, err := env.svc.ReplaceCard(AfterSaleReplaceCardInput{
		TicketID:          ticket.ID,
		AdminID:           1,
		ReplacementCardID: replacement.ID,
		Remark:            "replace",
	})
	if err != nil {
		t.Fatalf("replace card: %v", err)
	}
	if next.ID != replacement.ID {
		t.Fatalf("replacement result id mismatch")
	}
	refreshedOriginal := getAfterSaleCard(t, env, original.ID)
	refreshedReplacement := getAfterSaleCard(t, env, replacement.ID)
	if refreshedOriginal.ReplacedByCardID == nil || *refreshedOriginal.ReplacedByCardID != replacement.ID {
		t.Fatalf("original card replacement link not written")
	}
	if refreshedOriginal.AfterSaleStatus != models.CardSecretAfterSaleStatusReplaced {
		t.Fatalf("original after-sale status = %q, want replaced", refreshedOriginal.AfterSaleStatus)
	}
	if refreshedReplacement.OrderID == nil || *refreshedReplacement.OrderID != order.ID || refreshedReplacement.Status != models.CardSecretStatusUsed {
		t.Fatalf("replacement card was not bound to order")
	}
	if refreshedReplacement.ReplacementForCardID == nil || *refreshedReplacement.ReplacementForCardID != original.ID {
		t.Fatalf("replacement reverse link not written")
	}
	events := listAfterSaleStockEvents(t, env, supplier.ID, models.StockEventTypeReplace)
	if len(events) != 2 {
		t.Fatalf("replace stock events = %d, want 2", len(events))
	}
	detail, err := env.svc.GetTicketForAdmin(ticket.ID)
	if err != nil {
		t.Fatalf("get replaced ticket: %v", err)
	}
	if detail.Ticket.Status != models.AfterSaleStatusResolved || detail.Ticket.ResolvedAt == nil {
		t.Fatalf("ticket not resolved after replacement")
	}
	closed, err := env.svc.CloseTicket(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Remark:    "archive after replacement",
	})
	if err != nil {
		t.Fatalf("close resolved ticket after replacement: %v", err)
	}
	if closed.Status != models.AfterSaleStatusClosed || closed.ClosedAt == nil {
		t.Fatalf("resolved ticket was not closable")
	}
	histories := listAfterSaleHistories(t, env, ticket.ID)
	if len(histories) == 0 || histories[len(histories)-1].FromStatus != models.AfterSaleStatusResolved || histories[len(histories)-1].ToStatus != models.AfterSaleStatusClosed {
		t.Fatalf("resolved-to-closed history not written")
	}
}

func TestAfterSaleTerminalStatusTransitions(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-terminal")
	user := seedAfterSaleUser(t, env.db, "after-sale-terminal@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-TERMINAL-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-terminal-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-terminal-card")

	resolved, err := env.svc.UpdateStatus(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Status:    models.AfterSaleStatusResolved,
		Remark:    "resolved",
	})
	if err != nil {
		t.Fatalf("resolve ticket: %v", err)
	}
	if resolved.Status != models.AfterSaleStatusResolved {
		t.Fatalf("status = %q, want resolved", resolved.Status)
	}
	if _, err := env.svc.UpdateStatus(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Status:    models.AfterSaleStatusProcessing,
	}); !errors.Is(err, ErrAfterSaleStatusInvalid) {
		t.Fatalf("resolved to processing err = %v, want ErrAfterSaleStatusInvalid", err)
	}
	if _, err := env.svc.CloseTicket(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Remark:    "close",
	}); err != nil {
		t.Fatalf("resolved to closed should be allowed: %v", err)
	}
	if _, err := env.svc.UpdateStatus(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Status:    models.AfterSaleStatusResolved,
	}); !errors.Is(err, ErrAfterSaleStatusInvalid) {
		t.Fatalf("closed to resolved err = %v, want ErrAfterSaleStatusInvalid", err)
	}
}

func TestAfterSaleRejectsInvalidReplacementCard(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-invalid-replace")
	otherProduct, otherSKU := seedAfterSaleProduct(t, env.db, "after-sale-invalid-replace-other")
	user := seedAfterSaleUser(t, env.db, "after-sale-invalid-replace@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-INVALID-REPLACE-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-invalid-replace-original")
	invalid := seedAfterSaleAvailableCard(t, env.db, nil, otherProduct.ID, otherSKU.ID, "ticket-invalid-replace-next")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-invalid-replace-original")

	if _, err := env.svc.ReplaceCard(AfterSaleReplaceCardInput{TicketID: ticket.ID, AdminID: 1, ReplacementCardID: invalid.ID}); !errors.Is(err, ErrAfterSaleReplacementInvalid) {
		t.Fatalf("invalid replacement err = %v, want ErrAfterSaleReplacementInvalid", err)
	}
	refreshedInvalid := getAfterSaleCard(t, env, invalid.ID)
	if refreshedInvalid.Status != models.CardSecretStatusAvailable || refreshedInvalid.OrderID != nil {
		t.Fatalf("invalid replacement card should remain available")
	}
}

func TestAfterSaleCloseTicketNotifiesUser(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-close")
	user := seedAfterSaleUser(t, env.db, "after-sale-close@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-CLOSE-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-close-card")
	ticket := createAfterSaleTicketForTest(t, env, user.ID, order, item, product.ID, sku.ID, "ticket-close-card")

	closed, err := env.svc.CloseTicket(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Remark:    "closed",
	})
	if err != nil {
		t.Fatalf("close ticket: %v", err)
	}
	if closed.Status != models.AfterSaleStatusClosed || closed.ClosedAt == nil {
		t.Fatalf("ticket not closed")
	}
	if count := countAfterSaleNotifications(t, env, afterSaleRecipientUser, user.ID, AfterSaleNotificationClosed); count != 1 {
		t.Fatalf("close user notifications = %d, want 1", count)
	}
}

func TestAfterSaleFeatureSwitchDisabled(t *testing.T) {
	env := setupAfterSaleServiceTest(t, false)
	product, sku := seedAfterSaleProduct(t, env.db, "after-sale-disabled")
	user := seedAfterSaleUser(t, env.db, "after-sale-disabled@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "AS-DISABLED-001", user.ID, "", "", product.ID, sku.ID)
	seedAfterSaleSoldCard(t, env.db, nil, order.ID, product.ID, sku.ID, "ticket-disabled-card")

	if _, err := env.svc.CreateTicket(AfterSaleCreateInput{
		UserID:       user.ID,
		OrderNo:      order.OrderNo,
		ProductID:    product.ID,
		SKUID:        sku.ID,
		OrderItemID:  item.ID,
		CardSecret:   "ticket-disabled-card",
		ContactEmail: "after-sale-disabled@example.com",
		Reason:       "invalid_card",
		Description:  "disabled",
	}); !errors.Is(err, ErrAfterSaleFeatureDisabled) {
		t.Fatalf("feature disabled create err = %v, want ErrAfterSaleFeatureDisabled", err)
	}
	if _, _, err := env.svc.ListForAdmin(AfterSaleListInput{Page: 1, PageSize: 20}); !errors.Is(err, ErrAfterSaleFeatureDisabled) {
		t.Fatalf("feature disabled list err = %v, want ErrAfterSaleFeatureDisabled", err)
	}
	if _, err := env.svc.GetTicketForUser("missing", user.ID); !errors.Is(err, ErrAfterSaleFeatureDisabled) {
		t.Fatalf("feature disabled get err = %v, want ErrAfterSaleFeatureDisabled", err)
	}
}

func TestAfterSaleMigrationInitializesTablesAndColumns(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	migrator := env.db.Migrator()
	for _, table := range []interface{}{
		&models.AfterSaleTicket{},
		&models.AfterSaleMessage{},
		&models.AfterSaleStatusHistory{},
		&models.AfterSaleAttachment{},
		&models.InAppNotification{},
	} {
		if !migrator.HasTable(table) {
			t.Fatalf("expected migrated table for %T", table)
		}
	}
	for _, column := range []string{"supplier_id", "card_hash", "desired_resolution", "contact_json"} {
		if !migrator.HasColumn(&models.AfterSaleTicket{}, column) {
			t.Fatalf("expected after_sale_tickets column %s", column)
		}
	}
	for _, column := range []string{"message_type", "attachments_json"} {
		if !migrator.HasColumn(&models.AfterSaleMessage{}, column) {
			t.Fatalf("expected after_sale_messages column %s", column)
		}
	}
	for _, column := range []string{"remark", "detail_json"} {
		if !migrator.HasColumn(&models.AfterSaleStatusHistory{}, column) {
			t.Fatalf("expected after_sale_status_histories column %s", column)
		}
	}
}

func seedAfterSaleUser(t *testing.T, db *gorm.DB, email string) *models.User {
	t.Helper()
	user := &models.User{
		Email:        email,
		PasswordHash: "hash",
		DisplayName:  email,
		Status:       "active",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return user
}

func seedAfterSaleSupplier(t *testing.T, db *gorm.DB, username, status string) *models.Supplier {
	t.Helper()
	supplier := &models.Supplier{
		Username:     username,
		Email:        username + "@example.com",
		Phone:        fmt.Sprintf("188%08d", time.Now().UnixNano()%100000000),
		PasswordHash: "hash",
		DisplayName:  username,
		Status:       status,
	}
	if err := db.Create(supplier).Error; err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	return supplier
}

func seedAfterSaleProduct(t *testing.T, db *gorm.DB, slug string) (*models.Product, *models.ProductSKU) {
	t.Helper()
	product := &models.Product{
		CategoryID:       1,
		Slug:             slug,
		TitleJSON:        models.JSON{"zh-CN": slug},
		PriceAmount:      models.NewMoneyFromDecimal(decimal.NewFromInt(88)),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeAuto,
		StockDisplayMode: "exact",
		IsActive:         true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	sku := &models.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        slug + "-default",
		SpecValuesJSON: models.JSON{"name": "default"},
		PriceAmount:    models.NewMoneyFromDecimal(decimal.NewFromInt(88)),
		IsActive:       true,
	}
	if err := db.Create(sku).Error; err != nil {
		t.Fatalf("seed product sku: %v", err)
	}
	return product, sku
}

func seedAfterSaleOrder(t *testing.T, db *gorm.DB, orderNo string, userID uint, guestEmail, guestPassword string, productID, skuID uint) (*models.Order, *models.OrderItem) {
	t.Helper()
	now := time.Now()
	order := &models.Order{
		OrderNo:       orderNo,
		UserID:        userID,
		GuestEmail:    guestEmail,
		GuestPassword: guestPassword,
		Status:        constants.OrderStatusCompleted,
		Currency:      "CNY",
		PaidAt:        &now,
	}
	if err := db.Create(order).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}
	item := &models.OrderItem{
		OrderID:         order.ID,
		ProductID:       productID,
		SKUID:           skuID,
		TitleJSON:       models.JSON{"zh-CN": orderNo},
		Quantity:        1,
		FulfillmentType: constants.FulfillmentTypeAuto,
	}
	if err := db.Create(item).Error; err != nil {
		t.Fatalf("seed order item: %v", err)
	}
	return order, item
}

func seedAfterSaleSoldCard(t *testing.T, db *gorm.DB, supplierID *uint, orderID, productID, skuID uint, secret string) *models.CardSecret {
	t.Helper()
	cardHash, ok := cardhash.Generate(secret)
	if !ok {
		t.Fatalf("test card hash should be generated")
	}
	now := time.Now()
	card := &models.CardSecret{
		ProductID:       productID,
		SKUID:           skuID,
		Secret:          secret,
		CardHash:        &cardHash,
		SupplierID:      supplierID,
		SourceType:      models.CardSecretSourceAdmin,
		AddedByType:     models.CardSecretActorAdmin,
		Status:          models.CardSecretStatusUsed,
		ProblemStatus:   models.CardSecretProblemStatusNone,
		AfterSaleStatus: models.CardSecretAfterSaleStatusNone,
		OrderID:         &orderID,
		UsedAt:          &now,
	}
	if supplierID != nil {
		card.SourceType = models.CardSecretSourceSupplier
		card.AddedByType = models.CardSecretActorSupplier
		card.AddedByID = supplierID
	}
	if err := db.Create(card).Error; err != nil {
		t.Fatalf("seed sold card: %v", err)
	}
	return card
}

func seedAfterSaleAvailableCard(t *testing.T, db *gorm.DB, supplierID *uint, productID, skuID uint, secret string) *models.CardSecret {
	t.Helper()
	cardHash, ok := cardhash.Generate(secret)
	if !ok {
		t.Fatalf("test card hash should be generated")
	}
	card := &models.CardSecret{
		ProductID:       productID,
		SKUID:           skuID,
		Secret:          secret,
		CardHash:        &cardHash,
		SupplierID:      supplierID,
		SourceType:      models.CardSecretSourceAdmin,
		AddedByType:     models.CardSecretActorAdmin,
		Status:          models.CardSecretStatusAvailable,
		ProblemStatus:   models.CardSecretProblemStatusNone,
		AfterSaleStatus: models.CardSecretAfterSaleStatusNone,
	}
	if supplierID != nil {
		card.SourceType = models.CardSecretSourceSupplier
		card.AddedByType = models.CardSecretActorSupplier
		card.AddedByID = supplierID
	}
	if err := db.Create(card).Error; err != nil {
		t.Fatalf("seed available card: %v", err)
	}
	return card
}

func grantAfterSalePermission(t *testing.T, repo repository.SupplierRepository, supplierID, productID uint) {
	t.Helper()
	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:         supplierID,
		ProductID:          productID,
		GrantedBy:          1,
		CanHandleAfterSale: true,
	}); err != nil {
		t.Fatalf("grant after-sale permission: %v", err)
	}
}

func createAfterSaleTicketForTest(t *testing.T, env afterSaleTestEnv, userID uint, order *models.Order, item *models.OrderItem, productID, skuID uint, secret string) *models.AfterSaleTicket {
	t.Helper()
	ticket, err := env.svc.CreateTicket(AfterSaleCreateInput{
		UserID:            userID,
		OrderNo:           order.OrderNo,
		ProductID:         productID,
		SKUID:             skuID,
		OrderItemID:       item.ID,
		CardSecret:        secret,
		ContactEmail:      fmt.Sprintf("after-sale-user-%d@example.com", userID),
		Reason:            "invalid_card",
		Description:       "after-sale details",
		DesiredResolution: "replace",
	})
	if err != nil {
		t.Fatalf("create after-sale ticket fixture: %v", err)
	}
	return ticket
}

func getAfterSaleCard(t *testing.T, env afterSaleTestEnv, cardID uint) *models.CardSecret {
	t.Helper()
	card, err := env.cardRepo.GetByID(cardID)
	if err != nil {
		t.Fatalf("get card: %v", err)
	}
	if card == nil {
		t.Fatalf("card not found")
	}
	return card
}

func listAfterSaleMessages(t *testing.T, env afterSaleTestEnv, ticketID uint, visibilities []string) []models.AfterSaleMessage {
	t.Helper()
	messages, err := env.afterRepo.ListMessages(ticketID, visibilities)
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	return messages
}

func listAfterSaleHistories(t *testing.T, env afterSaleTestEnv, ticketID uint) []models.AfterSaleStatusHistory {
	t.Helper()
	histories, err := env.afterRepo.ListStatusHistories(ticketID)
	if err != nil {
		t.Fatalf("list histories: %v", err)
	}
	return histories
}

func listAfterSaleStockEvents(t *testing.T, env afterSaleTestEnv, supplierID uint, eventType string) []models.StockEvent {
	t.Helper()
	events, _, err := env.eventRepo.List(repository.StockEventListFilter{
		SupplierID: supplierID,
		EventType:  eventType,
		Page:       1,
		PageSize:   100,
	})
	if err != nil {
		t.Fatalf("list stock events: %v", err)
	}
	return events
}

func countAfterSaleNotifications(t *testing.T, env afterSaleTestEnv, recipientType string, recipientID uint, eventType string) int64 {
	t.Helper()
	count, err := env.notificationRepo.CountByRecipient(recipientType, recipientID, eventType)
	if err != nil {
		t.Fatalf("count notifications: %v", err)
	}
	return count
}
