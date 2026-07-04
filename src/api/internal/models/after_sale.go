package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	AfterSaleStatusPending          = "pending"
	AfterSaleStatusProcessing       = "processing"
	AfterSaleStatusWaitingUser      = "waiting_user"
	AfterSaleStatusWaitingSupplier  = "waiting_supplier"
	AfterSaleStatusSupplierResolved = "supplier_resolved"
	AfterSaleStatusResolved         = "resolved"
	AfterSaleStatusRejected         = "rejected"
	AfterSaleStatusClosed           = "closed"

	AfterSaleVisibilityPublic   = "public"
	AfterSaleVisibilityInternal = "internal"
	AfterSaleVisibilitySupplier = "supplier"

	AfterSaleMessageTypeUser     = "user_message"
	AfterSaleMessageTypeAdmin    = "admin_message"
	AfterSaleMessageTypeInternal = "internal_note"
	AfterSaleMessageTypeSupplier = "supplier_message"
	AfterSaleMessageTypeSystem   = "system"
)

// AfterSaleTicket links a support request to immutable order and product
// references. Card-secret values are never stored on the ticket.
type AfterSaleTicket struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	TicketNo          string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"ticket_no"`
	ReporterType      string         `gorm:"type:varchar(32);index;not null" json:"reporter_type"`
	UserID            *uint          `gorm:"index" json:"user_id,omitempty"`
	OrderID           uint           `gorm:"index;not null" json:"order_id"`
	OrderItemID       uint           `gorm:"index;not null" json:"order_item_id"`
	ProductID         uint           `gorm:"index;not null" json:"product_id"`
	SKUID             uint           `gorm:"column:sku_id;index;not null;default:0" json:"sku_id"`
	CardSecretID      *uint          `gorm:"index" json:"card_secret_id,omitempty"`
	CardHash          string         `gorm:"type:varchar(128);index;not null;default:''" json:"-"`
	SupplierID        *uint          `gorm:"index" json:"supplier_id,omitempty"`
	AssignedAdminID   *uint          `gorm:"index" json:"assigned_admin_id,omitempty"`
	Status            string         `gorm:"type:varchar(32);index;not null;default:'pending'" json:"status"`
	Reason            string         `gorm:"type:varchar(100);index;not null" json:"reason"`
	Description       string         `gorm:"type:text;not null" json:"description"`
	DesiredResolution string         `gorm:"type:varchar(100);not null;default:''" json:"desired_resolution"`
	ContactJSON       JSON           `gorm:"type:json" json:"contact"`
	ResolvedAt        *time.Time     `gorm:"index" json:"resolved_at,omitempty"`
	ClosedAt          *time.Time     `gorm:"index" json:"closed_at,omitempty"`
	CreatedAt         time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"index" json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (AfterSaleTicket) TableName() string {
	return "after_sale_tickets"
}

// AfterSaleMessage stores public, supplier-visible, or internal discussion.
type AfterSaleMessage struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	TicketID        uint      `gorm:"index;not null" json:"ticket_id"`
	ActorType       string    `gorm:"type:varchar(32);index;not null" json:"actor_type"`
	ActorID         uint      `gorm:"index;not null;default:0" json:"actor_id"`
	MessageType     string    `gorm:"type:varchar(40);index;not null;default:''" json:"message_type"`
	Visibility      string    `gorm:"type:varchar(32);index;not null" json:"visibility"`
	Content         string    `gorm:"type:text;not null" json:"content"`
	AttachmentsJSON JSON      `gorm:"type:json" json:"attachments"`
	CreatedAt       time.Time `gorm:"index" json:"created_at"`
}

func (AfterSaleMessage) TableName() string {
	return "after_sale_messages"
}

// AfterSaleStatusHistory is an immutable status and assignment audit trail.
type AfterSaleStatusHistory struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TicketID   uint      `gorm:"index;not null" json:"ticket_id"`
	FromStatus string    `gorm:"type:varchar(32);index;not null;default:''" json:"from_status"`
	ToStatus   string    `gorm:"type:varchar(32);index;not null" json:"to_status"`
	ActorType  string    `gorm:"type:varchar(32);index;not null" json:"actor_type"`
	ActorID    uint      `gorm:"index;not null;default:0" json:"actor_id"`
	RequestID  string    `gorm:"type:varchar(64);index;not null;default:''" json:"request_id"`
	Remark     string    `gorm:"type:text;not null;default:''" json:"remark"`
	DetailJSON JSON      `gorm:"type:json" json:"detail"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

func (AfterSaleStatusHistory) TableName() string {
	return "after_sale_status_histories"
}

// AfterSaleAttachment references a validated upload without duplicating file
// contents in the database.
type AfterSaleAttachment struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TicketID     uint      `gorm:"index;not null" json:"ticket_id"`
	MessageID    *uint     `gorm:"index" json:"message_id,omitempty"`
	UploaderType string    `gorm:"type:varchar(32);index;not null" json:"uploader_type"`
	UploaderID   uint      `gorm:"index;not null;default:0" json:"uploader_id"`
	Path         string    `gorm:"type:varchar(500);not null" json:"path"`
	MimeType     string    `gorm:"type:varchar(100);not null" json:"mime_type"`
	Size         int64     `gorm:"not null;default:0" json:"size"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
}

func (AfterSaleAttachment) TableName() string {
	return "after_sale_attachments"
}
