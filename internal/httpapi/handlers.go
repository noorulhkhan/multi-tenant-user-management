package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/noorulhkhan/multi-tenant-user-management/internal/config"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/models"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/security"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Register(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=10"`
			Name     string `json:"name" binding:"required"`
			TenantID uint   `json:"tenant_id" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "Valid email, name, tenant_id and password (10+ chars) are required")
			return
		}
		var t models.Tenant
		if db.First(&t, in.TenantID).Error != nil || t.Status != "active" {
			fail(c, 404, "not_found", "Tenant not found")
			return
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(c, 500, "internal_error", "Could not hash password")
			return
		}
		u := models.User{Email: strings.ToLower(in.Email), Name: in.Name, PasswordHash: string(hash)}
		if e = db.Create(&u).Error; e != nil {
			fail(c, 409, "conflict", "Email may already be registered")
			return
		}
		db.Create(&models.Membership{TenantID: t.ID, UserID: u.ID})
		tid := t.ID
		audit(db, &tid, nil, "user.register", "user", u.ID)
		c.JSON(201, gin.H{"data": gin.H{"id": u.ID, "email": u.Email, "name": u.Name}})
	}
}
func Login(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
			TenantID uint   `json:"tenant_id" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "email, password and tenant_id are required")
			return
		}
		var u models.User
		var t models.Tenant
		var m models.Membership
		if db.Where("email = ?", strings.ToLower(in.Email)).First(&u).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil ||
			db.First(&t, in.TenantID).Error != nil || t.Status != "active" || db.Where("tenant_id=? AND user_id=?", t.ID, u.ID).First(&m).Error != nil {
			fail(c, 401, "invalid_credentials", "Invalid credentials or tenant membership")
			return
		}
		access, e := security.Generate(u.ID, t.ID, "access", cfg.AccessTTL, cfg.AccessSecret)
		if e != nil {
			fail(c, 500, "token_error", "Could not issue token")
			return
		}
		refresh, e := security.Generate(u.ID, t.ID, "refresh", cfg.RefreshTTL, cfg.RefreshSecret)
		if e != nil {
			fail(c, 500, "token_error", "Could not issue token")
			return
		}
		db.Create(&models.RefreshToken{UserID: u.ID, TenantID: t.ID, TokenHash: security.HashToken(refresh), ExpiresAt: time.Now().Add(cfg.RefreshTTL)})
		tid := t.ID
		uid := u.ID
		audit(db, &tid, &uid, "auth.login", "user", u.ID)
		ok(c, gin.H{"access_token": access, "refresh_token": refresh, "token_type": "Bearer", "expires_in": int(cfg.AccessTTL.Seconds()), "tenant_id": t.ID})
	}
}
func Refresh(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "refresh_token is required")
			return
		}
		cl, e := security.Parse(in.RefreshToken, cfg.RefreshSecret, "refresh")
		if e != nil {
			fail(c, 401, "invalid_token", "Invalid refresh token")
			return
		}
		var stored models.RefreshToken
		if db.Where("token_hash=? AND user_id=? AND tenant_id=? AND revoked_at IS NULL AND expires_at>?", security.HashToken(in.RefreshToken), cl.UserID, cl.TenantID, time.Now()).First(&stored).Error != nil {
			fail(c, 401, "invalid_token", "Refresh token is expired or revoked")
			return
		}
		now := time.Now()
		db.Model(&stored).Update("revoked_at", &now)
		a, _ := security.Generate(cl.UserID, cl.TenantID, "access", cfg.AccessTTL, cfg.AccessSecret)
		r, _ := security.Generate(cl.UserID, cl.TenantID, "refresh", cfg.RefreshTTL, cfg.RefreshSecret)
		db.Create(&models.RefreshToken{UserID: cl.UserID, TenantID: cl.TenantID, TokenHash: security.HashToken(r), ExpiresAt: time.Now().Add(cfg.RefreshTTL)})
		ok(c, gin.H{"access_token": a, "refresh_token": r, "token_type": "Bearer", "expires_in": int(cfg.AccessTTL.Seconds())})
	}
}
func Logout(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "refresh_token is required")
			return
		}
		now := time.Now()
		res := db.Model(&models.RefreshToken{}).Where("token_hash=? AND tenant_id=? AND revoked_at IS NULL", security.HashToken(in.RefreshToken), c.GetUint("tenant_id")).Update("revoked_at", &now)
		if res.Error != nil {
			fail(c, 500, "internal_error", "Logout failed")
			return
		}
		ok(c, gin.H{"logged_out": true})
	}
}
func ListUsers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tid := c.GetUint("tenant_id")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 100 {
			limit = 20
		}
		q := db.Model(&models.User{}).Joins("JOIN memberships m ON m.user_id = users.id").Where("m.tenant_id = ?", tid)
		if s := c.Query("q"); s != "" {
			q = q.Where("users.email ILIKE ? OR users.name ILIKE ?", "%"+s+"%", "%"+s+"%")
		}
		var total int64
		q.Count(&total)
		var users []models.User
		if e := q.Order("users.id DESC").Limit(limit).Offset((page - 1) * limit).Find(&users).Error; e != nil {
			fail(c, 500, "database_error", "Could not list users")
			return
		}
		ok(c, gin.H{"items": users, "page": page, "limit": limit, "total": total})
	}
}
func CreateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Email    string `json:"email" binding:"required,email"`
			Name     string `json:"name" binding:"required"`
			Password string `json:"password" binding:"required,min=10"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "Valid email, name and password (10+ chars) are required")
			return
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if e != nil {
			fail(c, 500, "internal_error", "Password hashing failed")
			return
		}
		u := models.User{Email: strings.ToLower(in.Email), Name: in.Name, PasswordHash: string(hash)}
		if e = db.Create(&u).Error; e != nil {
			fail(c, 409, "conflict", "Email may already exist")
			return
		}
		tid := c.GetUint("tenant_id")
		db.Create(&models.Membership{TenantID: tid, UserID: u.ID})
		uid := c.GetUint("user_id")
		audit(db, &tid, &uid, "user.create", "user", u.ID)
		c.JSON(201, gin.H{"data": gin.H{"id": u.ID, "email": u.Email, "name": u.Name}})
	}
}
func UpdateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, e := strconv.ParseUint(c.Param("id"), 10, 64)
		if e != nil {
			fail(c, 400, "invalid_id", "Invalid user ID")
			return
		}
		tid := c.GetUint("tenant_id")
		var m models.Membership
		if db.Where("tenant_id=? AND user_id=?", tid, id).First(&m).Error != nil {
			fail(c, 404, "not_found", "User not found")
			return
		}
		var in struct {
			Name string `json:"name" binding:"required"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "name is required")
			return
		}
		var u models.User
		if db.First(&u, id).Error != nil {
			fail(c, 404, "not_found", "User not found")
			return
		}
		u.Name = in.Name
		db.Save(&u)
		uid := c.GetUint("user_id")
		audit(db, &tid, &uid, "user.update", "user", uint(id))
		ok(c, u)
	}
}
func DeleteUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, e := strconv.ParseUint(c.Param("id"), 10, 64)
		if e != nil {
			fail(c, 400, "invalid_id", "Invalid user ID")
			return
		}
		tid := c.GetUint("tenant_id")
		var m models.Membership
		if db.Where("tenant_id=? AND user_id=?", tid, id).First(&m).Error != nil {
			fail(c, 404, "not_found", "User not found")
			return
		}
		if e := db.Delete(&models.User{}, id).Error; e != nil {
			fail(c, 500, "database_error", "Delete failed")
			return
		}
		uid := c.GetUint("user_id")
		audit(db, &tid, &uid, "user.soft_delete", "user", uint(id))
		c.Status(http.StatusNoContent)
	}
}
func CreateRole(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Name        string   `json:"name" binding:"required"`
			Description string   `json:"description"`
			Permissions []string `json:"permissions"`
		}
		if c.ShouldBindJSON(&in) != nil {
			fail(c, 400, "validation_error", "name is required")
			return
		}
		tid := c.GetUint("tenant_id")
		role := models.Role{TenantID: tid, Name: in.Name, Description: in.Description}
		if e := db.Create(&role).Error; e != nil {
			fail(c, 409, "conflict", "Role already exists")
			return
		}
		for _, code := range in.Permissions {
			var p models.Permission
			if db.Where("code=?", code).First(&p).Error == nil {
				db.Create(&models.RolePermission{RoleID: role.ID, PermissionID: p.ID})
			}
		}
		uid := c.GetUint("user_id")
		audit(db, &tid, &uid, "role.create", "role", role.ID)
		c.JSON(201, gin.H{"data": role})
	}
}
func AssignRole(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rid, e1 := strconv.ParseUint(c.Param("id"), 10, 64)
		uid, e2 := strconv.ParseUint(c.Param("user_id"), 10, 64)
		tid := c.GetUint("tenant_id")
		if e1 != nil || e2 != nil {
			fail(c, 400, "invalid_id", "Invalid role or user ID")
			return
		}
		var role models.Role
		var membership models.Membership
		if db.Where("id=? AND tenant_id=?", rid, tid).First(&role).Error != nil || db.Where("tenant_id=? AND user_id=?", tid, uid).First(&membership).Error != nil {
			fail(c, 404, "not_found", "Role or user not found")
			return
		}
		if e := db.FirstOrCreate(&models.UserRole{}, models.UserRole{TenantID: tid, UserID: uint(uid), RoleID: uint(rid)}).Error; e != nil {
			fail(c, 500, "database_error", "Assignment failed")
			return
		}
		actor := c.GetUint("user_id")
		audit(db, &tid, &actor, "role.assign", "user", uint(uid))
		ok(c, gin.H{"assigned": true})
	}
}
func ListAudit(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var rows []models.AuditLog
		tid := c.GetUint("tenant_id")
		if e := db.Where("tenant_id=?", tid).Order("created_at DESC").Limit(100).Find(&rows).Error; e != nil {
			fail(c, 500, "database_error", "Could not read audit log")
			return
		}
		ok(c, rows)
	}
}
