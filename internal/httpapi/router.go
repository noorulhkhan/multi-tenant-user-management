package httpapi

import (
	"github.com/noorulhkhan/multi-tenant-user-management/internal/config"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
)

func NewRouter(db *gorm.DB, cfg config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.GET("/health", func(c *gin.Context) { ok(c, gin.H{"status": "ok"}) })
	r.POST("/api/v1/tenants", func(c *gin.Context) {
		var in struct {
			Name string `json:"name" binding:"required"`
			Code string `json:"code" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "name and code are required")
			return
		}
		t := models.Tenant{Name: in.Name, Code: in.Code, Status: "active"}
		if err := db.Create(&t).Error; err != nil {
			fail(c, 409, "tenant_conflict", "Could not create tenant; code may already exist")
			return
		}
		audit(db, nil, nil, "tenant.create", "tenant", t.ID)
		c.JSON(201, gin.H{"data": t})
	})
	r.POST("/api/v1/auth/register", Register(db))
	r.POST("/api/v1/auth/login", Login(db, cfg))
	auth := r.Group("/api/v1")
	auth.Use(Auth(cfg, db))
	auth.POST("/auth/refresh", Refresh(db, cfg))
	auth.POST("/auth/logout", Logout(db))
	auth.GET("/users", RequirePermission(db, "user:read"), ListUsers(db))
	auth.POST("/users", RequirePermission(db, "user:create"), CreateUser(db))
	auth.PUT("/users/:id", RequirePermission(db, "user:update"), UpdateUser(db))
	auth.DELETE("/users/:id", RequirePermission(db, "user:delete"), DeleteUser(db))
	auth.POST("/roles", RequirePermission(db, "role:create"), CreateRole(db))
	auth.POST("/roles/:id/assign/:user_id", RequirePermission(db, "role:assign"), AssignRole(db))
	auth.GET("/audit-logs", RequirePermission(db, "audit:read"), ListAudit(db))
	return r
}
func audit(db *gorm.DB, tid, actor *uint, action, target string, id uint) {
	db.Create(&models.AuditLog{TenantID: tid, ActorUserID: actor, Action: action, TargetType: target, TargetID: fmtUint(id)})
}
func fmtUint(v uint) string { return strconv.FormatUint(uint64(v), 10) }
