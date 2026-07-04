package admin

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/http/handlers/shared"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
)

type adminAfterSaleMessageRequest struct {
	Content    string `json:"content" binding:"required"`
	Visibility string `json:"visibility"`
}

type adminAfterSaleStatusRequest struct {
	Status string `json:"status" binding:"required"`
	Remark string `json:"remark"`
}

type adminAfterSaleAssignSupplierRequest struct {
	SupplierID uint   `json:"supplier_id" binding:"required"`
	Remark     string `json:"remark"`
}

type adminAfterSaleReplaceCardRequest struct {
	ReplacementCardID uint   `json:"replacement_card_id" binding:"required"`
	Remark            string `json:"remark"`
}

type adminAfterSaleTicketResponse struct {
	ID                uint        `json:"id"`
	TicketNo          string      `json:"ticket_no"`
	ReporterType      string      `json:"reporter_type"`
	UserID            *uint       `json:"user_id,omitempty"`
	OrderID           uint        `json:"order_id"`
	OrderItemID       uint        `json:"order_item_id"`
	ProductID         uint        `json:"product_id"`
	SKUID             uint        `json:"sku_id"`
	CardSecretID      *uint       `json:"card_secret_id,omitempty"`
	SupplierID        *uint       `json:"supplier_id,omitempty"`
	Status            string      `json:"status"`
	Reason            string      `json:"reason"`
	Description       string      `json:"description"`
	DesiredResolution string      `json:"desired_resolution"`
	Contact           models.JSON `json:"contact"`
	ResolvedAt        *time.Time  `json:"resolved_at,omitempty"`
	ClosedAt          *time.Time  `json:"closed_at,omitempty"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

// ListAfterSales returns after-sale tickets for administrators.
func (h *Handler) ListAfterSales(c *gin.Context) {
	productID, err := shared.ParseQueryUint(c.Query("product_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	supplierID, err := shared.ParseQueryUint(c.Query("supplier_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid supplier id", nil)
		return
	}
	createdFrom, createdTo, err := shared.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid time range", nil)
		return
	}
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.AfterSaleService.ListForAdmin(service.AfterSaleListInput{
		ProductID:   productID,
		SupplierID:  supplierID,
		Status:      c.Query("status"),
		OrderNo:     c.Query("order_no"),
		CardSecret:  c.Query("card_secret"),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale list failed")
		return
	}
	response.SuccessWithPage(c, newAdminAfterSaleTicketResponses(items), response.BuildPagination(page, pageSize, total))
}

// GetAfterSale returns one after-sale ticket detail for administrators.
func (h *Handler) GetAfterSale(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	detail, err := h.AfterSaleService.GetTicketForAdmin(ticketID)
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale fetch failed")
		return
	}
	response.Success(c, gin.H{
		"ticket":   newAdminAfterSaleTicketResponse(detail.Ticket),
		"messages": detail.Messages,
		"history":  detail.History,
	})
}

// AddAfterSaleMessage adds a public, supplier-visible, or internal admin message.
func (h *Handler) AddAfterSaleMessage(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminAfterSaleMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	message, err := h.AfterSaleService.AddAdminMessage(service.AfterSaleMessageInput{
		TicketID:   ticketID,
		ActorType:  service.AfterSaleActorAdmin,
		ActorID:    adminID,
		Content:    req.Content,
		Visibility: strings.TrimSpace(req.Visibility),
		RequestID:  c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale message failed")
		return
	}
	response.Success(c, gin.H{"message": message})
}

// UpdateAfterSaleStatus changes a ticket status and writes status history.
func (h *Handler) UpdateAfterSaleStatus(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminAfterSaleStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	ticket, err := h.AfterSaleService.UpdateStatus(service.AfterSaleStatusInput{
		TicketID:  ticketID,
		ActorType: service.AfterSaleActorAdmin,
		ActorID:   adminID,
		Status:    req.Status,
		Remark:    req.Remark,
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale status update failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAdminAfterSaleTicketResponse(ticket)})
}

func (h *Handler) AssignAfterSaleSupplier(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminAfterSaleAssignSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	ticket, err := h.AfterSaleService.AssignSupplier(service.AfterSaleAssignSupplierInput{
		TicketID:   ticketID,
		SupplierID: req.SupplierID,
		AdminID:    adminID,
		Remark:     req.Remark,
		RequestID:  c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale supplier assign failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAdminAfterSaleTicketResponse(ticket)})
}

func (h *Handler) MarkAfterSaleProblemCard(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	ticket, err := h.AfterSaleService.MarkProblemCard(service.AfterSaleStatusInput{
		TicketID:  ticketID,
		ActorType: service.AfterSaleActorAdmin,
		ActorID:   adminID,
		Remark:    "problem card marked",
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale problem card mark failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAdminAfterSaleTicketResponse(ticket)})
}

func (h *Handler) ReplaceAfterSaleCard(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminAfterSaleReplaceCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	card, err := h.AfterSaleService.ReplaceCard(service.AfterSaleReplaceCardInput{
		TicketID:          ticketID,
		AdminID:           adminID,
		ReplacementCardID: req.ReplacementCardID,
		Remark:            req.Remark,
		RequestID:         c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale card replace failed")
		return
	}
	response.Success(c, gin.H{
		"replaced": true,
		"card": gin.H{
			"id":            card.ID,
			"secret":        maskAdminCardSecret(card.Secret),
			"secret_masked": true,
		},
	})
}

func (h *Handler) CloseAfterSale(c *gin.Context) {
	ticketID, ok := parseAfterSaleIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminAfterSaleStatusRequest
	_ = c.ShouldBindJSON(&req)
	ticket, err := h.AfterSaleService.CloseTicket(service.AfterSaleStatusInput{
		TicketID:  ticketID,
		ActorType: service.AfterSaleActorAdmin,
		ActorID:   adminID,
		Remark:    req.Remark,
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondAdminAfterSaleError(c, err, "after-sale close failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAdminAfterSaleTicketResponse(ticket)})
}

func parseAfterSaleIDParam(c *gin.Context) (uint, bool) {
	id, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid after-sale id", nil)
		return 0, false
	}
	return id, true
}

func newAdminAfterSaleTicketResponses(items []models.AfterSaleTicket) []adminAfterSaleTicketResponse {
	result := make([]adminAfterSaleTicketResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newAdminAfterSaleTicketResponse(&item))
	}
	return result
}

func newAdminAfterSaleTicketResponse(ticket *models.AfterSaleTicket) adminAfterSaleTicketResponse {
	if ticket == nil {
		return adminAfterSaleTicketResponse{}
	}
	return adminAfterSaleTicketResponse{
		ID:                ticket.ID,
		TicketNo:          ticket.TicketNo,
		ReporterType:      ticket.ReporterType,
		UserID:            ticket.UserID,
		OrderID:           ticket.OrderID,
		OrderItemID:       ticket.OrderItemID,
		ProductID:         ticket.ProductID,
		SKUID:             ticket.SKUID,
		CardSecretID:      ticket.CardSecretID,
		SupplierID:        ticket.SupplierID,
		Status:            ticket.Status,
		Reason:            ticket.Reason,
		Description:       ticket.Description,
		DesiredResolution: ticket.DesiredResolution,
		Contact:           ticket.ContactJSON,
		ResolvedAt:        ticket.ResolvedAt,
		ClosedAt:          ticket.ClosedAt,
		CreatedAt:         ticket.CreatedAt,
		UpdatedAt:         ticket.UpdatedAt,
	}
}

func respondAdminAfterSaleError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAfterSaleFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "after-sale is disabled", nil)
	case errors.Is(err, service.ErrAfterSaleInvalid), errors.Is(err, service.ErrAfterSaleStatusInvalid), errors.Is(err, service.ErrAfterSaleMessageInvalid), errors.Is(err, service.ErrAfterSaleReplacementInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "after-sale input is invalid", nil)
	case errors.Is(err, service.ErrAfterSaleNotFound), errors.Is(err, service.ErrNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	case errors.Is(err, service.ErrAfterSaleForbidden), errors.Is(err, service.ErrSupplierPermissionDenied):
		shared.RespondError(c, response.CodeForbidden, "error.forbidden", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}
