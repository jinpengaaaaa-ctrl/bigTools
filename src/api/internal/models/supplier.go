package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	SupplierStatusPendingReview = "pending_review"
	SupplierStatusActive        = "active"
	SupplierStatusRejected      = "rejected"
	SupplierStatusDisabled      = "disabled"
)

// Supplier is an independently authenticated stock provider.
type Supplier struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	Username           string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"username"`
	Email              string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash       string         `gorm:"not null" json:"-"`
	DisplayName        string         `gorm:"type:varchar(150);not null;default:''" json:"display_name"`
	QQ                 string         `gorm:"type:varchar(64);not null;default:''" json:"qq"`
	Wechat             string         `gorm:"type:varchar(100);not null;default:''" json:"wechat"`
	Phone              string         `gorm:"type:varchar(32);not null;default:''" json:"phone"`
	Status             string         `gorm:"type:varchar(32);index;not null;default:'pending_review'" json:"status"`
	Remark             string         `gorm:"type:text;not null;default:''" json:"remark"`
	AdminNote          string         `gorm:"type:text;not null;default:''" json:"-"`
	ReviewedByAdminID  *uint          `gorm:"index" json:"reviewed_by_admin_id,omitempty"`
	ReviewedAt         *time.Time     `gorm:"index" json:"reviewed_at,omitempty"`
	RejectedReason     string         `gorm:"type:text;not null;default:''" json:"rejected_reason,omitempty"`
	TokenVersion       uint64         `gorm:"not null;default:0" json:"-"`
	TokenInvalidBefore *time.Time     `gorm:"index" json:"-"`
	LastLoginAt        *time.Time     `gorm:"index" json:"last_login_at,omitempty"`
	CreatedAt          time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"index" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Supplier) TableName() string {
	return "suppliers"
}

// SupplierProductPermission limits which products a supplier may manage.
type SupplierProductPermission struct {
	ID                    uint           `gorm:"primarykey" json:"id"`
	SupplierID            uint           `gorm:"uniqueIndex:idx_supplier_product_permission;not null" json:"supplier_id"`
	ProductID             uint           `gorm:"uniqueIndex:idx_supplier_product_permission;not null" json:"product_id"`
	CanViewTotalStock     bool           `gorm:"not null;default:false" json:"can_view_total_stock"`
	CanAddStock           bool           `gorm:"not null;default:false" json:"can_add_stock"`
	CanDeleteOwnStock     bool           `gorm:"not null;default:false" json:"can_delete_own_stock"`
	CanViewOwnStockDetail bool           `gorm:"not null;default:false" json:"can_view_own_stock_detail"`
	CanHandleAfterSale    bool           `gorm:"not null;default:false" json:"can_handle_after_sale"`
	CanViewFullCard       bool           `gorm:"not null;default:false" json:"can_view_full_card"`
	GrantedBy             uint           `gorm:"index;not null;default:0" json:"granted_by"`
	CreatedAt             time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt             time.Time      `gorm:"index" json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`

	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (SupplierProductPermission) TableName() string {
	return "supplier_product_permissions"
}
