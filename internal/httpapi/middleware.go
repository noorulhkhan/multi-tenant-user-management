package httpapi

import (
	"net/http"
	"strings"

	"github.com/noorulhkhan/multi-tenant-user-management/internal/config"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/models"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/security"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Auth(cfg config.Config, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		claims, err := security.Parse(h, cfg.AccessSecret, "access")
		if err != nil {
			fail(c, http.StatusUnauthorized, "unauthorized", "A valid access token is required")
			return
		}
		var tenant models.Tenant
		if err := db.First(&tenant, claims.TenantID).Error; err != nil || tenant.Status != "active" {
			fail(c, 401, "tenant_unavailable", "Tenant is unavailable")
			return
		}
		var membership models.Membership
		if err := db.Where("tenant_id = ? AND user_id = ?", claims.TenantID, claims.UserID).First(&membership).Error; err != nil {
			fail(c, 401, "membership_required", "User is not a member of this tenant")
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Next()
	}
}
func RequirePermission(db *gorm.DB, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tid, _ := c.Get("tenant_id")
		uid, _ := c.Get("user_id")
		var count int64
		err := db.Table("user_roles ur").Joins("JOIN role_permissions rp ON rp.role_id = ur.role_id").Joins("JOIN permissions p ON p.id = rp.permission_id").
			Where("ur.tenant_id = ? AND ur.user_id = ? AND p.code = ?", tid, uid, permission).Count(&count).Error
		if err != nil || count == 0 {
			fail(c, http.StatusForbidden, "forbidden", "Required permission is missing")
			return
		}
		c.Next()
	}
}
