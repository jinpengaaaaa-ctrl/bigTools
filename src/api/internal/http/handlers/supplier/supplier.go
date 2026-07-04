package supplier

import (
	"errors"
	"net/http"
	"time"

	"github.com/dujiao-next/internal/http/handlers/shared"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Username    string `json:"username" binding:"required"`
	Email       string `json:"email" binding:"required"`
	Phone       string `json:"phone" binding:"required"`
	Password    string `json:"password" binding:"required"`
	DisplayName string `json:"display_name"`
	QQ          string `json:"qq"`
	Wechat      string `json:"wechat"`
	Remark      string `json:"remark"`
}

type loginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type supplierAccountResponse struct {
	ID             uint       `json:"id"`
	Username       string     `json:"username"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone"`
	DisplayName    string     `json:"display_name"`
	QQ             string     `json:"qq"`
	Wechat         string     `json:"wechat"`
	Status         string     `json:"status"`
	Remark         string     `json:"remark"`
	RejectedReason string     `json:"rejected_reason,omitempty"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type supplierPermissionResponse struct {
	CanViewTotalStock     bool `json:"can_view_total_stock"`
	CanAddStock           bool `json:"can_add_stock"`
	CanDeleteOwnStock     bool `json:"can_delete_own_stock"`
	CanViewOwnStockDetail bool `json:"can_view_own_stock_detail"`
	CanHandleAfterSale    bool `json:"can_handle_after_sale"`
	CanViewFullCard       bool `json:"can_view_full_card"`
}

type supplierSKUResponse struct {
	ID                 uint         `json:"id"`
	SKUCode            string       `json:"sku_code"`
	SpecValues         models.JSON  `json:"spec_values"`
	PriceAmount        models.Money `json:"price_amount"`
	ManualStockTotal   *int         `json:"manual_stock_total,omitempty"`
	ManualStockLocked  *int         `json:"manual_stock_locked,omitempty"`
	ManualStockSold    *int         `json:"manual_stock_sold,omitempty"`
	AutoStockAvailable *int64       `json:"auto_stock_available,omitempty"`
	AutoStockTotal     *int64       `json:"auto_stock_total,omitempty"`
	AutoStockLocked    *int64       `json:"auto_stock_locked,omitempty"`
	AutoStockSold      *int64       `json:"auto_stock_sold,omitempty"`
	IsActive           bool         `json:"is_active"`
	SortOrder          int          `json:"sort_order"`
}

type supplierProductResponse struct {
	ID                 uint                       `json:"id"`
	CategoryID         uint                       `json:"category_id"`
	Slug               string                     `json:"slug"`
	Title              models.JSON                `json:"title"`
	FulfillmentType    string                     `json:"fulfillment_type"`
	StockDisplayMode   string                     `json:"stock_display_mode"`
	ManualStockTotal   *int                       `json:"manual_stock_total,omitempty"`
	ManualStockLocked  *int                       `json:"manual_stock_locked,omitempty"`
	ManualStockSold    *int                       `json:"manual_stock_sold,omitempty"`
	AutoStockAvailable *int64                     `json:"auto_stock_available,omitempty"`
	AutoStockTotal     *int64                     `json:"auto_stock_total,omitempty"`
	AutoStockLocked    *int64                     `json:"auto_stock_locked,omitempty"`
	AutoStockSold      *int64                     `json:"auto_stock_sold,omitempty"`
	IsActive           bool                       `json:"is_active"`
	SortOrder          int                        `json:"sort_order"`
	Permission         supplierPermissionResponse `json:"permission"`
	SKUs               []supplierSKUResponse      `json:"skus,omitempty"`
	CreatedAt          time.Time                  `json:"created_at"`
	UpdatedAt          time.Time                  `json:"updated_at"`
}

// Register creates a supplier account in pending_review state.
func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}

	supplier, err := h.SupplierService.Register(service.SupplierRegisterInput{
		Username:    req.Username,
		Email:       req.Email,
		Phone:       req.Phone,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		QQ:          req.QQ,
		Wechat:      req.Wechat,
		Remark:      req.Remark,
	})
	if err != nil {
		respondSupplierError(c, err, "supplier registration failed")
		return
	}

	response.Success(c, gin.H{"supplier": newSupplierAccountResponse(supplier)})
}

// Login authenticates an active supplier and returns a supplier-scoped JWT.
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondBindError(c, err)
		return
	}

	result, err := h.SupplierService.Login(req.Login, req.Password)
	if err != nil {
		respondSupplierError(c, err, "supplier login failed")
		return
	}

	response.Success(c, gin.H{
		"supplier":   newSupplierAccountResponse(result.Supplier),
		"token":      result.Token,
		"expires_at": result.ExpiresAt,
	})
}

// Me returns the current supplier profile.
func (h *Handler) Me(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	supplier, err := h.SupplierService.GetSupplier(supplierID)
	if err != nil {
		respondSupplierError(c, err, "supplier profile fetch failed")
		return
	}
	response.Success(c, gin.H{"supplier": newSupplierAccountResponse(supplier)})
}

// ListProducts returns products explicitly authorized for the current supplier.
func (h *Handler) ListProducts(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	page, pageSize := shared.ParsePagination(c)
	accesses, total, err := h.SupplierService.ListSupplierProducts(supplierID, page, pageSize)
	if err != nil {
		respondSupplierError(c, err, "supplier products fetch failed")
		return
	}
	response.SuccessWithPage(c, newSupplierProductResponses(accesses), response.BuildPagination(page, pageSize, total))
}

// GetProduct returns a single authorized product for the current supplier.
func (h *Handler) GetProduct(c *gin.Context) {
	supplierID, ok := shared.GetSupplierID(c)
	if !ok {
		return
	}
	productID, err := shared.ParseParamUint(c, "id")
	if err != nil {
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid product id", nil)
		return
	}
	access, err := h.SupplierService.GetSupplierProduct(supplierID, productID)
	if err != nil {
		respondSupplierError(c, err, "supplier product fetch failed")
		return
	}
	response.Success(c, newSupplierProductResponse(*access))
}

func newSupplierAccountResponse(supplier *models.Supplier) supplierAccountResponse {
	if supplier == nil {
		return supplierAccountResponse{}
	}
	return supplierAccountResponse{
		ID:             supplier.ID,
		Username:       supplier.Username,
		Email:          supplier.Email,
		Phone:          supplier.Phone,
		DisplayName:    supplier.DisplayName,
		QQ:             supplier.QQ,
		Wechat:         supplier.Wechat,
		Status:         supplier.Status,
		Remark:         supplier.Remark,
		RejectedReason: supplier.RejectedReason,
		ReviewedAt:     supplier.ReviewedAt,
		LastLoginAt:    supplier.LastLoginAt,
		CreatedAt:      supplier.CreatedAt,
		UpdatedAt:      supplier.UpdatedAt,
	}
}

func newSupplierProductResponses(accesses []repository.SupplierProductAccess) []supplierProductResponse {
	result := make([]supplierProductResponse, 0, len(accesses))
	for _, access := range accesses {
		result = append(result, newSupplierProductResponse(access))
	}
	return result
}

func newSupplierProductResponse(access repository.SupplierProductAccess) supplierProductResponse {
	permission := newSupplierPermissionResponse(access.Permission)
	product := access.Product
	resp := supplierProductResponse{
		ID:               product.ID,
		CategoryID:       product.CategoryID,
		Slug:             product.Slug,
		Title:            product.TitleJSON,
		FulfillmentType:  product.FulfillmentType,
		StockDisplayMode: product.StockDisplayMode,
		IsActive:         product.IsActive,
		SortOrder:        product.SortOrder,
		Permission:       permission,
		CreatedAt:        product.CreatedAt,
		UpdatedAt:        product.UpdatedAt,
	}
	if access.Permission.CanViewTotalStock {
		resp.ManualStockTotal = intPtr(product.ManualStockTotal)
		resp.ManualStockLocked = intPtr(product.ManualStockLocked)
		resp.ManualStockSold = intPtr(product.ManualStockSold)
		resp.AutoStockAvailable = int64Ptr(product.AutoStockAvailable)
		resp.AutoStockTotal = int64Ptr(product.AutoStockTotal)
		resp.AutoStockLocked = int64Ptr(product.AutoStockLocked)
		resp.AutoStockSold = int64Ptr(product.AutoStockSold)
	}
	if len(product.SKUs) > 0 {
		resp.SKUs = make([]supplierSKUResponse, 0, len(product.SKUs))
		for _, sku := range product.SKUs {
			skuResp := supplierSKUResponse{
				ID:          sku.ID,
				SKUCode:     sku.SKUCode,
				SpecValues:  sku.SpecValuesJSON,
				PriceAmount: sku.PriceAmount,
				IsActive:    sku.IsActive,
				SortOrder:   sku.SortOrder,
			}
			if access.Permission.CanViewTotalStock {
				skuResp.ManualStockTotal = intPtr(sku.ManualStockTotal)
				skuResp.ManualStockLocked = intPtr(sku.ManualStockLocked)
				skuResp.ManualStockSold = intPtr(sku.ManualStockSold)
				skuResp.AutoStockAvailable = int64Ptr(sku.AutoStockAvailable)
				skuResp.AutoStockTotal = int64Ptr(sku.AutoStockTotal)
				skuResp.AutoStockLocked = int64Ptr(sku.AutoStockLocked)
				skuResp.AutoStockSold = int64Ptr(sku.AutoStockSold)
			}
			resp.SKUs = append(resp.SKUs, skuResp)
		}
	}
	return resp
}

func newSupplierPermissionResponse(permission models.SupplierProductPermission) supplierPermissionResponse {
	return supplierPermissionResponse{
		CanViewTotalStock:     permission.CanViewTotalStock,
		CanAddStock:           permission.CanAddStock,
		CanDeleteOwnStock:     permission.CanDeleteOwnStock,
		CanViewOwnStockDetail: permission.CanViewOwnStockDetail,
		CanHandleAfterSale:    permission.CanHandleAfterSale,
		CanViewFullCard:       permission.CanViewFullCard,
	}
}

func respondSupplierError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrSupplierFeatureDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier portal is disabled", nil)
	case errors.Is(err, service.ErrSupplierRegistrationDisabled):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier registration is disabled", nil)
	case errors.Is(err, service.ErrSupplierInvalid):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier input is invalid", nil)
	case errors.Is(err, service.ErrInvalidEmail):
		shared.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
	case errors.Is(err, service.ErrSupplierUsernameExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier username already exists", nil)
	case errors.Is(err, service.ErrSupplierEmailExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier email already exists", nil)
	case errors.Is(err, service.ErrSupplierPhoneExists):
		shared.RespondErrorWithMsg(c, response.CodeBadRequest, "supplier phone already exists", nil)
	case errors.Is(err, service.ErrWeakPassword):
		shared.RespondError(c, response.CodeBadRequest, "error.password_weak", nil)
	case errors.Is(err, service.ErrInvalidCredentials):
		shared.RespondError(c, response.CodeUnauthorized, "error.login_invalid", nil)
	case errors.Is(err, service.ErrSupplierNotActive):
		respondSupplierNotActive(c, err)
	case errors.Is(err, service.ErrSupplierPermissionDenied):
		shared.RespondErrorWithMsg(c, response.CodeForbidden, "supplier permission denied", nil)
	case errors.Is(err, service.ErrNotFound), errors.Is(err, service.ErrProductNotFound):
		shared.RespondError(c, response.CodeNotFound, "error.not_found", nil)
	default:
		shared.RespondErrorWithMsg(c, response.CodeInternal, fallback, err)
	}
}

func respondSupplierNotActive(c *gin.Context, err error) {
	status, ok := service.SupplierNotActiveStatus(err)
	if !ok || status == "" {
		status = models.SupplierStatusPendingReview
	}
	msg := supplierNotActiveMessage(status)
	c.JSON(http.StatusOK, response.Response{
		StatusCode: response.CodeForbidden,
		Msg:        msg,
		Data: gin.H{
			"error":           "supplier_not_active",
			"supplier_status": status,
			"message":         msg,
		},
	})
}

func supplierNotActiveMessage(status string) string {
	switch status {
	case models.SupplierStatusPendingReview:
		return "供应商账号待审核，请等待管理员审核通过"
	case models.SupplierStatusRejected:
		return "供应商账号审核未通过，请联系管理员"
	case models.SupplierStatusDisabled:
		return "供应商账号已禁用，请联系管理员"
	default:
		return "supplier is not active"
	}
}

func intPtr(value int) *int {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}
