package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/cardhash"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SupplierStockService handles supplier-owned card-secret inventory.
type SupplierStockService struct {
	cfg            *config.Config
	supplierRepo   repository.SupplierRepository
	productRepo    repository.ProductRepository
	productSKURepo repository.ProductSKURepository
	cardRepo       repository.CardSecretRepository
	batchRepo      repository.CardSecretBatchRepository
	eventRepo      repository.StockEventRepository
	resetRepo      repository.SupplierDailyResetRepository
}

func NewSupplierStockService(
	cfg *config.Config,
	supplierRepo repository.SupplierRepository,
	productRepo repository.ProductRepository,
	productSKURepo repository.ProductSKURepository,
	cardRepo repository.CardSecretRepository,
	batchRepo repository.CardSecretBatchRepository,
	eventRepo repository.StockEventRepository,
	resetRepo repository.SupplierDailyResetRepository,
) *SupplierStockService {
	return &SupplierStockService{
		cfg:            cfg,
		supplierRepo:   supplierRepo,
		productRepo:    productRepo,
		productSKURepo: productSKURepo,
		cardRepo:       cardRepo,
		batchRepo:      batchRepo,
		eventRepo:      eventRepo,
		resetRepo:      resetRepo,
	}
}

type SupplierAddStockInput struct {
	SupplierID uint
	ProductID  uint
	SKUID      uint
	Secret     string
	Secrets    []string
	RequestID  string
}

type SupplierAddStockResult struct {
	Created int
	Cards   []models.CardSecret
}

type SupplierCardListInput struct {
	SupplierID    uint
	ProductID     uint
	SKUID         uint
	Status        string
	CreatedFrom   *time.Time
	CreatedTo     *time.Time
	Page          int
	PageSize      int
	RequireDetail bool
}

type SupplierDeleteCardInput struct {
	SupplierID uint
	CardID     uint
	RequestID  string
}

type SupplierStockSummaryInput struct {
	SupplierID uint
	ProductID  uint
	SKUID      uint
}

type SupplierStockSummary struct {
	ProductID           uint      `json:"product_id"`
	SKUID               uint      `json:"sku_id"`
	TotalAvailable      *int64    `json:"total_available,omitempty"`
	MyAvailable         int64     `json:"my_available"`
	TodayAdded          int64     `json:"today_added"`
	TodayDeleted        int64     `json:"today_deleted"`
	CumulativeAdded     int64     `json:"cumulative_added"`
	CumulativeSold      int64     `json:"cumulative_sold"`
	AfterSaleCount      int64     `json:"after_sale_count"`
	TodayStatsStartedAt time.Time `json:"today_stats_started_at"`
}

type SupplierDailyResetInput struct {
	SupplierID uint
	Confirm    bool
	Remark     string
	RequestID  string
}

type SupplierDailyResetResult struct {
	ResetAt time.Time
	Summary *SupplierStockSummary
}

type AdminSupplierCardsInput struct {
	SupplierID  uint
	ProductID   uint
	SKUID       uint
	Status      string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Page        int
	PageSize    int
}

type AdminStockEventsInput struct {
	SupplierID  uint
	ProductID   uint
	SKUID       uint
	EventType   string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Page        int
	PageSize    int
}

type ProductSupplierStockSummary struct {
	SupplierID uint  `json:"supplier_id"`
	Available  int64 `json:"available"`
	Reserved   int64 `json:"reserved"`
	Used       int64 `json:"used"`
	Total      int64 `json:"total"`
}

func (s *SupplierStockService) AddStock(input SupplierAddStockInput) (*SupplierAddStockResult, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, err
	}
	if input.SupplierID == 0 || input.ProductID == 0 {
		return nil, ErrCardSecretInvalid
	}
	permission, product, err := s.ensureSupplierProductPermission(input.SupplierID, input.ProductID)
	if err != nil {
		return nil, err
	}
	if !permission.CanAddStock {
		return nil, ErrSupplierPermissionDenied
	}
	if !product.IsActive {
		return nil, ErrProductNotAvailable
	}
	sku, err := s.resolveSupplierStockSKU(product.ID, input.SKUID)
	if err != nil {
		return nil, err
	}
	normalized, hashes, err := normalizeSupplierStockSecrets(append([]string{input.Secret}, input.Secrets...))
	if err != nil {
		return nil, err
	}

	var created []models.CardSecret
	err = s.cardRepo.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&models.Product{}, product.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}

		cardRepo := s.cardRepo.WithTx(tx)
		batchRepo := s.batchRepo.WithTx(tx)
		eventRepo := s.eventRepo.WithTx(tx)
		existing, err := cardRepo.CountByCardHashesIncludingDeleted(product.ID, 0, hashes)
		if err != nil {
			return err
		}
		for _, row := range existing {
			if row.Total > 0 {
				return ErrCardSecretDuplicate
			}
		}

		now := time.Now()
		supplierID := input.SupplierID
		batch := &models.CardSecretBatch{
			ProductID:  product.ID,
			SKUID:      sku.ID,
			BatchNo:    generateSupplierStockBatchNo(supplierID, now),
			Source:     models.CardSecretSourceSupplier,
			TotalCount: len(normalized),
			SupplierID: &supplierID,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		if err := batchRepo.Create(batch); err != nil {
			return ErrCardSecretBatchCreateFailed
		}
		items := make([]models.CardSecret, 0, len(normalized))
		for idx, secret := range normalized {
			cardHash := hashes[idx]
			items = append(items, models.CardSecret{
				ProductID:       product.ID,
				SKUID:           sku.ID,
				BatchID:         &batch.ID,
				Secret:          secret,
				CardHash:        &cardHash,
				SupplierID:      &supplierID,
				SourceType:      models.CardSecretSourceSupplier,
				AddedByType:     models.CardSecretActorSupplier,
				AddedByID:       &supplierID,
				Status:          models.CardSecretStatusAvailable,
				ProblemStatus:   models.CardSecretProblemStatusNone,
				AfterSaleStatus: models.CardSecretAfterSaleStatusNone,
				CreatedAt:       now,
				UpdatedAt:       now,
			})
		}
		createdRows, err := cardRepo.CreateBatchReturning(items)
		if err != nil {
			return ErrCardSecretCreateFailed
		}
		events := make([]models.StockEvent, 0, len(createdRows))
		for _, item := range createdRows {
			cardID := item.ID
			events = append(events, models.StockEvent{
				SupplierID:   &supplierID,
				ProductID:    item.ProductID,
				SKUID:        item.SKUID,
				CardSecretID: &cardID,
				EventType:    models.StockEventTypeImport,
				Quantity:     1,
				ActorType:    models.CardSecretActorSupplier,
				ActorID:      supplierID,
				RequestID:    strings.TrimSpace(input.RequestID),
				DetailJSON:   models.JSON{"source_type": models.CardSecretSourceSupplier},
				CreatedAt:    now,
			})
		}
		if err := eventRepo.CreateBatch(events); err != nil {
			return ErrStockEventCreateFailed
		}
		created = createdRows
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SupplierAddStockResult{Created: len(created), Cards: created}, nil
}

func (s *SupplierStockService) ListSupplierCards(input SupplierCardListInput) ([]models.CardSecret, int64, *models.SupplierProductPermission, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, 0, nil, err
	}
	permission, _, err := s.ensureSupplierProductPermission(input.SupplierID, input.ProductID)
	if err != nil {
		return nil, 0, nil, err
	}
	if input.RequireDetail && !permission.CanViewOwnStockDetail {
		return nil, 0, nil, ErrSupplierPermissionDenied
	}
	items, total, err := s.cardRepo.List(repository.CardSecretListFilter{
		ProductID:   input.ProductID,
		SKUID:       input.SKUID,
		SupplierID:  input.SupplierID,
		SourceType:  models.CardSecretSourceSupplier,
		Status:      strings.TrimSpace(input.Status),
		CreatedFrom: input.CreatedFrom,
		CreatedTo:   input.CreatedTo,
		Page:        input.Page,
		PageSize:    input.PageSize,
	})
	if err != nil {
		return nil, 0, nil, ErrCardSecretFetchFailed
	}
	return items, total, permission, nil
}

func (s *SupplierStockService) DeleteSupplierCard(input SupplierDeleteCardInput) error {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return err
	}
	if input.SupplierID == 0 || input.CardID == 0 {
		return ErrCardSecretInvalid
	}
	card, err := s.cardRepo.GetByID(input.CardID)
	if err != nil {
		return ErrCardSecretFetchFailed
	}
	if card == nil {
		return ErrNotFound
	}
	if card.SupplierID == nil || *card.SupplierID != input.SupplierID || card.SourceType != models.CardSecretSourceSupplier {
		return ErrCardSecretForbidden
	}
	permission, _, err := s.ensureSupplierProductPermission(input.SupplierID, card.ProductID)
	if err != nil {
		return err
	}
	if !permission.CanDeleteOwnStock {
		return ErrSupplierPermissionDenied
	}
	if !isSupplierCardDeletable(card) {
		return ErrCardSecretDeleteNotAllowed
	}

	return s.cardRepo.Transaction(func(tx *gorm.DB) error {
		var locked models.CardSecret
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, input.CardID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return ErrCardSecretFetchFailed
		}
		if locked.SupplierID == nil || *locked.SupplierID != input.SupplierID || !isSupplierCardDeletable(&locked) {
			return ErrCardSecretDeleteNotAllowed
		}

		now := time.Now()
		cardRepo := s.cardRepo.WithTx(tx)
		affected, err := cardRepo.SoftDeleteSupplierCard(input.CardID, input.SupplierID, input.SupplierID, now)
		if err != nil {
			return ErrCardSecretDeleteFailed
		}
		if affected != 1 {
			return ErrCardSecretDeleteNotAllowed
		}
		eventRepo := s.eventRepo.WithTx(tx)
		supplierID := input.SupplierID
		cardID := input.CardID
		if err := eventRepo.Create(&models.StockEvent{
			SupplierID:   &supplierID,
			ProductID:    locked.ProductID,
			SKUID:        locked.SKUID,
			CardSecretID: &cardID,
			EventType:    models.StockEventTypeDelete,
			Quantity:     1,
			ActorType:    models.CardSecretActorSupplier,
			ActorID:      supplierID,
			RequestID:    strings.TrimSpace(input.RequestID),
			DetailJSON:   models.JSON{"source_type": models.CardSecretSourceSupplier},
			CreatedAt:    now,
		}); err != nil {
			return ErrStockEventCreateFailed
		}
		return nil
	})
}

func (s *SupplierStockService) GetSupplierStockSummary(input SupplierStockSummaryInput) (*SupplierStockSummary, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, err
	}
	permission, _, err := s.ensureSupplierProductPermission(input.SupplierID, input.ProductID)
	if err != nil {
		return nil, err
	}
	start := s.todayStatsStart(input.SupplierID, time.Now())
	summary := &SupplierStockSummary{
		ProductID:           input.ProductID,
		SKUID:               input.SKUID,
		TodayStatsStartedAt: start,
	}
	if permission.CanViewTotalStock {
		total, err := s.cardRepo.CountAvailable(input.ProductID, input.SKUID)
		if err != nil {
			return nil, ErrCardSecretStatsFailed
		}
		summary.TotalAvailable = &total
	}
	available, err := s.cardRepo.CountByFilter(repository.CardSecretListFilter{
		ProductID:  input.ProductID,
		SKUID:      input.SKUID,
		SupplierID: input.SupplierID,
		SourceType: models.CardSecretSourceSupplier,
		Status:     models.CardSecretStatusAvailable,
	})
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	summary.MyAvailable = available
	used, err := s.cardRepo.CountByFilter(repository.CardSecretListFilter{
		ProductID:  input.ProductID,
		SKUID:      input.SKUID,
		SupplierID: input.SupplierID,
		SourceType: models.CardSecretSourceSupplier,
		Status:     models.CardSecretStatusUsed,
	})
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	summary.CumulativeSold = used
	summary.AfterSaleCount, err = s.countAfterSaleCards(input.SupplierID, input.ProductID, input.SKUID)
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	quantities, err := s.eventRepo.SumQuantities(repository.StockEventListFilter{
		SupplierID:  input.SupplierID,
		ProductID:   input.ProductID,
		SKUID:       input.SKUID,
		CreatedFrom: &start,
	}, []string{models.StockEventTypeImport, models.StockEventTypeDelete})
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	for _, row := range quantities {
		switch row.EventType {
		case models.StockEventTypeImport:
			summary.TodayAdded = row.Quantity
		case models.StockEventTypeDelete:
			summary.TodayDeleted = row.Quantity
		}
	}
	allQuantities, err := s.eventRepo.SumQuantities(repository.StockEventListFilter{
		SupplierID: input.SupplierID,
		ProductID:  input.ProductID,
		SKUID:      input.SKUID,
	}, []string{models.StockEventTypeImport})
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	for _, row := range allQuantities {
		if row.EventType == models.StockEventTypeImport {
			summary.CumulativeAdded = row.Quantity
		}
	}
	return summary, nil
}

func (s *SupplierStockService) ResetSupplierDailyStats(input SupplierDailyResetInput) (*SupplierDailyResetResult, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, err
	}
	if !input.Confirm {
		return nil, ErrSupplierDailyResetConfirmRequired
	}
	if _, err := s.ensureActiveSupplier(input.SupplierID); err != nil {
		return nil, err
	}
	now := time.Now()
	reset := &models.SupplierDailyReset{
		SupplierID: input.SupplierID,
		ResetDate:  now.Format("2006-01-02"),
		ResetAt:    &now,
		OperatorID: &input.SupplierID,
		Remark:     strings.TrimSpace(input.Remark),
		SnapshotJSON: models.JSON{
			"reset_by": models.CardSecretActorSupplier,
		},
	}
	err := s.eventRepo.Transaction(func(tx *gorm.DB) error {
		resetRepo := s.resetRepo.WithTx(tx)
		eventRepo := s.eventRepo.WithTx(tx)
		if err := resetRepo.Upsert(reset); err != nil {
			return err
		}
		supplierID := input.SupplierID
		if err := eventRepo.Create(&models.StockEvent{
			SupplierID: &supplierID,
			ProductID:  0,
			EventType:  models.StockEventTypeDailyReset,
			Quantity:   0,
			ActorType:  models.CardSecretActorSupplier,
			ActorID:    input.SupplierID,
			RequestID:  strings.TrimSpace(input.RequestID),
			DetailJSON: models.JSON{"reset_date": reset.ResetDate},
			CreatedAt:  now,
		}); err != nil {
			return ErrStockEventCreateFailed
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SupplierDailyResetResult{ResetAt: now}, nil
}

func (s *SupplierStockService) AdminListSupplierCards(input AdminSupplierCardsInput) ([]models.CardSecret, int64, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	if input.SupplierID == 0 {
		return nil, 0, ErrSupplierInvalid
	}
	items, total, err := s.cardRepo.List(repository.CardSecretListFilter{
		ProductID:   input.ProductID,
		SKUID:       input.SKUID,
		SupplierID:  input.SupplierID,
		SourceType:  models.CardSecretSourceSupplier,
		Status:      strings.TrimSpace(input.Status),
		CreatedFrom: input.CreatedFrom,
		CreatedTo:   input.CreatedTo,
		Page:        input.Page,
		PageSize:    input.PageSize,
	})
	if err != nil {
		return nil, 0, ErrCardSecretFetchFailed
	}
	return items, total, nil
}

func (s *SupplierStockService) AdminListStockEvents(input AdminStockEventsInput) ([]models.StockEvent, int64, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	return s.eventRepo.List(repository.StockEventListFilter{
		SupplierID:  input.SupplierID,
		ProductID:   input.ProductID,
		SKUID:       input.SKUID,
		EventType:   input.EventType,
		CreatedFrom: input.CreatedFrom,
		CreatedTo:   input.CreatedTo,
		Page:        input.Page,
		PageSize:    input.PageSize,
	})
}

func (s *SupplierStockService) AdminProductSupplierStockSummary(productID uint) ([]ProductSupplierStockSummary, error) {
	if err := s.ensureSupplierStockFeatureEnabled(); err != nil {
		return nil, err
	}
	rows, err := s.cardRepo.CountSupplierContributions(productID)
	if err != nil {
		return nil, ErrCardSecretStatsFailed
	}
	bySupplier := make(map[uint]*ProductSupplierStockSummary)
	for _, row := range rows {
		item := bySupplier[row.SupplierID]
		if item == nil {
			item = &ProductSupplierStockSummary{SupplierID: row.SupplierID}
			bySupplier[row.SupplierID] = item
		}
		switch row.Status {
		case models.CardSecretStatusAvailable:
			item.Available = row.Total
		case models.CardSecretStatusReserved:
			item.Reserved = row.Total
		case models.CardSecretStatusUsed:
			item.Used = row.Total
		}
		item.Total += row.Total
	}
	result := make([]ProductSupplierStockSummary, 0, len(bySupplier))
	for _, item := range bySupplier {
		result = append(result, *item)
	}
	return result, nil
}

func (s *SupplierStockService) ensureSupplierStockFeatureEnabled() error {
	if s == nil || s.cfg == nil || !s.cfg.Features.SupplierPortalEnabled {
		return ErrSupplierFeatureDisabled
	}
	if s.batchRepo == nil {
		return ErrCardSecretBatchCreateFailed
	}
	return nil
}

func (s *SupplierStockService) ensureSupplierProductPermission(supplierID, productID uint) (*models.SupplierProductPermission, *models.Product, error) {
	if _, err := s.ensureActiveSupplier(supplierID); err != nil {
		return nil, nil, err
	}
	permission, err := s.supplierRepo.GetProductPermission(supplierID, productID)
	if err != nil {
		return nil, nil, err
	}
	if permission == nil {
		return nil, nil, ErrSupplierProductNotAuthorized
	}
	product, err := s.productRepo.GetAdminByID(strconv.FormatUint(uint64(productID), 10))
	if err != nil {
		return nil, nil, err
	}
	if product == nil {
		return nil, nil, ErrProductNotFound
	}
	return permission, product, nil
}

func (s *SupplierStockService) ensureActiveSupplier(supplierID uint) (*models.Supplier, error) {
	if supplierID == 0 {
		return nil, ErrSupplierInvalid
	}
	supplier, err := s.supplierRepo.GetByID(supplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(supplier.Status) != models.SupplierStatusActive {
		return nil, ErrSupplierNotActive
	}
	return supplier, nil
}

func (s *SupplierStockService) resolveSupplierStockSKU(productID, rawSKUID uint) (*models.ProductSKU, error) {
	if productID == 0 || s.productSKURepo == nil {
		return nil, ErrProductSKUInvalid
	}
	if rawSKUID > 0 {
		sku, err := s.productSKURepo.GetByID(rawSKUID)
		if err != nil {
			return nil, err
		}
		if sku == nil || sku.ProductID != productID || !sku.IsActive {
			return nil, ErrProductSKUInvalid
		}
		return sku, nil
	}
	defaultSKU, err := s.productSKURepo.GetByProductAndCode(productID, models.DefaultSKUCode)
	if err != nil && !strings.Contains(err.Error(), "invalid sku code") {
		return nil, err
	}
	if defaultSKU != nil && defaultSKU.IsActive {
		return defaultSKU, nil
	}
	skus, err := s.productSKURepo.ListByProduct(productID, true)
	if err != nil {
		return nil, err
	}
	if len(skus) == 1 {
		return &skus[0], nil
	}
	if len(skus) == 0 {
		return nil, ErrProductSKUInvalid
	}
	return nil, ErrProductSKURequired
}

func normalizeSupplierStockSecrets(values []string) ([]string, []string, error) {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	hashes := make([]string, 0, len(values))
	for _, value := range values {
		for _, line := range strings.Split(value, "\n") {
			secret := cardhash.Normalize(line)
			if secret == "" {
				continue
			}
			hash, ok := cardhash.Generate(secret)
			if !ok {
				continue
			}
			if _, exists := seen[hash]; exists {
				return nil, nil, ErrCardSecretDuplicate
			}
			seen[hash] = struct{}{}
			normalized = append(normalized, secret)
			hashes = append(hashes, hash)
		}
	}
	if len(normalized) == 0 {
		return nil, nil, ErrCardSecretInvalid
	}
	return normalized, hashes, nil
}

func isSupplierCardDeletable(card *models.CardSecret) bool {
	if card == nil {
		return false
	}
	return card.Status == models.CardSecretStatusAvailable &&
		card.OrderID == nil &&
		card.AfterSaleStatus == models.CardSecretAfterSaleStatusNone
}

func generateSupplierStockBatchNo(supplierID uint, now time.Time) string {
	if now.IsZero() {
		now = time.Now()
	}
	return fmt.Sprintf("SUPPLIER-%d-%s-%d", supplierID, now.UTC().Format("20060102150405"), now.UnixNano())
}

func (s *SupplierStockService) todayStatsStart(supplierID uint, now time.Time) time.Time {
	if s.resetRepo != nil {
		reset, err := s.resetRepo.GetLatest(supplierID)
		if err == nil && reset != nil && reset.ResetAt != nil && !reset.ResetAt.IsZero() {
			return *reset.ResetAt
		}
	}
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

func (s *SupplierStockService) countAfterSaleCards(supplierID, productID, skuID uint) (int64, error) {
	statuses := []string{
		models.CardSecretAfterSaleStatusReported,
		models.CardSecretAfterSaleStatusConfirmed,
		models.CardSecretAfterSaleStatusReplaced,
	}
	var total int64
	for _, status := range statuses {
		count, err := s.cardRepo.CountByFilter(repository.CardSecretListFilter{
			ProductID:       productID,
			SKUID:           skuID,
			SupplierID:      supplierID,
			SourceType:      models.CardSecretSourceSupplier,
			AfterSaleStatus: status,
		})
		if err != nil {
			return 0, err
		}
		total += count
	}
	return total, nil
}
