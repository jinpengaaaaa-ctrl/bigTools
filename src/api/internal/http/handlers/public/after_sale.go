package public

import (
	"errors"
	"time"

	"github.com/dujiao-next/internal/http/handlers/shared"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
)

type afterSaleCreateRequest struct {
	OrderNo           string `json:"order_no" binding:"required"`
	GuestEmail        string `json:"email"`
	GuestPassword     string `json:"order_password"`
	ProductID         uint   `json:"product_id" binding:"required"`
	SKUID             uint   `json:"sku_id"`
	OrderItemID       uint   `json:"order_item_id"`
	CardSecret        string `json:"card_secret" binding:"required"`
	ContactQQ         string `json:"contact_qq"`
	ContactWechat     string `json:"contact_wechat"`
	ContactPhone      string `json:"contact_phone"`
	ContactEmail      string `json:"contact_email"`
	Reason            string `json:"reason" binding:"required"`
	Description       string `json:"description" binding:"required"`
	DesiredResolution string `json:"desired_resolution"`
}

type afterSaleMessageRequest struct {
	OrderNo       string `json:"order_no"`
	Email         string `json:"email"`
	OrderPassword string `json:"order_password"`
	Content       string `json:"content" binding:"required"`
}

type guestAfterSaleQuery struct {
	OrderNo       string `form:"order_no" binding:"required"`
	Email         string `form:"email" binding:"required"`
	OrderPassword string `form:"order_password" binding:"required"`
}

type afterSaleTicketResponse struct {
	ID                uint        `json:"id"`
	TicketNo          string      `json:"ticket_no"`
	ReporterType      string      `json:"reporter_type"`
	OrderID           uint        `json:"order_id"`
	OrderItemID       uint        `json:"order_item_id"`
	ProductID         uint        `json:"product_id"`
	SKUID             uint        `json:"sku_id"`
	Status            string      `json:"status"`
	Reason            string      `json:"reason"`
	Description       string      `json:"description"`
	DesiredResolution string      `json:"desired_resolution"`
	Contact           models.JSON `json:"contact,omitempty"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

type afterSaleMessageResponse struct {
	ID          uint        `json:"id"`
	TicketID    uint        `json:"ticket_id"`
	ActorType   string      `json:"actor_type"`
	MessageType string      `json:"message_type"`
	Visibility  string      `json:"visibility"`
	Content     string      `json:"content"`
	Attachments models.JSON `json:"attachments"`
	CreatedAt   time.Time   `json:"created_at"`
}

// CreateAfterSale lets an authenticated user submit an after-sale ticket.
func (h *Handler) CreateAfterSale(c *gin.Context) {
	userID, ok := shared.GetUserID(c)
	if !ok {
		return
	}
	var req afterSaleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	ticket, err := h.AfterSaleService.CreateTicket(req.toServiceInput(userID, c.GetString("request_id")))
	if err != nil {
		respondAfterSaleError(c, err, "after-sale create failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAfterSaleTicketResponse(ticket, true)})
}

// CreateGuestAfterSale lets a guest submit an after-sale ticket with order credentials.
func (h *Handler) CreateGuestAfterSale(c *gin.Context) {
	var req afterSaleCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	ticket, err := h.AfterSaleService.CreateTicket(req.toServiceInput(0, c.GetString("request_id")))
	if err != nil {
		respondAfterSaleError(c, err, "after-sale create failed")
		return
	}
	response.Success(c, gin.H{"ticket": newAfterSaleTicketResponse(ticket, true)})
}

// GetAfterSale returns an authenticated user's ticket detail.
func (h *Handler) GetAfterSale(c *gin.Context) {
	userID, ok := shared.GetUserID(c)
	if !ok {
		return
	}
	detail, err := h.AfterSaleService.GetTicketForUser(c.Param("ticket_no"), userID)
	if err != nil {
		respondAfterSaleError(c, err, "after-sale fetch failed")
		return
	}
	response.Success(c, newAfterSaleDetailResponse(detail, true))
}

// GetGuestAfterSale returns a guest ticket detail after credential verification.
func (h *Handler) GetGuestAfterSale(c *gin.Context) {
	var query guestAfterSaleQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	detail, err := h.AfterSaleService.GetTicketForGuest(c.Param("ticket_no"), query.OrderNo, query.Email, query.OrderPassword)
	if err != nil {
		respondAfterSaleError(c, err, "after-sale fetch failed")
		return
	}
	response.Success(c, newAfterSaleDetailResponse(detail, true))
}

// AddAfterSaleMessage lets an authenticated user add a public follow-up message.
func (h *Handler) AddAfterSaleMessage(c *gin.Context) {
	userID, ok := shared.GetUserID(c)
	if !ok {
		return
	}
	var req afterSaleMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	message, err := h.AfterSaleService.AddUserMessage(service.AfterSaleMessageInput{
		TicketNo:  c.Param("ticket_no"),
		ActorType: service.AfterSaleActorUser,
		ActorID:   userID,
		Content:   req.Content,
		RequestID: c.GetString("request_id"),
	})
	if err != nil {
		respondAfterSaleError(c, err, "after-sale message failed")
		return
	}
	response.Success(c, gin.H{"message": newAfterSaleMessageResponse(*message)})
}

// AddGuestAfterSaleMessage lets a guest add a public follow-up message with order credentials.
func (h *Handler) AddGuestAfterSaleMessage(c *gin.Context) {
	var req afterSaleMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	message, err := h.AfterSaleService.AddGuestMessage(service.AfterSaleMessageInput{
		TicketNo:  c.Param("ticket_no"),
		Content:   req.Content,
		RequestID: c.GetString("request_id"),
	}, req.OrderNo, req.Email, req.OrderPassword)
	if err != nil {
		respondAfterSaleError(c, err, "after-sale message failed")
		return
	}
	response.Success(c, gin.H{"message": newAfterSaleMessageResponse(*message)})
}

func (req afterSaleCreateRequest) toServiceInput(userID uint, requestID string) service.AfterSaleCreateInput {
	return service.AfterSaleCreateInput{
		UserID:            userID,
		OrderNo:           req.OrderNo,
		GuestEmail:        req.GuestEmail,
		GuestPassword:     req.GuestPassword,
		ProductID:         req.ProductID,
		SKUID:             req.SKUID,
		OrderItemID:       req.OrderItemID,
		CardSecret:        req.CardSecret,
		ContactQQ:         req.ContactQQ,
		ContactWechat:     req.ContactWechat,
		ContactPhone:      req.ContactPhone,
		ContactEmail:      req.ContactEmail,
		Reason:            req.Reason,
		Description:       req.Description,
		DesiredResolution: req.DesiredResolution,
		RequestID:         requestID,
	}
}

func newAfterSaleDetailResponse(detail *service.AfterSaleDetail, includeContact bool) gin.H {
	if detail == nil {
		return gin.H{}
	}
	return gin.H{
		"ticket":   newAfterSaleTicketResponse(detail.Ticket, includeContact),
		"messages": newAfterSaleMessageResponses(detail.Messages),
		"history":  detail.History,
	}
}

func newAfterSaleTicketResponse(ticket *models.AfterSaleTicket, includeContact bool) afterSaleTicketResponse {
	if ticket == nil {
		return afterSaleTicketResponse{}
	}
	resp := afterSaleTicketResponse{
		ID:                ticket.ID,
		TicketNo:          ticket.TicketNo,
		ReporterType:      ticket.ReporterType,
		OrderID:           ticket.OrderID,
		OrderItemID:       ticket.OrderItemID,
		ProductID:         ticket.ProductID,
		SKUID:             ticket.SKUID,
		Status:            ticket.Status,
		Reason:            ticket.Reason,
		Description:       ticket.Description,
		DesiredResolution: ticket.DesiredResolution,
		CreatedAt:         ticket.CreatedAt,
		UpdatedAt:         ticket.UpdatedAt,
	}
	if includeContact {
		resp.Contact = ticket.ContactJSON
	}
	return resp
}

func newAfterSaleMessageResponses(items []models.AfterSaleMessage) []afterSaleMessageResponse {
	result := make([]afterSaleMessageResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newAfterSaleMessageResponse(item))
	}
	return result
}

func newAfterSaleMessageResponse(item models.AfterSaleMessage) afterSaleMessageResponse {
	return afterSaleMessageResponse{
		ID:          item.ID,
		TicketID:    item.TicketID,
		ActorType:   item.ActorType,
		MessageType: item.MessageType,
		Visibility:  item.Visibility,
		Content:     item.Content,
		Attachments: item.AttachmentsJSON,
		CreatedAt:   item.CreatedAt,
	}
}

func respondAfterSaleError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAfterSaleFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "after-sale is disabled", nil)
	case errors.Is(err, service.ErrAfterSaleInvalid), errors.Is(err, service.ErrAfterSaleContactInvalid), errors.Is(err, service.ErrCardSecretInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "after-sale input is invalid", nil)
	case errors.Is(err, service.ErrOrderNotFound), errors.Is(err, service.ErrGuestOrderNotFound), errors.Is(err, service.ErrAfterSaleNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	case errors.Is(err, service.ErrAfterSaleCardMismatch):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "after-sale order information does not match", nil)
	case errors.Is(err, service.ErrAfterSaleDuplicateOpen):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "after-sale ticket already exists", nil)
	case errors.Is(err, service.ErrAfterSaleForbidden):
		shared.RespondError(c, response.CodeForbidden, "error.forbidden", nil)
	case errors.Is(err, service.ErrGuestPasswordRequired):
		shared.RespondError(c, response.CodeBadRequest, "error.guest_password_required", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}
