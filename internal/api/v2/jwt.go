package v2

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// JWT Security handlers

func ListJWTConfigs(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		configs, err := svc.ListConfigs(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, configs)
	}
}

func CreateJWTConfig(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config models.JWTConfig
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateConfig(&config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "JWT config created successfully",
			Data:    config,
		})
	}
}

func RevokeJWT(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Token   string `json:"token" binding:"required"`
			Reason  string `json:"reason"`
			Expires int64  `json:"expires"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.RevokeJWT(req.Token, time.Unix(req.Expires, 0), req.Reason); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "JWT revoked successfully",
		})
	}
}

func ValidateJWT(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Token string `json:"token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		valid, details, err := svc.ValidateJWT(req.Token, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"valid": valid, "details": details})
	}
}

func GetJWTAuditLog(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		logs, _, err := svc.ListRevokedJWTs(1, 100)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, logs)
	}
}
