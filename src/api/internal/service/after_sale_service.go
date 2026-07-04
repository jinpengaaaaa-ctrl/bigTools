package service

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/dujiao-next/internal/cardhash"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	AfterSaleActorUser     = "user"
	AfterSaleActorGuest    = "guest"
	AfterSaleActorAdmin    = "admin"
	AfterSaleActorSupplier = "supplier"
	AfterSaleActorSystem   = "system"

	afterSaleRecipientAdmin    = "admin"
	afterSaleRecipientSupplier = "supplier"
	afterSaleRecipientUser     = "user"

	AfterSaleNotificationCreated          = "after_sale_created"
	AfterSaleNotificationAssignedSupplier = "after_sale_assigned_supplier"
	AfterSaleNotificationAdminReply       = "after_sale_admin_reply"
	AfterSaleNotificationSupplierReply    = "after_sale_supplier_reply"
	AfterSaleNotificationSupplierResolved = "after_sale_supplier_resolved"
	AfterSaleNotificationClosed           = "after_sale_closed"
)

var afterSalePhonePattern = regexp.MustCompile(`^[0-9+\-\s]{6,24}$`)

// AfterSaleService coordinates tickets, card matching, status changes, and in-app notifications.
type AfterSaleService struct {
	cfg              *config.Config
	afterRepo        repository.AfterSaleRepository
	orderRepo        repository.OrderRepository
	cardRepo         repository.CardSecretRepository
	eventRepo        repository.StockEventRepository
	notificationRepo repository.InAppNotificationRepository
	adminRepo        repository.AdminRepository
	supplierRepo     repository.SupplierRepository
}

func NewAfterSaleService(
	cfg *config.Config,
	afterRepo repository.AfterSaleRepository,
	orderRepo repository.OrderRepository,
	cardRepo repository.CardSecretRepository,
	eventRepo repository.StockEventRepository,
	notificationRepo repository.InAppNotificationRepository,
	adminRepo repository.AdminRepository,
	supplierRepo repository.SupplierRepository,
) *AfterSaleService {
	return &AfterSaleService{
		cfg:              cfg,
		afterRepo:        afterRepo,
		orderRepo:        orderRepo,
		cardRepo:         cardRepo,
		eventRepo:        eventRepo,
		notificationRepo: notificationRepo,
		adminRepo:        adminRepo,
		supplierRepo:     supplierRepo,
	}
}

type AfterSaleCreateInput struct {
	UserID            uint
	OrderNo           string
	GuestEmail        string
	GuestPassword     string
	ProductID         uint
	SKUID             uint
	OrderItemID       uint
	CardSecret        string
	ContactQQ         string
	ContactWechat     string
	ContactPhone      string
	ContactEmail      string
	Reason            string
	Description       string
	DesiredResolution string
	RequestID         string
}

type AfterSaleListInput struct {
	UserID      uint
	SupplierID  uint
	ProductID   uint
	Status      string
	OrderNo     string
	CardSecret  string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Page        int
	PageSize    int
}

type AfterSaleMessageInput struct {
	TicketID    uint
	TicketNo    string
	ActorType   string
	ActorID     uint
	Content     string
	MessageType string
	Visibility  string
	RequestID   string
}

type AfterSaleStatusInput struct {
	TicketID  uint
	ActorType string
	ActorID   uint
	Status    string
	Remark    string
	RequestID string
}

type AfterSaleAssignSupplierInput struct {
	TicketID   uint
	SupplierID uint
	AdminID    uint
	Remark     string
	RequestID  string
}

type AfterSaleReplaceCardInput struct {
	TicketID          uint
	AdminID           uint
	ReplacementCardID uint
	Remark            string
	RequestID         string
}

type AfterSaleDetail struct {
	Ticket               *models.AfterSaleTicket
	Messages             []models.AfterSaleMessage
	History              []models.AfterSaleStatusHistory
	Card                 *models.CardSecret
	CanHandle            bool
	HandleDisabledReason string
}

type afterSaleOrderItemRef struct {
	OrderID uint
	Item    models.OrderItem
}

func (s *AfterSaleService) CreateTicket(input AfterSaleCreateInput) (*models.AfterSaleTicket, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	input.OrderNo = strings.TrimSpace(input.OrderNo)
	input.Reason = strings.TrimSpace(input.Reason)
	input.Description = strings.TrimSpace(input.Description)
	if input.OrderNo == "" || input.ProductID == 0 || input.Reason == "" || input.Description == "" {
		return nil, ErrAfterSaleInvalid
	}
	contact, err := validateAfterSaleContact(input)
	if err != nil {
		return nil, err
	}
	normalizedSecret := cardhash.Normalize(input.CardSecret)
	cardHash, ok := cardhash.Generate(normalizedSecret)
	if !ok {
		return nil, ErrCardSecretInvalid
	}

	order, reporterType, err := s.resolveAfterSaleOrder(input)
	if err != nil {
		return nil, err
	}
	itemRef, ok := findAfterSaleOrderItem(order, input.OrderItemID, input.ProductID, input.SKUID)
	if !ok {
		return nil, ErrAfterSaleCardMismatch
	}
	card, err := s.cardRepo.GetSoldByOrderProductHash(itemRef.OrderID, input.ProductID, itemRef.Item.SKUID, cardHash, normalizedSecret)
	if err != nil {
		return nil, ErrCardSecretFetchFailed
	}
	if card == nil {
		return nil, ErrAfterSaleCardMismatch
	}
	hasOpen, err := s.afterRepo.HasOpenTicketForOrderCard(itemRef.OrderID, card.ID)
	if err != nil {
		return nil, ErrAfterSaleCreateFailed
	}
	if hasOpen {
		return nil, ErrAfterSaleDuplicateOpen
	}

	now := time.Now()
	ticket := &models.AfterSaleTicket{
		TicketNo:          newAfterSaleTicketNo(now),
		ReporterType:      reporterType,
		OrderID:           itemRef.OrderID,
		OrderItemID:       itemRef.Item.ID,
		ProductID:         input.ProductID,
		SKUID:             itemRef.Item.SKUID,
		CardSecretID:      uintPtr(card.ID),
		CardHash:          cardHash,
		Status:            models.AfterSaleStatusPending,
		Reason:            input.Reason,
		Description:       input.Description,
		DesiredResolution: strings.TrimSpace(input.DesiredResolution),
		ContactJSON:       contact,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if input.UserID > 0 {
		ticket.UserID = uintPtr(input.UserID)
	}
	if card.SupplierID != nil && *card.SupplierID > 0 && s.canSupplierHandleAfterSale(*card.SupplierID, input.ProductID) {
		ticket.SupplierID = uintPtr(*card.SupplierID)
		ticket.Status = models.AfterSaleStatusWaitingSupplier
	}

	err = s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		cardRepo := s.cardRepo.WithTx(tx)
		notificationRepo := s.notificationRepo.WithTx(tx)
		if err := afterRepo.CreateTicket(ticket); err != nil {
			return ErrAfterSaleCreateFailed
		}
		adminNotifications, err := s.buildAdminNotifications(ticket, s.adminRepoWithTx(tx), AfterSaleNotificationCreated, "新的售后工单", "有新的售后工单需要处理")
		if err != nil {
			return err
		}
		if err := cardRepo.UpdateFields(card.ID, map[string]interface{}{
			"after_sale_status": models.CardSecretAfterSaleStatusReported,
			"updated_at":        now,
		}); err != nil {
			return ErrCardSecretUpdateFailed
		}
		if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, "", ticket.Status, ticket.ReporterType, actorIDForReporter(input), input.RequestID, "after-sale created", nil, now)); err != nil {
			return ErrAfterSaleCreateFailed
		}
		if err := afterRepo.CreateMessage(&models.AfterSaleMessage{
			TicketID:        ticket.ID,
			ActorType:       ticket.ReporterType,
			ActorID:         actorIDForReporter(input),
			MessageType:     models.AfterSaleMessageTypeUser,
			Visibility:      models.AfterSaleVisibilityPublic,
			Content:         ticket.Description,
			AttachmentsJSON: models.JSON{},
			CreatedAt:       now,
		}); err != nil {
			return ErrAfterSaleCreateFailed
		}
		if err := notificationRepo.CreateBatch(adminNotifications); err != nil {
			return ErrAfterSaleCreateFailed
		}
		if ticket.SupplierID != nil {
			item := newAfterSaleNotification(afterSaleRecipientSupplier, *ticket.SupplierID, AfterSaleNotificationCreated, ticket.ID, "新的售后工单", "有售后工单需要供货端处理")
			if err := notificationRepo.Create(&item); err != nil {
				return ErrAfterSaleCreateFailed
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func (s *AfterSaleService) GetTicketForUser(ticketNo string, userID uint) (*AfterSaleDetail, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByNo(ticketNo)
	if err != nil {
		return nil, ErrAfterSaleNotFound
	}
	if ticket == nil || ticket.UserID == nil || *ticket.UserID != userID {
		return nil, ErrAfterSaleNotFound
	}
	return s.buildAfterSaleDetail(ticket, []string{models.AfterSaleVisibilityPublic})
}

func (s *AfterSaleService) GetTicketForGuest(ticketNo, orderNo, email, password string) (*AfterSaleDetail, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	order, err := s.orderRepo.GetAnyByOrderNoAndGuest(strings.TrimSpace(orderNo), strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(password))
	if err != nil || order == nil {
		return nil, ErrAfterSaleNotFound
	}
	ticket, err := s.afterRepo.GetTicketByNo(ticketNo)
	if err != nil {
		return nil, ErrAfterSaleNotFound
	}
	if ticket == nil || !orderTreeContainsOrderID(order, ticket.OrderID) || ticket.ReporterType != AfterSaleActorGuest {
		return nil, ErrAfterSaleNotFound
	}
	return s.buildAfterSaleDetail(ticket, []string{models.AfterSaleVisibilityPublic})
}

func (s *AfterSaleService) GetTicketForAdmin(ticketID uint) (*AfterSaleDetail, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByID(ticketID)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	return s.buildAfterSaleDetail(ticket, nil)
}

func (s *AfterSaleService) GetTicketForSupplier(ticketID, supplierID uint) (*AfterSaleDetail, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	if _, err := s.ensureActiveSupplier(supplierID); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByID(ticketID)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	card, err := s.loadTicketCard(ticket)
	if err != nil {
		return nil, err
	}
	if !supplierCanViewAfterSaleTicket(ticket, card, supplierID) {
		return nil, ErrAfterSaleForbidden
	}
	canHandle, disabledReason, err := s.supplierTicketHandleState(ticket, supplierID)
	if err != nil {
		return nil, err
	}
	detail, err := s.buildAfterSaleDetail(ticket, []string{models.AfterSaleVisibilitySupplier})
	if err != nil {
		return nil, err
	}
	detail.Card = card
	detail.CanHandle = canHandle
	detail.HandleDisabledReason = disabledReason
	return detail, nil
}

func (s *AfterSaleService) ListForAdmin(input AfterSaleListInput) ([]models.AfterSaleTicket, int64, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	cardHash := ""
	if strings.TrimSpace(input.CardSecret) != "" {
		if hash, ok := cardhash.Generate(input.CardSecret); ok {
			cardHash = hash
		}
	}
	return s.afterRepo.ListTickets(repository.AfterSaleTicketListFilter{
		ProductID:   input.ProductID,
		SupplierID:  input.SupplierID,
		OrderNo:     input.OrderNo,
		CardHash:    cardHash,
		Status:      input.Status,
		CreatedFrom: input.CreatedFrom,
		CreatedTo:   input.CreatedTo,
		Page:        input.Page,
		PageSize:    input.PageSize,
	})
}

func (s *AfterSaleService) ListForSupplier(input AfterSaleListInput) ([]models.AfterSaleTicket, int64, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, 0, err
	}
	if _, err := s.ensureActiveSupplier(input.SupplierID); err != nil {
		return nil, 0, err
	}
	if input.ProductID > 0 {
		if _, err := s.ensureSupplierAfterSalePermission(input.SupplierID, input.ProductID); err != nil {
			return nil, 0, err
		}
	}
	return s.afterRepo.ListTickets(repository.AfterSaleTicketListFilter{
		SupplierID:  input.SupplierID,
		ProductID:   input.ProductID,
		Status:      input.Status,
		CreatedFrom: input.CreatedFrom,
		CreatedTo:   input.CreatedTo,
		Page:        input.Page,
		PageSize:    input.PageSize,
	})
}

func (s *AfterSaleService) AddUserMessage(input AfterSaleMessageInput) (*models.AfterSaleMessage, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByNo(input.TicketNo)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	if ticket.UserID == nil || *ticket.UserID != input.ActorID {
		return nil, ErrAfterSaleForbidden
	}
	return s.createMessageAndMaybeStatus(input, ticket, models.AfterSaleVisibilityPublic, models.AfterSaleMessageTypeUser, "")
}

func (s *AfterSaleService) AddGuestMessage(input AfterSaleMessageInput, orderNo, email, password string) (*models.AfterSaleMessage, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	order, err := s.orderRepo.GetAnyByOrderNoAndGuest(strings.TrimSpace(orderNo), strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(password))
	if err != nil || order == nil {
		return nil, ErrAfterSaleNotFound
	}
	ticket, err := s.afterRepo.GetTicketByNo(input.TicketNo)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	if ticket.ReporterType != AfterSaleActorGuest || !orderTreeContainsOrderID(order, ticket.OrderID) {
		return nil, ErrAfterSaleForbidden
	}
	input.ActorType = AfterSaleActorGuest
	input.ActorID = 0
	return s.createMessageAndMaybeStatus(input, ticket, models.AfterSaleVisibilityPublic, models.AfterSaleMessageTypeUser, "")
}

func (s *AfterSaleService) AddAdminMessage(input AfterSaleMessageInput) (*models.AfterSaleMessage, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByID(input.TicketID)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	visibility := strings.TrimSpace(input.Visibility)
	messageType := strings.TrimSpace(input.MessageType)
	switch visibility {
	case models.AfterSaleVisibilityInternal:
		messageType = models.AfterSaleMessageTypeInternal
	case models.AfterSaleVisibilitySupplier:
		messageType = models.AfterSaleMessageTypeAdmin
	case "", models.AfterSaleVisibilityPublic:
		visibility = models.AfterSaleVisibilityPublic
		messageType = models.AfterSaleMessageTypeAdmin
	default:
		return nil, ErrAfterSaleMessageInvalid
	}
	return s.createMessageAndMaybeStatus(input, ticket, visibility, messageType, AfterSaleNotificationAdminReply)
}

func (s *AfterSaleService) AddSupplierMessage(input AfterSaleMessageInput) (*models.AfterSaleMessage, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	if _, err := s.ensureActiveSupplier(input.ActorID); err != nil {
		return nil, err
	}
	ticket, err := s.afterRepo.GetTicketByID(input.TicketID)
	if err != nil || ticket == nil {
		return nil, ErrAfterSaleNotFound
	}
	if ticket.SupplierID == nil || *ticket.SupplierID != input.ActorID {
		return nil, ErrAfterSaleForbidden
	}
	if _, err := s.ensureSupplierAfterSalePermission(input.ActorID, ticket.ProductID); err != nil {
		return nil, err
	}
	return s.createMessageAndMaybeStatus(input, ticket, models.AfterSaleVisibilitySupplier, models.AfterSaleMessageTypeSupplier, AfterSaleNotificationSupplierReply)
}

func (s *AfterSaleService) UpdateStatus(input AfterSaleStatusInput) (*models.AfterSaleTicket, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	if !isValidAfterSaleStatus(input.Status) {
		return nil, ErrAfterSaleStatusInvalid
	}
	var updated *models.AfterSaleTicket
	now := time.Now()
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		ticket, err := afterRepo.GetTicketByIDForUpdate(input.TicketID)
		if err != nil || ticket == nil {
			return ErrAfterSaleNotFound
		}
		if !canTransitionAfterSaleStatus(ticket.Status, input.Status) {
			return ErrAfterSaleStatusInvalid
		}
		updates := map[string]interface{}{
			"status":     input.Status,
			"updated_at": now,
		}
		if input.Status == models.AfterSaleStatusResolved {
			updates["resolved_at"] = now
		}
		if input.Status == models.AfterSaleStatusClosed {
			updates["closed_at"] = now
		}
		if err := afterRepo.UpdateTicketFields(ticket.ID, updates); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, ticket.Status, input.Status, input.ActorType, input.ActorID, input.RequestID, input.Remark, nil, now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		ticket.Status = input.Status
		ticket.UpdatedAt = now
		if input.Status == models.AfterSaleStatusResolved {
			ticket.ResolvedAt = &now
		}
		if input.Status == models.AfterSaleStatusClosed {
			ticket.ClosedAt = &now
		}
		updated = ticket
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *AfterSaleService) AssignSupplier(input AfterSaleAssignSupplierInput) (*models.AfterSaleTicket, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	if _, err := s.ensureActiveSupplier(input.SupplierID); err != nil {
		return nil, err
	}
	var updated *models.AfterSaleTicket
	now := time.Now()
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		notificationRepo := s.notificationRepo.WithTx(tx)
		ticket, err := afterRepo.GetTicketByIDForUpdate(input.TicketID)
		if err != nil || ticket == nil {
			return ErrAfterSaleNotFound
		}
		if isTerminalAfterSaleStatus(ticket.Status) {
			return ErrAfterSaleStatusInvalid
		}
		if _, err := s.ensureSupplierAfterSalePermissionWithRepo(s.supplierRepoWithTx(tx), input.SupplierID, ticket.ProductID); err != nil {
			return err
		}
		updates := map[string]interface{}{
			"supplier_id": input.SupplierID,
			"status":      models.AfterSaleStatusWaitingSupplier,
			"updated_at":  now,
		}
		if err := afterRepo.UpdateTicketFields(ticket.ID, updates); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, ticket.Status, models.AfterSaleStatusWaitingSupplier, AfterSaleActorAdmin, input.AdminID, input.RequestID, input.Remark, models.JSON{"supplier_id": input.SupplierID}, now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		item := newAfterSaleNotification(afterSaleRecipientSupplier, input.SupplierID, AfterSaleNotificationAssignedSupplier, ticket.ID, "售后工单已指派", "有售后工单已指派给你处理")
		if err := notificationRepo.Create(&item); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		ticket.SupplierID = uintPtr(input.SupplierID)
		ticket.Status = models.AfterSaleStatusWaitingSupplier
		updated = ticket
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *AfterSaleService) MarkProblemCard(input AfterSaleStatusInput) (*models.AfterSaleTicket, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	var updated *models.AfterSaleTicket
	now := time.Now()
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		cardRepo := s.cardRepo.WithTx(tx)
		eventRepo := s.eventRepo.WithTx(tx)
		ticket, err := afterRepo.GetTicketByIDForUpdate(input.TicketID)
		if err != nil || ticket == nil {
			return ErrAfterSaleNotFound
		}
		if ticket.CardSecretID == nil {
			return ErrCardSecretInvalid
		}
		card, err := cardRepo.GetByIDForUpdate(*ticket.CardSecretID)
		if err != nil || card == nil || card.OrderID == nil || *card.OrderID != ticket.OrderID {
			return ErrCardSecretInvalid
		}
		if err := cardRepo.UpdateFields(card.ID, map[string]interface{}{
			"problem_status":    models.CardSecretProblemStatusConfirmed,
			"after_sale_status": models.CardSecretAfterSaleStatusConfirmed,
			"updated_at":        now,
		}); err != nil {
			return ErrCardSecretUpdateFailed
		}
		cardID := card.ID
		if err := eventRepo.Create(&models.StockEvent{
			SupplierID:   card.SupplierID,
			ProductID:    card.ProductID,
			SKUID:        card.SKUID,
			CardSecretID: &cardID,
			EventType:    models.StockEventTypeMarkProblem,
			Quantity:     1,
			ActorType:    AfterSaleActorAdmin,
			ActorID:      input.ActorID,
			RequestID:    strings.TrimSpace(input.RequestID),
			DetailJSON:   models.JSON{"ticket_id": ticket.ID},
			CreatedAt:    now,
		}); err != nil {
			return ErrStockEventCreateFailed
		}
		newStatus := models.AfterSaleStatusProcessing
		if ticket.Status == models.AfterSaleStatusPending || ticket.Status == models.AfterSaleStatusWaitingSupplier {
			if err := afterRepo.UpdateTicketFields(ticket.ID, map[string]interface{}{"status": newStatus, "updated_at": now}); err != nil {
				return ErrAfterSaleUpdateFailed
			}
			if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, ticket.Status, newStatus, AfterSaleActorAdmin, input.ActorID, input.RequestID, input.Remark, nil, now)); err != nil {
				return ErrAfterSaleUpdateFailed
			}
			ticket.Status = newStatus
		}
		if err := afterRepo.CreateMessage(systemAfterSaleMessage(ticket.ID, "问题卡已标记", now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		updated = ticket
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *AfterSaleService) ReplaceCard(input AfterSaleReplaceCardInput) (*models.CardSecret, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	var replacement *models.CardSecret
	now := time.Now()
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		cardRepo := s.cardRepo.WithTx(tx)
		eventRepo := s.eventRepo.WithTx(tx)
		ticket, err := afterRepo.GetTicketByIDForUpdate(input.TicketID)
		if err != nil || ticket == nil {
			return ErrAfterSaleNotFound
		}
		if ticket.CardSecretID == nil {
			return ErrCardSecretInvalid
		}
		original, err := cardRepo.GetByIDForUpdate(*ticket.CardSecretID)
		if err != nil || original == nil {
			return ErrCardSecretInvalid
		}
		next, err := cardRepo.GetByIDForUpdate(input.ReplacementCardID)
		if err != nil || next == nil {
			return ErrAfterSaleReplacementInvalid
		}
		if !isReplacementCardAllowed(ticket, next) {
			return ErrAfterSaleReplacementInvalid
		}
		if err := cardRepo.UpdateFields(original.ID, map[string]interface{}{
			"problem_status":      models.CardSecretProblemStatusConfirmed,
			"after_sale_status":   models.CardSecretAfterSaleStatusReplaced,
			"replaced_by_card_id": next.ID,
			"updated_at":          now,
		}); err != nil {
			return ErrCardSecretUpdateFailed
		}
		if err := cardRepo.UpdateFields(next.ID, map[string]interface{}{
			"status":                  models.CardSecretStatusUsed,
			"order_id":                ticket.OrderID,
			"used_at":                 now,
			"replacement_for_card_id": original.ID,
			"updated_at":              now,
		}); err != nil {
			return ErrCardSecretUpdateFailed
		}
		originalID := original.ID
		nextID := next.ID
		if err := eventRepo.CreateBatch([]models.StockEvent{
			{
				SupplierID:   original.SupplierID,
				ProductID:    original.ProductID,
				SKUID:        original.SKUID,
				CardSecretID: &originalID,
				EventType:    models.StockEventTypeReplace,
				Quantity:     1,
				ActorType:    AfterSaleActorAdmin,
				ActorID:      input.AdminID,
				RequestID:    strings.TrimSpace(input.RequestID),
				DetailJSON:   models.JSON{"ticket_id": ticket.ID, "role": "original"},
				CreatedAt:    now,
			},
			{
				SupplierID:   next.SupplierID,
				ProductID:    next.ProductID,
				SKUID:        next.SKUID,
				CardSecretID: &nextID,
				EventType:    models.StockEventTypeReplace,
				Quantity:     1,
				ActorType:    AfterSaleActorAdmin,
				ActorID:      input.AdminID,
				RequestID:    strings.TrimSpace(input.RequestID),
				DetailJSON:   models.JSON{"ticket_id": ticket.ID, "role": "replacement"},
				CreatedAt:    now,
			},
		}); err != nil {
			return ErrStockEventCreateFailed
		}
		if err := afterRepo.UpdateTicketFields(ticket.ID, map[string]interface{}{
			"status":      models.AfterSaleStatusResolved,
			"resolved_at": now,
			"updated_at":  now,
		}); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, ticket.Status, models.AfterSaleStatusResolved, AfterSaleActorAdmin, input.AdminID, input.RequestID, input.Remark, models.JSON{"replacement_card_id": next.ID}, now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.CreateMessage(systemAfterSaleMessage(ticket.ID, "售后已完成换卡处理", now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		replacement = next
		replacement.Status = models.CardSecretStatusUsed
		replacement.OrderID = uintPtr(ticket.OrderID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return replacement, nil
}

func (s *AfterSaleService) SupplierMarkResolved(input AfterSaleMessageInput) (*models.AfterSaleTicket, error) {
	if err := s.ensureAfterSaleFeatureEnabled(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Content) == "" {
		return nil, ErrAfterSaleMessageInvalid
	}
	var updated *models.AfterSaleTicket
	now := time.Now()
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		notificationRepo := s.notificationRepo.WithTx(tx)
		ticket, err := afterRepo.GetTicketByIDForUpdate(input.TicketID)
		if err != nil || ticket == nil {
			return ErrAfterSaleNotFound
		}
		if ticket.SupplierID == nil || *ticket.SupplierID != input.ActorID {
			return ErrAfterSaleForbidden
		}
		if _, err := s.ensureSupplierAfterSalePermissionWithRepo(s.supplierRepoWithTx(tx), input.ActorID, ticket.ProductID); err != nil {
			return err
		}
		if isTerminalAfterSaleStatus(ticket.Status) {
			return ErrAfterSaleStatusInvalid
		}
		if err := afterRepo.CreateMessage(&models.AfterSaleMessage{
			TicketID:        ticket.ID,
			ActorType:       AfterSaleActorSupplier,
			ActorID:         input.ActorID,
			MessageType:     models.AfterSaleMessageTypeSupplier,
			Visibility:      models.AfterSaleVisibilitySupplier,
			Content:         strings.TrimSpace(input.Content),
			AttachmentsJSON: models.JSON{},
			CreatedAt:       now,
		}); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.UpdateTicketFields(ticket.ID, map[string]interface{}{"status": models.AfterSaleStatusSupplierResolved, "updated_at": now}); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if err := afterRepo.CreateStatusHistory(newAfterSaleHistory(ticket.ID, ticket.Status, models.AfterSaleStatusSupplierResolved, AfterSaleActorSupplier, input.ActorID, input.RequestID, "supplier resolved", nil, now)); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		adminNotifications, err := s.buildAdminNotifications(ticket, s.adminRepoWithTx(tx), AfterSaleNotificationSupplierResolved, "供货端已处理售后", "供货端已提交售后处理结果")
		if err != nil {
			return err
		}
		if err := notificationRepo.CreateBatch(adminNotifications); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		ticket.Status = models.AfterSaleStatusSupplierResolved
		updated = ticket
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *AfterSaleService) CloseTicket(input AfterSaleStatusInput) (*models.AfterSaleTicket, error) {
	input.Status = models.AfterSaleStatusClosed
	ticket, err := s.UpdateStatus(input)
	if err != nil {
		return nil, err
	}
	if ticket != nil && ticket.UserID != nil {
		item := newAfterSaleNotification(afterSaleRecipientUser, *ticket.UserID, AfterSaleNotificationClosed, ticket.ID, "售后工单已关闭", "你的售后工单已关闭")
		_ = s.notificationRepo.Create(&item)
	}
	return ticket, nil
}

func (s *AfterSaleService) buildAfterSaleDetail(ticket *models.AfterSaleTicket, visibilities []string) (*AfterSaleDetail, error) {
	messages, err := s.afterRepo.ListMessages(ticket.ID, visibilities)
	if err != nil {
		return nil, ErrAfterSaleNotFound
	}
	history, err := s.afterRepo.ListStatusHistories(ticket.ID)
	if err != nil {
		return nil, ErrAfterSaleNotFound
	}
	return &AfterSaleDetail{Ticket: ticket, Messages: messages, History: history}, nil
}

func (s *AfterSaleService) loadTicketCard(ticket *models.AfterSaleTicket) (*models.CardSecret, error) {
	if ticket == nil || ticket.CardSecretID == nil || *ticket.CardSecretID == 0 {
		return nil, nil
	}
	card, err := s.cardRepo.GetByID(*ticket.CardSecretID)
	if err != nil {
		return nil, ErrCardSecretFetchFailed
	}
	return card, nil
}

func supplierCanViewAfterSaleTicket(ticket *models.AfterSaleTicket, card *models.CardSecret, supplierID uint) bool {
	if ticket == nil || supplierID == 0 {
		return false
	}
	if ticket.SupplierID != nil && *ticket.SupplierID == supplierID {
		return true
	}
	return card != nil && card.SupplierID != nil && *card.SupplierID == supplierID
}

func (s *AfterSaleService) supplierTicketHandleState(ticket *models.AfterSaleTicket, supplierID uint) (bool, string, error) {
	if ticket == nil || supplierID == 0 {
		return false, "not_assigned", nil
	}
	if ticket.SupplierID == nil || *ticket.SupplierID != supplierID {
		return false, "not_assigned", nil
	}
	permission, err := s.ensureSupplierAfterSalePermission(supplierID, ticket.ProductID)
	if err != nil {
		if errors.Is(err, ErrSupplierPermissionDenied) {
			return false, "missing_after_sale_permission", nil
		}
		return false, "", err
	}
	if permission == nil || !permission.CanHandleAfterSale {
		return false, "missing_after_sale_permission", nil
	}
	return true, "", nil
}

func (s *AfterSaleService) createMessageAndMaybeStatus(input AfterSaleMessageInput, ticket *models.AfterSaleTicket, visibility, messageType, notificationType string) (*models.AfterSaleMessage, error) {
	content := strings.TrimSpace(input.Content)
	if content == "" || ticket == nil {
		return nil, ErrAfterSaleMessageInvalid
	}
	now := time.Now()
	message := &models.AfterSaleMessage{
		TicketID:        ticket.ID,
		ActorType:       input.ActorType,
		ActorID:         input.ActorID,
		MessageType:     messageType,
		Visibility:      visibility,
		Content:         content,
		AttachmentsJSON: models.JSON{},
		CreatedAt:       now,
	}
	err := s.afterRepo.Transaction(func(tx *gorm.DB) error {
		afterRepo := s.afterRepo.WithTx(tx)
		notificationRepo := s.notificationRepo.WithTx(tx)
		if err := afterRepo.CreateMessage(message); err != nil {
			return ErrAfterSaleUpdateFailed
		}
		if notificationType == AfterSaleNotificationAdminReply && visibility == models.AfterSaleVisibilityPublic && ticket.UserID != nil {
			item := newAfterSaleNotification(afterSaleRecipientUser, *ticket.UserID, notificationType, ticket.ID, "售后有新回复", "管理员已回复你的售后工单")
			if err := notificationRepo.Create(&item); err != nil {
				return ErrAfterSaleUpdateFailed
			}
		}
		if notificationType == AfterSaleNotificationAdminReply && visibility == models.AfterSaleVisibilitySupplier && ticket.SupplierID != nil {
			item := newAfterSaleNotification(afterSaleRecipientSupplier, *ticket.SupplierID, notificationType, ticket.ID, "售后有新留言", "管理员给供货端留下售后处理说明")
			if err := notificationRepo.Create(&item); err != nil {
				return ErrAfterSaleUpdateFailed
			}
		}
		if notificationType == AfterSaleNotificationSupplierReply {
			adminNotifications, err := s.buildAdminNotifications(ticket, s.adminRepoWithTx(tx), notificationType, "供货端回复售后", "供货端已回复售后工单")
			if err != nil {
				return err
			}
			if err := notificationRepo.CreateBatch(adminNotifications); err != nil {
				return ErrAfterSaleUpdateFailed
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return message, nil
}

func (s *AfterSaleService) resolveAfterSaleOrder(input AfterSaleCreateInput) (*models.Order, string, error) {
	if input.UserID > 0 {
		order, err := s.orderRepo.GetAnyByOrderNoAndUser(input.OrderNo, input.UserID)
		if err != nil {
			return nil, "", ErrOrderFetchFailed
		}
		if order == nil {
			return nil, "", ErrOrderNotFound
		}
		return order, AfterSaleActorUser, nil
	}
	email := strings.ToLower(strings.TrimSpace(input.GuestEmail))
	password := strings.TrimSpace(input.GuestPassword)
	if email == "" || password == "" {
		return nil, "", ErrGuestPasswordRequired
	}
	order, err := s.orderRepo.GetAnyByOrderNoAndGuest(input.OrderNo, email, password)
	if err != nil {
		return nil, "", ErrOrderFetchFailed
	}
	if order == nil {
		return nil, "", ErrGuestOrderNotFound
	}
	return order, AfterSaleActorGuest, nil
}

func findAfterSaleOrderItem(order *models.Order, orderItemID, productID, skuID uint) (afterSaleOrderItemRef, bool) {
	for _, ref := range flattenAfterSaleOrderItems(order) {
		if orderItemID > 0 && ref.Item.ID != orderItemID {
			continue
		}
		if ref.Item.ProductID != productID {
			continue
		}
		if skuID > 0 && ref.Item.SKUID != skuID {
			continue
		}
		return ref, true
	}
	return afterSaleOrderItemRef{}, false
}

func flattenAfterSaleOrderItems(order *models.Order) []afterSaleOrderItemRef {
	if order == nil {
		return []afterSaleOrderItemRef{}
	}
	items := make([]afterSaleOrderItemRef, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, afterSaleOrderItemRef{OrderID: order.ID, Item: item})
	}
	for _, child := range order.Children {
		for _, item := range child.Items {
			items = append(items, afterSaleOrderItemRef{OrderID: child.ID, Item: item})
		}
	}
	return items
}

func orderTreeContainsOrderID(order *models.Order, orderID uint) bool {
	if order == nil {
		return false
	}
	if order.ID == orderID {
		return true
	}
	for _, child := range order.Children {
		if child.ID == orderID {
			return true
		}
	}
	return false
}

func validateAfterSaleContact(input AfterSaleCreateInput) (models.JSON, error) {
	contact := models.JSON{}
	if qq := strings.TrimSpace(input.ContactQQ); qq != "" {
		contact["qq"] = qq
	}
	if wechat := strings.TrimSpace(input.ContactWechat); wechat != "" {
		contact["wechat"] = wechat
	}
	if phone := strings.TrimSpace(input.ContactPhone); phone != "" {
		if !afterSalePhonePattern.MatchString(phone) {
			return nil, ErrAfterSaleContactInvalid
		}
		contact["phone"] = phone
	}
	if email := strings.ToLower(strings.TrimSpace(input.ContactEmail)); email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, ErrAfterSaleContactInvalid
		}
		contact["email"] = email
	}
	if len(contact) == 0 {
		return nil, ErrAfterSaleContactInvalid
	}
	return contact, nil
}

func (s *AfterSaleService) ensureAfterSaleFeatureEnabled() error {
	if s == nil || s.cfg == nil || !s.cfg.Features.AfterSaleEnabled {
		return ErrAfterSaleFeatureDisabled
	}
	return nil
}

func (s *AfterSaleService) ensureActiveSupplier(supplierID uint) (*models.Supplier, error) {
	return s.ensureActiveSupplierWithRepo(s.supplierRepo, supplierID)
}

func (s *AfterSaleService) ensureActiveSupplierWithRepo(supplierRepo repository.SupplierRepository, supplierID uint) (*models.Supplier, error) {
	if supplierID == 0 || supplierRepo == nil {
		return nil, ErrSupplierInvalid
	}
	supplier, err := supplierRepo.GetByID(supplierID)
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

func (s *AfterSaleService) ensureSupplierAfterSalePermission(supplierID, productID uint) (*models.SupplierProductPermission, error) {
	return s.ensureSupplierAfterSalePermissionWithRepo(s.supplierRepo, supplierID, productID)
}

func (s *AfterSaleService) ensureSupplierAfterSalePermissionWithRepo(supplierRepo repository.SupplierRepository, supplierID, productID uint) (*models.SupplierProductPermission, error) {
	if _, err := s.ensureActiveSupplierWithRepo(supplierRepo, supplierID); err != nil {
		return nil, err
	}
	if productID == 0 || supplierRepo == nil {
		return nil, ErrSupplierPermissionDenied
	}
	permission, err := supplierRepo.GetProductPermission(supplierID, productID)
	if err != nil {
		return nil, err
	}
	if permission == nil || !permission.CanHandleAfterSale {
		return nil, ErrSupplierPermissionDenied
	}
	return permission, nil
}

func (s *AfterSaleService) canSupplierHandleAfterSale(supplierID, productID uint) bool {
	_, err := s.ensureSupplierAfterSalePermission(supplierID, productID)
	return err == nil
}

func (s *AfterSaleService) adminRepoWithTx(tx *gorm.DB) repository.AdminRepository {
	if s.adminRepo == nil {
		return nil
	}
	return s.adminRepo.WithTx(tx)
}

func (s *AfterSaleService) supplierRepoWithTx(tx *gorm.DB) repository.SupplierRepository {
	if s.supplierRepo == nil {
		return nil
	}
	return s.supplierRepo.WithTx(tx)
}

func (s *AfterSaleService) buildAdminNotifications(ticket *models.AfterSaleTicket, adminRepo repository.AdminRepository, eventType, title, body string) ([]models.InAppNotification, error) {
	if adminRepo == nil {
		return []models.InAppNotification{}, nil
	}
	admins, err := adminRepo.List()
	if err != nil {
		return nil, err
	}
	items := make([]models.InAppNotification, 0, len(admins))
	for _, admin := range admins {
		items = append(items, newAfterSaleNotification(afterSaleRecipientAdmin, admin.ID, eventType, ticket.ID, title, body))
	}
	return items, nil
}

func newAfterSaleNotification(recipientType string, recipientID uint, eventType string, ticketID uint, title, body string) models.InAppNotification {
	return models.InAppNotification{
		RecipientType: recipientType,
		RecipientID:   recipientID,
		EventType:     eventType,
		BizType:       "after_sale",
		BizID:         ticketID,
		Title:         title,
		Body:          body,
		ActionURL:     "",
		DedupeKey:     "",
		CreatedAt:     time.Now(),
	}
}

func newAfterSaleHistory(ticketID uint, fromStatus, toStatus, actorType string, actorID uint, requestID, remark string, detail models.JSON, createdAt time.Time) *models.AfterSaleStatusHistory {
	if detail == nil {
		detail = models.JSON{}
	}
	return &models.AfterSaleStatusHistory{
		TicketID:   ticketID,
		FromStatus: strings.TrimSpace(fromStatus),
		ToStatus:   strings.TrimSpace(toStatus),
		ActorType:  strings.TrimSpace(actorType),
		ActorID:    actorID,
		RequestID:  strings.TrimSpace(requestID),
		Remark:     strings.TrimSpace(remark),
		DetailJSON: detail,
		CreatedAt:  createdAt,
	}
}

func systemAfterSaleMessage(ticketID uint, content string, createdAt time.Time) *models.AfterSaleMessage {
	return &models.AfterSaleMessage{
		TicketID:        ticketID,
		ActorType:       AfterSaleActorSystem,
		ActorID:         0,
		MessageType:     models.AfterSaleMessageTypeSystem,
		Visibility:      models.AfterSaleVisibilityPublic,
		Content:         content,
		AttachmentsJSON: models.JSON{},
		CreatedAt:       createdAt,
	}
}

func actorIDForReporter(input AfterSaleCreateInput) uint {
	if input.UserID > 0 {
		return input.UserID
	}
	return 0
}

func newAfterSaleTicketNo(now time.Time) string {
	suffix := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:8]
	return fmt.Sprintf("AS%s%s", now.UTC().Format("20060102150405"), suffix)
}

func isValidAfterSaleStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case models.AfterSaleStatusPending,
		models.AfterSaleStatusProcessing,
		models.AfterSaleStatusWaitingUser,
		models.AfterSaleStatusWaitingSupplier,
		models.AfterSaleStatusSupplierResolved,
		models.AfterSaleStatusResolved,
		models.AfterSaleStatusRejected,
		models.AfterSaleStatusClosed:
		return true
	default:
		return false
	}
}

func isTerminalAfterSaleStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case models.AfterSaleStatusResolved, models.AfterSaleStatusRejected, models.AfterSaleStatusClosed:
		return true
	default:
		return false
	}
}

func canTransitionAfterSaleStatus(fromStatus, toStatus string) bool {
	from := strings.TrimSpace(fromStatus)
	to := strings.TrimSpace(toStatus)
	if from == to {
		return true
	}
	if from == models.AfterSaleStatusResolved && to == models.AfterSaleStatusClosed {
		return true
	}
	return !isTerminalAfterSaleStatus(from)
}

func isReplacementCardAllowed(ticket *models.AfterSaleTicket, card *models.CardSecret) bool {
	if ticket == nil || card == nil {
		return false
	}
	return card.ProductID == ticket.ProductID &&
		card.Status == models.CardSecretStatusAvailable &&
		card.OrderID == nil &&
		card.ProblemStatus == models.CardSecretProblemStatusNone &&
		card.AfterSaleStatus == models.CardSecretAfterSaleStatusNone
}

func uintPtr(value uint) *uint {
	return &value
}
