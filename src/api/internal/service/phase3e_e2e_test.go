package service

import (
	"errors"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"
)

func TestPhase3ESupplierStockAfterSaleE2ESmoke(t *testing.T) {
	env := setupAfterSaleServiceTest(t, true)
	cfg := &config.Config{
		SupplierJWT: config.JWTConfig{
			SecretKey:   "phase3e-local-supplier-jwt-secret",
			ExpireHours: 1,
		},
		Features: config.FeatureConfig{
			SupplierPortalEnabled:       true,
			SupplierRegistrationEnabled: true,
			AfterSaleEnabled:            true,
		},
		Security: config.SecurityConfig{
			PasswordPolicy: config.PasswordPolicyConfig{
				MinLength:      8,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: true,
			},
		},
	}
	supplierRepo := repository.NewSupplierRepository(env.db)
	productRepo := repository.NewProductRepository(env.db)
	supplierSvc := NewSupplierService(cfg, supplierRepo, productRepo)
	stockSvc := NewSupplierStockService(
		cfg,
		supplierRepo,
		productRepo,
		repository.NewProductSKURepository(env.db),
		env.cardRepo,
		repository.NewCardSecretBatchRepository(env.db),
		env.eventRepo,
		repository.NewSupplierDailyResetRepository(env.db),
	)
	afterSaleSvc := NewAfterSaleService(
		cfg,
		env.afterRepo,
		env.orderRepo,
		env.cardRepo,
		env.eventRepo,
		env.notificationRepo,
		repository.NewAdminRepository(env.db),
		supplierRepo,
	)

	supplier, err := supplierSvc.Register(SupplierRegisterInput{
		Username:    "phase3e_supplier",
		Email:       "phase3e-supplier@example.com",
		Phone:       "13800003101",
		Password:    supplierTestPassword,
		DisplayName: "Phase 3E Supplier",
	})
	if err != nil {
		t.Fatalf("register supplier: %v", err)
	}
	if supplier.Status != models.SupplierStatusPendingReview {
		t.Fatalf("supplier status = %q, want pending_review", supplier.Status)
	}
	if _, err := supplierSvc.Login(supplier.Username, supplierTestPassword); !errors.Is(err, ErrSupplierNotActive) {
		t.Fatalf("pending supplier login err = %v, want ErrSupplierNotActive", err)
	}
	approved, err := supplierSvc.ApproveSupplier(supplier.ID, 1)
	if err != nil {
		t.Fatalf("approve supplier: %v", err)
	}
	if approved.Status != models.SupplierStatusActive {
		t.Fatalf("approved supplier status = %q, want active", approved.Status)
	}
	login, err := supplierSvc.Login(supplier.Username, supplierTestPassword)
	if err != nil {
		t.Fatalf("active supplier login: %v", err)
	}
	if login.Token == "" || login.Supplier.ID != supplier.ID {
		t.Fatalf("supplier login did not return expected token/account")
	}

	product, sku := seedAfterSaleProduct(t, env.db, "phase3e-product")
	if _, err := supplierSvc.UpsertProductPermission(SupplierPermissionInput{
		SupplierID:            supplier.ID,
		ProductID:             product.ID,
		GrantedBy:             1,
		CanViewTotalStock:     true,
		CanAddStock:           true,
		CanDeleteOwnStock:     true,
		CanViewOwnStockDetail: true,
		CanHandleAfterSale:    true,
	}); err != nil {
		t.Fatalf("grant supplier product permission: %v", err)
	}
	products, total, err := supplierSvc.ListSupplierProducts(supplier.ID, 1, 20)
	if err != nil {
		t.Fatalf("list supplier products: %v", err)
	}
	if total != 1 || len(products) != 1 || products[0].Product.ID != product.ID {
		t.Fatalf("authorized products total=%d rows=%d first=%v", total, len(products), products)
	}

	added, err := stockSvc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
		Secret:     " phase3e-card-alpha ",
		Secrets: []string{
			"phase3e-card-beta\n\nphase3e-card-gamma",
		},
		RequestID: "phase3e-add",
	})
	if err != nil {
		t.Fatalf("add supplier stock: %v", err)
	}
	if added.Created != 3 || len(added.Cards) != 3 {
		t.Fatalf("created stock = %d cards=%d, want 3", added.Created, len(added.Cards))
	}
	if _, err := stockSvc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
		Secrets:    []string{"phase3e-dupe\n phase3e-dupe "},
	}); !errors.Is(err, ErrCardSecretDuplicate) {
		t.Fatalf("duplicate line err = %v, want ErrCardSecretDuplicate", err)
	}
	if _, err := stockSvc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
		Secret:     "phase3e-card-alpha",
	}); !errors.Is(err, ErrCardSecretDuplicate) {
		t.Fatalf("duplicate existing card err = %v, want ErrCardSecretDuplicate", err)
	}

	cards, totalCards, permission, err := stockSvc.ListSupplierCards(SupplierCardListInput{
		SupplierID:    supplier.ID,
		ProductID:     product.ID,
		SKUID:         sku.ID,
		Page:          1,
		PageSize:      20,
		RequireDetail: true,
	})
	if err != nil {
		t.Fatalf("list supplier cards: %v", err)
	}
	if totalCards != 3 || len(cards) != 3 || !permission.CanViewOwnStockDetail {
		t.Fatalf("supplier cards total=%d rows=%d permission=%+v", totalCards, len(cards), permission)
	}
	summary, err := stockSvc.GetSupplierStockSummary(SupplierStockSummaryInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
	})
	if err != nil {
		t.Fatalf("stock summary after add: %v", err)
	}
	if summary.TotalAvailable == nil || *summary.TotalAvailable != 3 || summary.MyAvailable != 3 || summary.TodayAdded != 3 {
		t.Fatalf("unexpected summary after add: %+v", summary)
	}
	if err := stockSvc.DeleteSupplierCard(SupplierDeleteCardInput{
		SupplierID: supplier.ID,
		CardID:     added.Cards[2].ID,
		RequestID:  "phase3e-delete",
	}); err != nil {
		t.Fatalf("delete own available stock: %v", err)
	}
	summary, err = stockSvc.GetSupplierStockSummary(SupplierStockSummaryInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
	})
	if err != nil {
		t.Fatalf("stock summary after delete: %v", err)
	}
	if summary.MyAvailable != 2 || summary.TodayDeleted != 1 {
		t.Fatalf("unexpected summary after delete: %+v", summary)
	}
	if _, err := stockSvc.ResetSupplierDailyStats(SupplierDailyResetInput{
		SupplierID: supplier.ID,
		Confirm:    true,
		RequestID:  "phase3e-reset",
	}); err != nil {
		t.Fatalf("reset supplier daily stats: %v", err)
	}
	summary, err = stockSvc.GetSupplierStockSummary(SupplierStockSummaryInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		SKUID:      sku.ID,
	})
	if err != nil {
		t.Fatalf("stock summary after reset: %v", err)
	}
	if summary.TodayAdded != 0 || summary.TodayDeleted != 0 {
		t.Fatalf("daily reset should clear today counters: %+v", summary)
	}

	user := seedAfterSaleUser(t, env.db, "phase3e-user@example.com")
	order, item := seedAfterSaleOrder(t, env.db, "PHASE3E-ORDER-001", user.ID, "", "", product.ID, sku.ID)
	usedAt := time.Now()
	if err := env.cardRepo.UpdateFields(added.Cards[0].ID, map[string]interface{}{
		"status":     models.CardSecretStatusUsed,
		"order_id":   order.ID,
		"used_at":    usedAt,
		"updated_at": usedAt,
	}); err != nil {
		t.Fatalf("simulate completed order stock use: %v", err)
	}
	if err := stockSvc.DeleteSupplierCard(SupplierDeleteCardInput{
		SupplierID: supplier.ID,
		CardID:     added.Cards[0].ID,
	}); !errors.Is(err, ErrCardSecretDeleteNotAllowed) {
		t.Fatalf("delete used stock err = %v, want ErrCardSecretDeleteNotAllowed", err)
	}

	ticket, err := afterSaleSvc.CreateTicket(AfterSaleCreateInput{
		UserID:            user.ID,
		OrderNo:           order.OrderNo,
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		CardSecret:        "phase3e-card-alpha",
		ContactEmail:      "phase3e-user@example.com",
		Reason:            "invalid_card",
		Description:       "phase 3e smoke after-sale request",
		DesiredResolution: "replace",
		RequestID:         "phase3e-after-sale",
	})
	if err != nil {
		t.Fatalf("create after-sale ticket: %v", err)
	}
	if ticket.SupplierID == nil || *ticket.SupplierID != supplier.ID || ticket.Status != models.AfterSaleStatusWaitingSupplier {
		t.Fatalf("ticket did not match supplier/status correctly: %+v", ticket)
	}
	if _, err := afterSaleSvc.CreateTicket(AfterSaleCreateInput{
		UserID:            user.ID,
		OrderNo:           order.OrderNo,
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		CardSecret:        "phase3e-card-alpha",
		ContactEmail:      "phase3e-user@example.com",
		Reason:            "invalid_card",
		Description:       "duplicate after-sale request",
		DesiredResolution: "replace",
	}); !errors.Is(err, ErrAfterSaleDuplicateOpen) {
		t.Fatalf("duplicate after-sale err = %v, want ErrAfterSaleDuplicateOpen", err)
	}
	if _, err := afterSaleSvc.CreateTicket(AfterSaleCreateInput{
		UserID:            user.ID,
		OrderNo:           order.OrderNo,
		ProductID:         product.ID,
		SKUID:             sku.ID,
		OrderItemID:       item.ID,
		CardSecret:        "phase3e-wrong-card",
		ContactEmail:      "phase3e-user@example.com",
		Reason:            "invalid_card",
		Description:       "wrong card after-sale request",
		DesiredResolution: "replace",
	}); !errors.Is(err, ErrAfterSaleCardMismatch) {
		t.Fatalf("wrong-card after-sale err = %v, want ErrAfterSaleCardMismatch", err)
	}

	adminTickets, adminTotal, err := afterSaleSvc.ListForAdmin(AfterSaleListInput{ProductID: product.ID, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("admin list after-sale tickets: %v", err)
	}
	if adminTotal != 1 || len(adminTickets) != 1 || adminTickets[0].ID != ticket.ID {
		t.Fatalf("admin tickets total=%d rows=%d rows=%+v", adminTotal, len(adminTickets), adminTickets)
	}
	supplierTickets, supplierTotal, err := afterSaleSvc.ListForSupplier(AfterSaleListInput{SupplierID: supplier.ID, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("supplier list after-sale tickets: %v", err)
	}
	if supplierTotal != 1 || len(supplierTickets) != 1 || supplierTickets[0].ID != ticket.ID {
		t.Fatalf("supplier tickets total=%d rows=%d rows=%+v", supplierTotal, len(supplierTickets), supplierTickets)
	}
	otherSupplier := seedAfterSaleSupplier(t, env.db, "phase3e_other_supplier", models.SupplierStatusActive)
	otherTickets, otherTotal, err := afterSaleSvc.ListForSupplier(AfterSaleListInput{SupplierID: otherSupplier.ID, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("other supplier list after-sale tickets: %v", err)
	}
	if otherTotal != 0 || len(otherTickets) != 0 {
		t.Fatalf("other supplier should not see ticket: total=%d rows=%+v", otherTotal, otherTickets)
	}
	if _, err := afterSaleSvc.GetTicketForSupplier(ticket.ID, otherSupplier.ID); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("other supplier detail err = %v, want ErrAfterSaleForbidden", err)
	}
	if _, err := afterSaleSvc.AddSupplierMessage(AfterSaleMessageInput{
		TicketID: ticket.ID,
		ActorID:  otherSupplier.ID,
		Content:  "not allowed",
	}); !errors.Is(err, ErrAfterSaleForbidden) {
		t.Fatalf("other supplier message err = %v, want ErrAfterSaleForbidden", err)
	}
	if _, err := afterSaleSvc.AddSupplierMessage(AfterSaleMessageInput{
		TicketID:  ticket.ID,
		ActorID:   supplier.ID,
		Content:   "supplier accepted the after-sale request",
		RequestID: "phase3e-supplier-message",
	}); err != nil {
		t.Fatalf("supplier add after-sale message: %v", err)
	}
	supplierResolved, err := afterSaleSvc.SupplierMarkResolved(AfterSaleMessageInput{
		TicketID:  ticket.ID,
		ActorID:   supplier.ID,
		Content:   "supplier handled the replacement request",
		RequestID: "phase3e-supplier-resolved",
	})
	if err != nil {
		t.Fatalf("supplier mark resolved: %v", err)
	}
	if supplierResolved.Status != models.AfterSaleStatusSupplierResolved {
		t.Fatalf("supplier resolved status = %q", supplierResolved.Status)
	}

	if _, err := afterSaleSvc.MarkProblemCard(AfterSaleStatusInput{
		TicketID:  ticket.ID,
		ActorType: AfterSaleActorAdmin,
		ActorID:   1,
		Remark:    "confirmed in phase 3e smoke",
		RequestID: "phase3e-mark-problem",
	}); err != nil {
		t.Fatalf("admin mark problem card: %v", err)
	}
	replacement, err := afterSaleSvc.ReplaceCard(AfterSaleReplaceCardInput{
		TicketID:          ticket.ID,
		AdminID:           1,
		ReplacementCardID: added.Cards[1].ID,
		Remark:            "phase 3e replacement",
		RequestID:         "phase3e-replace",
	})
	if err != nil {
		t.Fatalf("admin replace card: %v", err)
	}
	if replacement.ID != added.Cards[1].ID || replacement.Status != models.CardSecretStatusUsed {
		t.Fatalf("unexpected replacement card: %+v", replacement)
	}
	original := getAfterSaleCard(t, env, added.Cards[0].ID)
	if original.AfterSaleStatus != models.CardSecretAfterSaleStatusReplaced || original.ReplacedByCardID == nil || *original.ReplacedByCardID != replacement.ID {
		t.Fatalf("original card was not marked replaced: %+v", original)
	}
	replacementCard := getAfterSaleCard(t, env, replacement.ID)
	if replacementCard.ReplacementForCardID == nil || *replacementCard.ReplacementForCardID != original.ID {
		t.Fatalf("replacement card missing reverse link: %+v", replacementCard)
	}
	replacements := listAfterSaleStockEvents(t, env, supplier.ID, models.StockEventTypeReplace)
	if len(replacements) != 2 {
		t.Fatalf("replace stock events = %d, want 2", len(replacements))
	}
	refreshedTicket, err := env.afterRepo.GetTicketByID(ticket.ID)
	if err != nil || refreshedTicket == nil {
		t.Fatalf("reload ticket: %v", err)
	}
	if refreshedTicket.Status != models.AfterSaleStatusResolved {
		t.Fatalf("final ticket status = %q, want resolved", refreshedTicket.Status)
	}
}
