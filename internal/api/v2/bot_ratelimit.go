package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// Bot Management handlers

func ListBotRules(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		rules, err := svc.ListRules(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, rules)
	}
}

func CreateBotRule(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var rule models.BotRule
		if err := c.ShouldBindJSON(&rule); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateRule(&rule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Bot rule created successfully",
			Data:    rule,
		})
	}
}

func CreateBotFingerprint(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var fp models.BotFingerprint
		if err := c.ShouldBindJSON(&fp); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.RecordFingerprint(&fp); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Bot fingerprint created successfully",
			Data:    fp,
		})
	}
}

func ListBotAllowlist(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		allowlist, err := svc.ListAllowlist(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, allowlist)
	}
}

func GetBotAnalytics(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
		analytics, err := svc.GetAnalytics(tenantID, days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, analytics)
	}
}

// Rate Limit handlers

func ListRateLimitRules(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		rules, err := svc.ListRules(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, rules)
	}
}

func CreateRateLimitRule(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var rule models.RateLimitRule
		if err := c.ShouldBindJSON(&rule); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateRule(&rule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Rate limit rule created successfully",
			Data:    rule,
		})
	}
}

func GetRateLimitLogs(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		analytics, err := svc.GetAnalytics(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, analytics)
	}
}
