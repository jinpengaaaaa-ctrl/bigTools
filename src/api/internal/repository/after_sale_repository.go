package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AfterSaleTicketListFilter filters after-sale tickets for each actor surface.
type AfterSaleTicketListFilter struct {
	UserID      uint
	SupplierID  uint
	ProductID   uint
	OrderNo     string
	CardHash    string
	Status      string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Page        int
	PageSize    int
}

// AfterSaleRepository stores tickets, messages, and status history.
type AfterSaleRepository interface {
	CreateTicket(ticket *models.AfterSaleTicket) error
	GetTicketByID(id uint) (*models.AfterSaleTicket, error)
	GetTicketByIDForUpdate(id uint) (*models.AfterSaleTicket, error)
	GetTicketByNo(ticketNo string) (*models.AfterSaleTicket, error)
	ListTickets(filter AfterSaleTicketListFilter) ([]models.AfterSaleTicket, int64, error)
	UpdateTicketFields(id uint, updates map[string]interface{}) error
	HasOpenTicketForOrderCard(orderID, cardSecretID uint) (bool, error)
	CreateMessage(message *models.AfterSaleMessage) error
	ListMessages(ticketID uint, visibilities []string) ([]models.AfterSaleMessage, error)
	CreateStatusHistory(history *models.AfterSaleStatusHistory) error
	ListStatusHistories(ticketID uint) ([]models.AfterSaleStatusHistory, error)
	Transaction(fn func(tx *gorm.DB) error) error
	WithTx(tx *gorm.DB) AfterSaleRepository
}

type GormAfterSaleRepository struct {
	BaseRepository
}

func NewAfterSaleRepository(db *gorm.DB) *GormAfterSaleRepository {
	return &GormAfterSaleRepository{BaseRepository: BaseRepository{db: db}}
}

func (r *GormAfterSaleRepository) WithTx(tx *gorm.DB) AfterSaleRepository {
	if tx == nil {
		return r
	}
	return &GormAfterSaleRepository{BaseRepository: BaseRepository{db: tx}}
}

func (r *GormAfterSaleRepository) CreateTicket(ticket *models.AfterSaleTicket) error {
	if ticket == nil {
		return errors.New("after-sale ticket is nil")
	}
	return r.db.Create(ticket).Error
}

func (r *GormAfterSaleRepository) GetTicketByID(id uint) (*models.AfterSaleTicket, error) {
	if id == 0 {
		return nil, nil
	}
	var ticket models.AfterSaleTicket
	if err := r.db.First(&ticket, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *GormAfterSaleRepository) GetTicketByIDForUpdate(id uint) (*models.AfterSaleTicket, error) {
	if id == 0 {
		return nil, nil
	}
	var ticket models.AfterSaleTicket
	if err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ticket, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *GormAfterSaleRepository) GetTicketByNo(ticketNo string) (*models.AfterSaleTicket, error) {
	ticketNo = strings.TrimSpace(ticketNo)
	if ticketNo == "" {
		return nil, nil
	}
	var ticket models.AfterSaleTicket
	if err := r.db.Where("ticket_no = ?", ticketNo).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *GormAfterSaleRepository) ListTickets(filter AfterSaleTicketListFilter) ([]models.AfterSaleTicket, int64, error) {
	query := r.buildTicketListQuery(filter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []models.AfterSaleTicket
	if err := applyPagination(query, filter.Page, filter.PageSize).
		Order("after_sale_tickets.created_at DESC, after_sale_tickets.id DESC").
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormAfterSaleRepository) buildTicketListQuery(filter AfterSaleTicketListFilter) *gorm.DB {
	query := r.db.Model(&models.AfterSaleTicket{})
	if filter.UserID > 0 {
		query = query.Where("after_sale_tickets.user_id = ?", filter.UserID)
	}
	if filter.SupplierID > 0 {
		query = query.Where("after_sale_tickets.supplier_id = ?", filter.SupplierID)
	}
	if filter.ProductID > 0 {
		query = query.Where("after_sale_tickets.product_id = ?", filter.ProductID)
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("after_sale_tickets.status = ?", status)
	}
	if cardHash := strings.TrimSpace(filter.CardHash); cardHash != "" {
		query = query.Where("after_sale_tickets.card_hash = ?", cardHash)
	}
	if orderNo := strings.TrimSpace(filter.OrderNo); orderNo != "" {
		query = query.Joins("JOIN orders ON orders.id = after_sale_tickets.order_id").
			Where("orders.order_no LIKE ?", "%"+orderNo+"%")
	}
	if filter.CreatedFrom != nil {
		query = query.Where("after_sale_tickets.created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		query = query.Where("after_sale_tickets.created_at <= ?", *filter.CreatedTo)
	}
	return query
}

func (r *GormAfterSaleRepository) UpdateTicketFields(id uint, updates map[string]interface{}) error {
	if id == 0 || len(updates) == 0 {
		return nil
	}
	return r.db.Model(&models.AfterSaleTicket{}).Where("id = ?", id).Updates(updates).Error
}

func (r *GormAfterSaleRepository) HasOpenTicketForOrderCard(orderID, cardSecretID uint) (bool, error) {
	if orderID == 0 || cardSecretID == 0 {
		return false, nil
	}
	openStatuses := []string{
		models.AfterSaleStatusPending,
		models.AfterSaleStatusProcessing,
		models.AfterSaleStatusWaitingUser,
		models.AfterSaleStatusWaitingSupplier,
		models.AfterSaleStatusSupplierResolved,
	}
	var count int64
	if err := r.db.Model(&models.AfterSaleTicket{}).
		Where("order_id = ? AND card_secret_id = ? AND status IN ?", orderID, cardSecretID, openStatuses).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormAfterSaleRepository) CreateMessage(message *models.AfterSaleMessage) error {
	if message == nil {
		return errors.New("after-sale message is nil")
	}
	return r.db.Create(message).Error
}

func (r *GormAfterSaleRepository) ListMessages(ticketID uint, visibilities []string) ([]models.AfterSaleMessage, error) {
	if ticketID == 0 {
		return []models.AfterSaleMessage{}, nil
	}
	query := r.db.Where("ticket_id = ?", ticketID)
	if len(visibilities) > 0 {
		query = query.Where("visibility IN ?", visibilities)
	}
	var items []models.AfterSaleMessage
	if err := query.Order("created_at ASC, id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormAfterSaleRepository) CreateStatusHistory(history *models.AfterSaleStatusHistory) error {
	if history == nil {
		return errors.New("after-sale status history is nil")
	}
	return r.db.Create(history).Error
}

func (r *GormAfterSaleRepository) ListStatusHistories(ticketID uint) ([]models.AfterSaleStatusHistory, error) {
	if ticketID == 0 {
		return []models.AfterSaleStatusHistory{}, nil
	}
	var items []models.AfterSaleStatusHistory
	if err := r.db.Where("ticket_id = ?", ticketID).Order("created_at ASC, id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
