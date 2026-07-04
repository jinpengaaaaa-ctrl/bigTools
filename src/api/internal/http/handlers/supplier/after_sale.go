package supplier

import (
	"errors"
	"time"

	"github.com/dujiao-next/internal/http/handlers/shared"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
)

type supplierAfterSaleMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

type supplierAfterSaleTicketResponse struct {
	ID                uint      `json:"id"`
	TicketNo          string    `json:"ticket_no"`
	ProductID         uint      `json:"product_id"`
	SKUID             uint      `json:"sku_id"`
	Status            string    `json:"status"`
	Reason            string    `json:"reason"`
	Description       string    `json:"description"`
	DesiredResolution string    `json:"desired_resolution"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type supplierAfterSaleDetailResponse struct {
	Ticket               supplierAfterSaleTicketResponse    `json:"ticket"`
	Product              *supplierProductResponse           `json:"product,omitempty"`
	ProblemCard          *supplierAfterSaleCardResponse     `json:"problem_card,omitempty"`
	Messages             []supplierAfterSaleMessageResponse `json:"messages"`
	History              []supplierAfterSaleHistoryResponse `json:"history"`
	CanHandle            bool                               `json:"can_handle"`
	HandleDisabledReason string                             `json:"handle_disabled_reason,omitempty"`
}

type supplierAfterSaleCardResponse struct {
	ID              uint   `json:"id"`
	ProductID       uint   `json:"product_id"`
	SKUID           uint   `json:"sku_id"`
	Secret          string `json:"secret"`
	SecretMasked    bool   `json:"secret_masked"`
	Status          string `json:"status"`
	ProblemStatus   string `json:"problem_status"`
	AfterSaleStatus string `json:"after_sale_status"`
	SourceType      string `json:"source_type"`
}

type supplierAfterSaleMessageResponse struct {
	ID          uint      `json:"id"`
	TicketID    uint      `json:"ticket_id"`
	ActorType   string    `json:"actor_type"`
	MessageType string    `json:"message_type"`
	Visibility  string    `json:"visibility"`
	Content     string    `json:"content"`
	CreatedAt   time.Time `json:"created_at"`
}

type supplierAfterSaleHistoryResponse struct {
	ID         uint      `json:"id"`
	TicketID   uint      `json:"ticket_id"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ActorType  string    `json:"actor_type"`
	Remark     string    `json:"remark,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// ListAfterSales returns after-sale tickets assigned to the current supplier.
func (h *Handler) ListAfterSales(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	productID, err := shared.ParseQueryUint(c.Query("product_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.AfterSaleService.ListForSupplier(service.AfterSaleListInput{
		SupplierID: supplierID,
		ProductID:  productID,
		Status:     c.Query("status"),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		respondSupplierAfterSaleError(c, err, "supplier after-sale list failed")
		return
	}
	response.SuccessWithPage(c, newSupplierAfterSaleTicketResponses(items), response.BuildPagination(page, pageSize, total))
}

// GetAfterSale returns one supplier-visible after-sale detail.
func (h *Handler) GetAfterSale(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	ticketID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid after-sale id", nil)
		return
	}
	detail, err := h.AfterSaleService.GetTicketForSupplier(ticketID, supplierID)
	if err != nil {
		respondSupplierAfterSaleError(c, err, "supplier after-sale fetch failed")
		return
	}
	product, showFullCard, err := h.supplierAfterSaleProduct(detail, supplierID)
	if err != nil {
		respondSupplierAfterSaleError(c, err, "supplier after-sale product fetch failed")
		return
	}
	response.Success(c, newSupplierAfterSaleDetailResponse(detail, product, showFullCard))
}

// AddAfterSaleMessage lets a supplier reply with handling notes.
func (h *Handler) AddAfterSaleMessage(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	ticketID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid after-sale id", nil)
		return
	}
	var req supplierAfterSaleMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	message, err := h.AfterSaleService.AddSupplierMessage(service.AfterSaleMessageInput{
		TicketID:  ticketID,
		ActorType: service.AfterSaleActorSupplier,
		ActorID:   supplierID,
		Content:   req.Content,
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondSupplierAfterSaleError(c, err, "supplier after-sale message failed")
		return
	}
	response.Success(c, gin.H{"message": message})
}

// MarkAfterSaleResolved lets a supplier submit its resolution result for admin confirmation.
func (h *Handler) MarkAfterSaleResolved(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	ticketID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid after-sale id", nil)
		return
	}
	var req supplierAfterSaleMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	ticket, err := h.AfterSaleService.SupplierMarkResolved(service.AfterSaleMessageInput{
		TicketID:  ticketID,
		ActorType: service.AfterSaleActorSupplier,
		ActorID:   supplierID,
		Content:   req.Content,
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondSupplierAfterSaleError(c, err, "supplier after-sale resolve failed")
		return
	}
	response.Success(c, gin.H{"ticket": newSupplierAfterSaleTicketResponse(ticket)})
}

func newSupplierAfterSaleTicketResponses(items []models.AfterSaleTicket) []supplierAfterSaleTicketResponse {
	result := make([]supplierAfterSaleTicketResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newSupplierAfterSaleTicketResponse(&item))
	}
	return result
}

func newSupplierAfterSaleTicketResponse(ticket *models.AfterSaleTicket) supplierAfterSaleTicketResponse {
	if ticket == nil {
		return supplierAfterSaleTicketResponse{}
	}
	return supplierAfterSaleTicketResponse{
		ID:                ticket.ID,
		TicketNo:          ticket.TicketNo,
		ProductID:         ticket.ProductID,
		SKUID:             ticket.SKUID,
		Status:            ticket.Status,
		Reason:            ticket.Reason,
		Description:       ticket.Description,
		DesiredResolution: ticket.DesiredResolution,
		CreatedAt:         ticket.CreatedAt,
		UpdatedAt:         ticket.UpdatedAt,
	}
}

func (h *Handler) supplierAfterSaleProduct(detail *service.AfterSaleDetail, supplierID uint) (*supplierProductResponse, bool, error) {
	if detail == nil || detail.Ticket == nil || detail.Ticket.ProductID == 0 {
		return nil, false, nil
	}
	access, err := h.SupplierService.GetSupplierProduct(supplierID, detail.Ticket.ProductID)
	if err != nil {
		if errors.Is(err, service.ErrSupplierPermissionDenied) || errors.Is(err, service.ErrProductNotFound) || errors.Is(err, service.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if access == nil {
		return nil, false, nil
	}
	product := newSupplierProductResponse(*access)
	return &product, access.Permission.CanViewFullCard, nil
}

func newSupplierAfterSaleDetailResponse(detail *service.AfterSaleDetail, product *supplierProductResponse, showFullCard bool) supplierAfterSaleDetailResponse {
	if detail == nil {
		return supplierAfterSaleDetailResponse{}
	}
	resp := supplierAfterSaleDetailResponse{
		Ticket:               newSupplierAfterSaleTicketResponse(detail.Ticket),
		Product:              product,
		ProblemCard:          newSupplierAfterSaleCardResponse(detail.Card, showFullCard),
		Messages:             newSupplierAfterSaleMessageResponses(detail.Messages),
		History:              newSupplierAfterSaleHistoryResponses(detail.History),
		CanHandle:            detail.CanHandle,
		HandleDisabledReason: detail.HandleDisabledReason,
	}
	return resp
}

func newSupplierAfterSaleCardResponse(card *models.CardSecret, showFullSecret bool) *supplierAfterSaleCardResponse {
	if card == nil {
		return nil
	}
	secret := maskCardSecret(card.Secret)
	masked := true
	if showFullSecret {
		secret = card.Secret
		masked = false
	}
	return &supplierAfterSaleCardResponse{
		ID:              card.ID,
		ProductID:       card.ProductID,
		SKUID:           card.SKUID,
		Secret:          secret,
		SecretMasked:    masked,
		Status:          card.Status,
		ProblemStatus:   card.ProblemStatus,
		AfterSaleStatus: card.AfterSaleStatus,
		SourceType:      card.SourceType,
	}
}

func newSupplierAfterSaleMessageResponses(items []models.AfterSaleMessage) []supplierAfterSaleMessageResponse {
	result := make([]supplierAfterSaleMessageResponse, 0, len(items))
	for _, item := range items {
		result = append(result, supplierAfterSaleMessageResponse{
			ID:          item.ID,
			TicketID:    item.TicketID,
			ActorType:   item.ActorType,
			MessageType: item.MessageType,
			Visibility:  item.Visibility,
			Content:     item.Content,
			CreatedAt:   item.CreatedAt,
		})
	}
	return result
}

func newSupplierAfterSaleHistoryResponses(items []models.AfterSaleStatusHistory) []supplierAfterSaleHistoryResponse {
	result := make([]supplierAfterSaleHistoryResponse, 0, len(items))
	for _, item := range items {
		result = append(result, supplierAfterSaleHistoryResponse{
			ID:         item.ID,
			TicketID:   item.TicketID,
			FromStatus: item.FromStatus,
			ToStatus:   item.ToStatus,
			ActorType:  item.ActorType,
			Remark:     supplierVisibleHistoryRemark(item),
			CreatedAt:  item.CreatedAt,
		})
	}
	return result
}

func supplierVisibleHistoryRemark(item models.AfterSaleStatusHistory) string {
	switch item.ActorType {
	case service.AfterSaleActorSupplier, service.AfterSaleActorSystem:
		return item.Remark
	default:
		return ""
	}
}

func respondSupplierAfterSaleError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAfterSaleFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "after-sale is disabled", nil)
	case errors.Is(err, service.ErrSupplierNotActive):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier is not active", nil)
	case errors.Is(err, service.ErrAfterSaleInvalid), errors.Is(err, service.ErrAfterSaleMessageInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "after-sale input is invalid", nil)
	case errors.Is(err, service.ErrAfterSaleForbidden):
		shared.RespondError(c, response.CodeForbidden, "error.forbidden", nil)
	case errors.Is(err, service.ErrSupplierPermissionDenied):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier permission denied", nil)
	case errors.Is(err, service.ErrAfterSaleNotFound), errors.Is(err, service.ErrNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}
