package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// GraphQL Security handlers

func ListGraphQLConfigs(svc *services.GraphQLSecurityService) gin.HandlerFunc {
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

func CreateGraphQLConfig(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config models.GraphQLConfig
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
			Message: "GraphQL config created successfully",
			Data:    config,
		})
	}
}

func GetGraphQLLogs(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		configID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		logs, err := svc.GetLogs(configID, 100)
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

func GetGraphQLAnalytics(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		configID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
		analytics, err := svc.GetAnalytics(configID, days)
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

func AnalyzeGraphQLQuery(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		configID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		var req struct {
			Query     string                 `json:"query" binding:"required"`
			Variables map[string]interface{} `json:"variables"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		result, err := svc.AnalyzeQuery(configID, req.Query, req.Variables)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}
