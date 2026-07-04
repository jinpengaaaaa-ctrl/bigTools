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

type adminSupplierResponse struct {
	ID                uint       `json:"id"`
	Username          string     `json:"username"`
	Email             string     `json:"email"`
	Phone             string     `json:"phone"`
	DisplayName       string     `json:"display_name"`
	QQ                string     `json:"qq"`
	Wechat            string     `json:"wechat"`
	Status            string     `json:"status"`
	Remark            string     `json:"remark"`
	AdminNote         string     `json:"admin_note"`
	ReviewedByAdminID *uint      `json:"reviewed_by_admin_id,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
	RejectedReason    string     `json:"rejected_reason,omitempty"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type adminUpdateSupplierRequest struct {
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	QQ          string `json:"qq"`
	Wechat      string `json:"wechat"`
	Remark      string `json:"remark"`
	AdminNote   string `json:"admin_note"`
}

type adminRejectSupplierRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type adminResetSupplierPasswordRequest struct {
	Password string `json:"password"`
}

type adminSupplierPermissionRequest struct {
	CanViewTotalStock     bool `json:"can_view_total_stock"`
	CanAddStock           bool `json:"can_add_stock"`
	CanDeleteOwnStock     bool `json:"can_delete_own_stock"`
	CanViewOwnStockDetail bool `json:"can_view_own_stock_detail"`
	CanHandleAfterSale    bool `json:"can_handle_after_sale"`
	CanViewFullCard       bool `json:"can_view_full_card"`
}

// ListSuppliers returns suppliers for admin review and management.
func (h *Handler) ListSuppliers(c *gin.Context) {
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.SupplierService.ListSuppliers(service.SupplierListInput{
		Page:     page,
		PageSize: pageSize,
		Status:   c.Query("status"),
		Keyword:  firstNonEmpty(c.Query("keyword"), c.Query("search")),
	})
	if err != nil {
		respondAdminSupplierError(c, err, "supplier list fetch failed")
		return
	}
	response.SuccessWithPage(c, newAdminSupplierResponses(items), response.BuildPagination(page, pageSize, total))
}

// ListPendingSuppliers returns suppliers awaiting review.
func (h *Handler) ListPendingSuppliers(c *gin.Context) {
	page, pageSize := shared.ParsePagination(c)
	items, total, err := h.SupplierService.ListSuppliers(service.SupplierListInput{
		Page:     page,
		PageSize: pageSize,
		Status:   models.SupplierStatusPendingReview,
		Keyword:  firstNonEmpty(c.Query("keyword"), c.Query("search")),
	})
	if err != nil {
		respondAdminSupplierError(c, err, "pending supplier list fetch failed")
		return
	}
	response.SuccessWithPage(c, newAdminSupplierResponses(items), response.BuildPagination(page, pageSize, total))
}

// GetSupplier returns a single supplier profile for admin.
func (h *Handler) GetSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	supplier, err := h.SupplierService.GetSupplier(supplierID)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier fetch failed")
		return
	}
	response.Success(c, gin.H{"supplier": newAdminSupplierResponse(*supplier)})
}

// ApproveSupplier approves a supplier and allows login.
func (h *Handler) ApproveSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	supplier, err := h.SupplierService.ApproveSupplier(supplierID, adminID)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier approve failed")
		return
	}
	response.Success(c, gin.H{"approved": true, "supplier": newAdminSupplierResponse(*supplier)})
}

// RejectSupplier rejects a pending supplier.
func (h *Handler) RejectSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminRejectSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	supplier, err := h.SupplierService.RejectSupplier(supplierID, adminID, req.Reason)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier reject failed")
		return
	}
	response.Success(c, gin.H{"rejected": true, "supplier": newAdminSupplierResponse(*supplier)})
}

// DisableSupplier disables supplier login and revokes existing tokens.
func (h *Handler) DisableSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	supplier, err := h.SupplierService.DisableSupplier(supplierID)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier disable failed")
		return
	}
	response.Success(c, gin.H{"disabled": true, "supplier": newAdminSupplierResponse(*supplier)})
}

// EnableSupplier enables a reviewed supplier.
func (h *Handler) EnableSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	supplier, err := h.SupplierService.EnableSupplier(supplierID)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier enable failed")
		return
	}
	response.Success(c, gin.H{"enabled": true, "supplier": newAdminSupplierResponse(*supplier)})
}

// ResetSupplierPassword resets a supplier password without logging it.
func (h *Handler) ResetSupplierPassword(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	var req adminResetSupplierPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	generated := strings.TrimSpace(req.Password) == ""
	newPassword, err := h.SupplierService.ResetSupplierPassword(supplierID, req.Password)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier password reset failed")
		return
	}
	payload := gin.H{
		"password_reset": true,
		"generated":      generated,
	}
	if generated {
		payload["temporary_password"] = newPassword
	}
	response.Success(c, payload)
}

// UpdateSupplier updates supplier contact fields and admin notes.
func (h *Handler) UpdateSupplier(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	var req adminUpdateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	supplier, err := h.SupplierService.UpdateSupplier(supplierID, service.UpdateSupplierInput{
		DisplayName: req.DisplayName,
		Email:       req.Email,
		Phone:       req.Phone,
		QQ:          req.QQ,
		Wechat:      req.Wechat,
		Remark:      req.Remark,
		AdminNote:   req.AdminNote,
	})
	if err != nil {
		respondAdminSupplierError(c, err, "supplier update failed")
		return
	}
	response.Success(c, gin.H{"supplier": newAdminSupplierResponse(*supplier)})
}

// ListSupplierProductPermissions returns product permissions for a supplier.
func (h *Handler) ListSupplierProductPermissions(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	items, err := h.SupplierService.ListProductPermissions(supplierID)
	if err != nil {
		respondAdminSupplierError(c, err, "supplier product permissions fetch failed")
		return
	}
	response.Success(c, items)
}

// UpsertSupplierProductPermission grants or updates a product permission.
func (h *Handler) UpsertSupplierProductPermission(c *gin.Context) {
	supplierID, ok := parseSupplierIDParam(c)
	if !ok {
		return
	}
	productID, err := shared.ParseParamUint(c, "product_id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	adminID, ok := shared.GetAdminID(c)
	if !ok {
		return
	}
	var req adminSupplierPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}
	permission, err := h.SupplierService.UpsertProductPermission(service.SupplierPermissionInput{
		SupplierID:            supplierID,
		ProductID:             productID,
		GrantedBy:             adminID,
		CanViewTotalStock:     req.CanViewTotalStock,
		CanAddStock:           req.CanAddStock,
		CanDeleteOwnStock:     req.CanDeleteOwnStock,
		CanViewOwnStockDetail: req.CanViewOwnStockDetail,
		CanHandleAfterSale:    req.CanHandleAfterSale,
		CanViewFullCard:       req.CanViewFullCard,
	})
	if err != nil {
		respondAdminSupplierError(c, err, "supplier product permission save failed")
		return
	}
	response.Success(c, gin.H{"permission": permission})
}

func parseSupplierIDParam(c *gin.Context) (uint, bool) {
	id, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid supplier id", nil)
		return 0, false
	}
	return id, true
}

func newAdminSupplierResponses(items []models.Supplier) []adminSupplierResponse {
	result := make([]adminSupplierResponse, 0, len(items))
	for _, item := range items {
		result = append(result, newAdminSupplierResponse(item))
	}
	return result
}

func newAdminSupplierResponse(supplier models.Supplier) adminSupplierResponse {
	return adminSupplierResponse{
		ID:                supplier.ID,
		Username:          supplier.Username,
		Email:             supplier.Email,
		Phone:             supplier.Phone,
		DisplayName:       supplier.DisplayName,
		QQ:                supplier.QQ,
		Wechat:            supplier.Wechat,
		Status:            supplier.Status,
		Remark:            supplier.Remark,
		AdminNote:         supplier.AdminNote,
		ReviewedByAdminID: supplier.ReviewedByAdminID,
		ReviewedAt:        supplier.ReviewedAt,
		RejectedReason:    supplier.RejectedReason,
		LastLoginAt:       supplier.LastLoginAt,
		CreatedAt:         supplier.CreatedAt,
		UpdatedAt:         supplier.UpdatedAt,
	}
}

func respondAdminSupplierError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrSupplierFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier portal is disabled", nil)
	case errors.Is(err, service.ErrNotFound):
		shared.RespondErrorWithMsg(c, response.CodeNotFound, "supplier not found", nil)
	case errors.Is(err, service.ErrProductNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.product_not_found", nil)
	case errors.Is(err, service.ErrInvalidEmail):
		shared.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
	case errors.Is(err, service.ErrWeakPassword):
		shared.RespondError(c, response.CodeBadRequest, "error.password_weak", nil)
	case errors.Is(err, service.ErrSupplierUsernameExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier username already exists", nil)
	case errors.Is(err, service.ErrSupplierEmailExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier email already exists", nil)
	case errors.Is(err, service.ErrSupplierPhoneExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier phone already exists", nil)
	case errors.Is(err, service.ErrSupplierStatusInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier status is invalid", nil)
	case errors.Is(err, service.ErrSupplierInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier input is invalid", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
