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

type adminSupplierCardResponse struct {
	ID              uint       `json:"id"`
	SupplierID      *uint      `json:"supplier_id,omitempty"`
	ProductID       uint       `json:"product_id"`
	SKUID           uint       `json:"sku_id"`
	Secret          string     `json:"secret"`
	SecretMasked    bool       `json:"secret_masked"`
	Status          string     `json:"status"`
	ProblemStatus   string     `json:"problem_status"`
	AfterSaleStatus string     `json:"after_sale_status"`
	SourceType      string     `json:"source_type"`
	AddedByType     string     `json:"added_by_type"`
	DeletedByType   string     `json:"deleted_by_type,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

type adminStockEventResponse struct {
	ID           uint        `json:"id"`
	SupplierID   *uint       `json:"supplier_id,omitempty"`
	ProductID    uint        `json:"product_id"`
	SKUID        uint        `json:"sku_id"`
	CardSecretID *uint       `json:"card_secret_id,omitempty"`
	BatchID      *uint       `json:"batch_id,omitempty"`
	EventType    string      `json:"event_type"`
	Quantity     int         `json:"quantity"`
	ActorType    string      `json:"actor_type"`
	ActorID      uint        `json:"actor_id"`
	RequestID    string      `json:"request_id,omitempty"`
	Detail       models.JSON `json:"detail"`
	CreatedAt    time.Time   `json:"created_at"`
}

// GetSupplierCards returns masked supplier-owned stock for admin review.
func (h *Handler) GetSupplierCards(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	productID, err := shared.ParseQueryUint(c.Query("product_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	skuID, err := shared.ParseQueryUint(c.Query("sku_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid sku id", nil)
		return
	}
	createdFrom, createdTo, err := shared.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid time range", nil)
		return
	}
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.SupplierStockService.AdminListSupplierCards(service.AdminSupplierCardsInput{
		SupplierID:  supplierID,
		ProductID:   productID,
		SKUID:       skuID,
		Status:      c.Query("status"),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		respondAdminSupplierStockError(c, err, "supplier stock list failed")
		return
	}
	response.SuccessWithPage(c, newAdminSupplierCardResponses(items), response.BuildPagination(page, pageSize, total))
}

// GetSupplierStockEvents returns stock audit events for one supplier.
func (h *Handler) GetSupplierStockEvents(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	productID, err := shared.ParseQueryUint(c.Query("product_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	skuID, err := shared.ParseQueryUint(c.Query("sku_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid sku id", nil)
		return
	}
	createdFrom, createdTo, err := shared.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid time range", nil)
		return
	}
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.SupplierStockService.AdminListStockEvents(service.AdminStockEventsInput{
		SupplierID:  supplierID,
		ProductID:   productID,
		SKUID:       skuID,
		EventType:   c.Query("event_type"),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		respondAdminSupplierStockError(c, err, "supplier stock events fetch failed")
		return
	}
	response.SuccessWithPage(c, newAdminStockEventResponses(items), response.BuildPagination(page, pageSize, total))
}

// GetProductSupplierStockSummary returns each supplier's contribution for a product.
func (h *Handler) GetProductSupplierStockSummary(c *gin.Context) {
	productID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	items, err := h.SupplierStockService.AdminProductSupplierStockSummary(productID)
	if err != nil {
		respondAdminSupplierStockError(c, err, "supplier stock summary failed")
		return
	}
	response.Success(c, gin.H{"items": items})
}

func newAdminSupplierCardResponses(items []models.CardSecret) []adminSupplierCardResponse {
	result := make([]adminSupplierCardResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newAdminSupplierCardResponse(item))
	}
	return result
}

func newAdminSupplierCardResponse(item models.CardSecret) adminSupplierCardResponse {
	resp := adminSupplierCardResponse{
		ID:              item.ID,
		SupplierID:      item.SupplierID,
		ProductID:       item.ProductID,
		SKUID:           item.SKUID,
		Secret:          maskAdminCardSecret(item.Secret),
		SecretMasked:    true,
		Status:          item.Status,
		ProblemStatus:   item.ProblemStatus,
		AfterSaleStatus: item.AfterSaleStatus,
		SourceType:      item.SourceType,
		AddedByType:     item.AddedByType,
		DeletedByType:   item.DeletedByType,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
	if item.DeletedAt.Valid {
		deletedAt := item.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}
	return resp
}

func newAdminStockEventResponses(items []models.StockEvent) []adminStockEventResponse {
	result := make([]adminStockEventResponse, 0, len(items))
	for _, item := range items {
		result = append(result, adminStockEventResponse{
			ID:           item.ID,
			SupplierID:   item.SupplierID,
			ProductID:    item.ProductID,
			SKUID:        item.SKUID,
			CardSecretID: item.CardSecretID,
			BatchID:      item.BatchID,
			EventType:    item.EventType,
			Quantity:     item.Quantity,
			ActorType:    item.ActorType,
			ActorID:      item.ActorID,
			RequestID:    item.RequestID,
			Detail:       item.DetailJSON,
			CreatedAt:    item.CreatedAt,
		})
	}
	return result
}

func maskAdminCardSecret(secret string) string {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) <= 8 {
		return "********"
	}
	return string(runes[:4]) + "****" + string(runes[len(runes)-4:])
}

func respondAdminSupplierStockError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrSupplierFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier portal is disabled", nil)
	case errors.Is(err, service.ErrSupplierInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier input is invalid", nil)
	case errors.Is(err, service.ErrProductNotFound), errors.Is(err, service.ErrNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	case errors.Is(err, service.ErrCardSecretStatsFailed), errors.Is(err, service.ErrCardSecretFetchFailed):
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}
