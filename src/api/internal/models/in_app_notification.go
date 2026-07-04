package models

import "time"

// InAppNotification is separate from outbound notification delivery logs and
// supports unread state and navigation for users, suppliers, and admins.
type InAppNotification struct {
	ID            uint       `gorm:"primarykey" json:"id"`
	RecipientType string     `gorm:"type:varchar(32);index:idx_in_app_recipient;not null" json:"recipient_type"`
	RecipientID   uint       `gorm:"index:idx_in_app_recipient;not null" json:"recipient_id"`
	EventType     string     `gorm:"type:varchar(100);index;not null" json:"event_type"`
	BizType       string     `gorm:"type:varchar(100);index;not null;default:''" json:"biz_type"`
	BizID         uint       `gorm:"index;not null;default:0" json:"biz_id"`
	Title         string     `gorm:"type:text;not null" json:"title"`
	Body          string     `gorm:"type:text;not null" json:"body"`
	ActionURL     string     `gorm:"type:varchar(500);not null;default:''" json:"action_url"`
	DedupeKey     string     `gorm:"type:varchar(128);index;not null;default:''" json:"-"`
	ReadAt        *time.Time `gorm:"index" json:"read_at,omitempty"`
	CreatedAt     time.Time  `gorm:"index" json:"created_at"`
}

func (InAppNotification) TableName() string {
	return "in_app_notifications"
}
