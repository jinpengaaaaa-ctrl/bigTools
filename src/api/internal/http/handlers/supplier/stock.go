package supplier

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

type supplierAddStockRequest struct {
	SKUID   uint     `json:"sku_id"`
	Secret  string   `json:"secret"`
	Secrets []string `json:"secrets"`
	Text    string   `json:"text"`
}

type supplierDailyResetRequest struct {
	Confirm bool   `json:"confirm"`
	Remark  string `json:"remark"`
}

type supplierCardResponse struct {
	ID              uint       `json:"id"`
	ProductID       uint       `json:"product_id"`
	SKUID           uint       `json:"sku_id"`
	Secret          string     `json:"secret"`
	SecretMasked    bool       `json:"secret_masked"`
	Status          string     `json:"status"`
	ProblemStatus   string     `json:"problem_status"`
	AfterSaleStatus string     `json:"after_sale_status"`
	SourceType      string     `json:"source_type"`
	AddedByType     string     `json:"added_by_type"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

// AddProductCards lets an active supplier add card-secret stock to an authorized product.
func (h *Handler) AddProductCards(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	productID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	var req supplierAddStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	secrets := append([]string{}, req.Secrets...)
	if strings.TrimSpace(req.Text) != "" {
		secrets = append(secrets, req.Text)
	}
	result, err := h.SupplierStockService.AddStock(service.SupplierAddStockInput{
		SupplierID: supplierID,
		ProductID:  productID,
		SKUID:      req.SKUID,
		Secret:     req.Secret,
		Secrets:    secrets,
		RequestID:  c.GetString("request_id"),
	})
	if err != nil {
		respondSupplierStockError(c, err, "supplier stock import failed")
		return
	}
	response.Success(c, gin.H{
		"created": result.Created,
		"cards":   newSupplierCardResponses(result.Cards, false),
	})
}

// ListProductCards returns supplier-owned stock for an authorized product.
func (h *Handler) ListProductCards(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	productID, err := shared.ParseParamUint(c, "id")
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
	items, total, permission, err := h.SupplierStockService.ListSupplierCards(service.SupplierCardListInput{
		SupplierID:    supplierID,
		ProductID:     productID,
		SKUID:         skuID,
		Status:        c.Query("status"),
		CreatedFrom:   createdFrom,
		CreatedTo:     createdTo,
		Page:          page,
		PageSize:      pageSize,
		RequireDetail: true,
	})
	if err != nil {
		respondSupplierStockError(c, err, "supplier stock list failed")
		return
	}
	showFullSecret := permission != nil && permission.CanViewFullCard
	response.SuccessWithPage(c, newSupplierCardResponses(items, showFullSecret), response.BuildPagination(page, pageSize, total))
}

// GetProductStockSummary returns supplier stock counters for an authorized product.
func (h *Handler) GetProductStockSummary(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	productID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	skuID, err := shared.ParseQueryUint(c.Query("sku_id"), false)
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid sku id", nil)
		return
	}
	summary, err := h.SupplierStockService.GetSupplierStockSummary(service.SupplierStockSummaryInput{
		SupplierID: supplierID,
		ProductID:  productID,
		SKUID:      skuID,
	})
	if err != nil {
		respondSupplierStockError(c, err, "supplier stock summary failed")
		return
	}
	response.Success(c, gin.H{"summary": summary})
}

// DeleteCard soft-deletes supplier-owned available stock.
func (h *Handler) DeleteCard(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	cardID, err := shared.ParseParamUint(c, "card_id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid card id", nil)
		return
	}
	if err := h.SupplierStockService.DeleteSupplierCard(service.SupplierDeleteCardInput{
		SupplierID: supplierID,
		CardID:     cardID,
		RequestID:  c.GetString("request_id"),
	}); err != nil {
		respondSupplierStockError(c, err, "supplier stock delete failed")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// ResetDailyStats moves the supplier's daily-statistics start point without deleting stock or events.
func (h *Handler) ResetDailyStats(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	var req supplierDailyResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	result, err := h.SupplierStockService.ResetSupplierDailyStats(service.SupplierDailyResetInput{
		SupplierID: supplierID,
		Confirm:    req.Confirm,
		Remark:     req.Remark,
		RequestID:  c.GetString("request_id"),
	})
	if err != nil {
		respondSupplierStockError(c, err, "supplier daily reset failed")
		return
	}
	response.Success(c, gin.H{"reset_at": result.ResetAt})
}

func newSupplierCardResponses(items []models.CardSecret, showFullSecret bool) []supplierCardResponse {
	result := make([]supplierCardResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newSupplierCardResponse(item, showFullSecret))
	}
	return result
}

func newSupplierCardResponse(item models.CardSecret, showFullSecret bool) supplierCardResponse {
	secret := maskCardSecret(item.Secret)
	masked := true
	if showFullSecret {
		secret = item.Secret
		masked = false
	}
	resp := supplierCardResponse{
		ID:              item.ID,
		ProductID:       item.ProductID,
		SKUID:           item.SKUID,
		Secret:          secret,
		SecretMasked:    masked,
		Status:          item.Status,
		ProblemStatus:   item.ProblemStatus,
		AfterSaleStatus: item.AfterSaleStatus,
		SourceType:      item.SourceType,
		AddedByType:     item.AddedByType,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
	if item.DeletedAt.Valid {
		deletedAt := item.DeletedAt.Time
		resp.DeletedAt = &deletedAt
	}
	return resp
}

func maskCardSecret(secret string) string {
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

func respondSupplierStockError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrSupplierFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier portal is disabled", nil)
	case errors.Is(err, service.ErrSupplierInvalid), errors.Is(err, service.ErrCardSecretInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier stock input is invalid", nil)
	case errors.Is(err, service.ErrSupplierDailyResetConfirmRequired):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "daily reset confirmation is required", nil)
	case errors.Is(err, service.ErrSupplierNotActive):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier is not active", nil)
	case errors.Is(err, service.ErrSupplierPermissionDenied), errors.Is(err, service.ErrCardSecretForbidden), errors.Is(err, service.ErrSupplierProductNotAuthorized):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier permission denied", nil)
	case errors.Is(err, service.ErrCardSecretDuplicate):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "duplicate card secret is not allowed", nil)
	case errors.Is(err, service.ErrCardSecretDeleteNotAllowed):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "card secret cannot be deleted", nil)
	case errors.Is(err, service.ErrProductSKURequired), errors.Is(err, service.ErrProductSKUInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "product sku is invalid", nil)
	case errors.Is(err, service.ErrNotFound), errors.Is(err, service.ErrProductNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	case errors.Is(err, service.ErrProductNotAvailable):
		shared.RespondError(c, response.CodeForbidden, "error.product_unavailable", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}
