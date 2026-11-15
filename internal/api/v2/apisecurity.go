package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// API Security handlers

func ListAPIDefinitions(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		apis, err := svc.ListDefinitions(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, apis)
	}
}

func CreateAPIDefinition(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var api models.APIDefinition
		if err := c.ShouldBindJSON(&api); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateDefinition(&api); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "API definition created successfully",
			Data:    api,
		})
	}
}

func CreateAPIKey(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var apiKey models.APIKey
		if err := c.ShouldBindJSON(&apiKey); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateKey(&apiKey); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "API key created successfully",
			Data:    apiKey,
		})
	}
}

func ListAPIKeys(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		keys, err := svc.ListKeys(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, keys)
	}
}

func GetAPIRequestLogs(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		siteID, _ := strconv.ParseInt(c.Query("site_id"), 10, 64)
		days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
		analytics, err := svc.GetRequestAnalytics(siteID, days)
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

func GetAPIAnalytics(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		siteID, _ := strconv.ParseInt(c.Query("site_id"), 10, 64)
		days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
		analytics, err := svc.GetRequestAnalytics(siteID, days)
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
