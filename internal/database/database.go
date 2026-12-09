package database

import (
	// "github.com/noorulhkhan/multi-tenant-user-management/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"time"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}
// func AutoMigrate(db *gorm.DB) error {
// 	return db.AutoMigrate(&models.Tenant{}, &models.User{}, &models.Membership{}, &models.Role{}, &models.Permission{}, &models.RolePermission{}, &models.UserRole{}, &models.RefreshToken{}, &models.AuditLog{})
// }
