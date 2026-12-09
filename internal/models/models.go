package models

import (
	"gorm.io/gorm"
	"time"
)

type Tenant struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:150;not null" json:"name"`
	Code      string    `gorm:"size:60;not null;uniqueIndex" json:"code"`
	Status    string    `gorm:"size:20;not null;default:active;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Email        string         `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PasswordHash string         `gorm:"not null" json:"-"`
	Name         string         `gorm:"size:150;not null" json:"name"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
type Membership struct {
	ID        uint `gorm:"primaryKey"`
	TenantID  uint `gorm:"not null;uniqueIndex:idx_tenant_user"`
	UserID    uint `gorm:"not null;uniqueIndex:idx_tenant_user"`
	CreatedAt time.Time
}
type Role struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TenantID    uint      `gorm:"not null;uniqueIndex:idx_tenant_role"`
	Name        string    `gorm:"size:100;not null;uniqueIndex:idx_tenant_role" json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
type Permission struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"size:120;not null;uniqueIndex" json:"code"`
	Description string `json:"description"`
}
type RolePermission struct {
	RoleID       uint `gorm:"primaryKey"`
	PermissionID uint `gorm:"primaryKey"`
}
type UserRole struct {
	ID       uint `gorm:"primaryKey"`
	TenantID uint `gorm:"not null;index"`
	UserID   uint `gorm:"not null;index"`
	RoleID   uint `gorm:"not null;index"`
}
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index"`
	TenantID  uint      `gorm:"not null;index"`
	TokenHash string    `gorm:"size:64;not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null;index"`
	RevokedAt *time.Time
	CreatedAt time.Time
}
type AuditLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TenantID    *uint     `gorm:"index" json:"tenant_id"`
	ActorUserID *uint     `json:"actor_user_id"`
	Action      string    `gorm:"size:100;not null" json:"action"`
	TargetType  string    `gorm:"size:80" json:"target_type"`
	TargetID    string    `gorm:"size:80" json:"target_id"`
	CreatedAt   time.Time `json:"created_at"`
}
