package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// StockEventListFilter filters stock audit events.
type StockEventListFilter struct {
	SupplierID  uint
	ProductID   uint
	SKUID       uint
	EventType   string
	ActorType   string
	ActorID     uint
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Page        int
	PageSize    int
}

// StockEventQuantity summarizes quantities by event type.
type StockEventQuantity struct {
	EventType string `gorm:"column:event_type"`
	Quantity  int64  `gorm:"column:quantity"`
}

// SupplierDailyResetRepository stores supplier daily reset checkpoints.
type SupplierDailyResetRepository interface {
	Upsert(reset *models.SupplierDailyReset) error
	GetLatest(supplierID uint) (*models.SupplierDailyReset, error)
	WithTx(tx *gorm.DB) SupplierDailyResetRepository
}

// StockEventRepository stores immutable stock audit events.
type StockEventRepository interface {
	Create(event *models.StockEvent) error
	CreateBatch(events []models.StockEvent) error
	List(filter StockEventListFilter) ([]models.StockEvent, int64, error)
	SumQuantities(filter StockEventListFilter, eventTypes []string) ([]StockEventQuantity, error)
	Transaction(fn func(tx *gorm.DB) error) error
	WithTx(tx *gorm.DB) StockEventRepository
}

type GormSupplierDailyResetRepository struct {
	BaseRepository
}

func NewSupplierDailyResetRepository(db *gorm.DB) *GormSupplierDailyResetRepository {
	return &GormSupplierDailyResetRepository{BaseRepository: BaseRepository{db: db}}
}

func (r *GormSupplierDailyResetRepository) WithTx(tx *gorm.DB) SupplierDailyResetRepository {
	if tx == nil {
		return r
	}
	return &GormSupplierDailyResetRepository{BaseRepository: BaseRepository{db: tx}}
}

func (r *GormSupplierDailyResetRepository) Upsert(reset *models.SupplierDailyReset) error {
	if reset == nil || reset.SupplierID == 0 || strings.TrimSpace(reset.ResetDate) == "" {
		return errors.New("invalid supplier daily reset")
	}
	now := time.Now()
	if reset.CreatedAt.IsZero() {
		reset.CreatedAt = now
	}
	reset.UpdatedAt = now
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "supplier_id"}, {Name: "reset_date"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"reset_at",
			"operator_id",
			"remark",
			"available_count",
			"imported_count",
			"used_count",
			"problem_count",
			"snapshot_json",
			"updated_at",
		}),
	}).Create(reset).Error
}

func (r *GormSupplierDailyResetRepository) GetLatest(supplierID uint) (*models.SupplierDailyReset, error) {
	if supplierID == 0 {
		return nil, nil
	}
	var reset models.SupplierDailyReset
	if err := r.db.Where("supplier_id = ?", supplierID).
		Order("reset_at DESC, id DESC").
		First(&reset).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &reset, nil
}

type GormStockEventRepository struct {
	BaseRepository
}

func NewStockEventRepository(db *gorm.DB) *GormStockEventRepository {
	return &GormStockEventRepository{BaseRepository: BaseRepository{db: db}}
}

func (r *GormStockEventRepository) WithTx(tx *gorm.DB) StockEventRepository {
	if tx == nil {
		return r
	}
	return &GormStockEventRepository{BaseRepository: BaseRepository{db: tx}}
}

func (r *GormStockEventRepository) Create(event *models.StockEvent) error {
	if event == nil {
		return errors.New("stock event is nil")
	}
	return r.db.Create(event).Error
}

func (r *GormStockEventRepository) CreateBatch(events []models.StockEvent) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.CreateInBatches(&events, 200).Error
}

func (r *GormStockEventRepository) List(filter StockEventListFilter) ([]models.StockEvent, int64, error) {
	query := r.buildListQuery(filter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, filter.Page, filter.PageSize)
	var events []models.StockEvent
	if err := query.Order("created_at DESC, id DESC").Find(&events).Error; err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

func (r *GormStockEventRepository) SumQuantities(filter StockEventListFilter, eventTypes []string) ([]StockEventQuantity, error) {
	query := r.buildListQuery(filter)
	if len(eventTypes) > 0 {
		query = query.Where("event_type IN ?", eventTypes)
	}
	var rows []StockEventQuantity
	if err := query.Select("event_type, COALESCE(SUM(quantity), 0) as quantity").
		Group("event_type").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *GormStockEventRepository) buildListQuery(filter StockEventListFilter) *gorm.DB {
	query := r.db.Model(&models.StockEvent{})
	if filter.SupplierID > 0 {
		query = query.Where("supplier_id = ?", filter.SupplierID)
	}
	if filter.ProductID > 0 {
		query = query.Where("product_id = ?", filter.ProductID)
	}
	if filter.SKUID > 0 {
		query = query.Where("sku_id = ?", filter.SKUID)
	}
	if eventType := strings.TrimSpace(filter.EventType); eventType != "" {
		query = query.Where("event_type = ?", eventType)
	}
	if actorType := strings.TrimSpace(filter.ActorType); actorType != "" {
		query = query.Where("actor_type = ?", actorType)
	}
	if filter.ActorID > 0 {
		query = query.Where("actor_id = ?", filter.ActorID)
	}
	if filter.CreatedFrom != nil {
		query = query.Where("created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		query = query.Where("created_at <= ?", *filter.CreatedTo)
	}
	return query
}
