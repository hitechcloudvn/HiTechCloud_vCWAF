package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// SIEM handlers

func ListSIEMConfigs(svc *services.SIEMService) gin.HandlerFunc {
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

func CreateSIEMConfig(svc *services.SIEMService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config models.SIEMConfig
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
			Message: "SIEM config created successfully",
			Data:    config,
		})
	}
}

func TestSIEMConnection(svc *services.SIEMService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid SIEM config ID",
			})
			return
		}

		if err := svc.TestConnection(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Connection Failed",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "SIEM connection test successful",
		})
	}
}

func GetSIEMLogs(svc *services.SIEMService) gin.HandlerFunc {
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

// Syslog handlers

func ListSyslogConfigs(svc *services.SyslogService) gin.HandlerFunc {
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

func CreateSyslogConfig(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config models.SyslogConfig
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
			Message: "Syslog config created successfully",
			Data:    config,
		})
	}
}

func TestSyslogConnection(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid syslog config ID",
			})
			return
		}

		if err := svc.TestConnection(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Connection Failed",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Syslog connection test successful",
		})
	}
}

func ListSyslogTemplates(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		templates, err := svc.GetTemplates()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, templates)
	}
}

// OpenTelemetry handlers

func GetOTELConfig(svc *services.OpenTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := svc.GetConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, config)
	}
}

func UpdateOTELConfig(svc *services.OpenTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config map[string]interface{}
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.UpdateConfig(config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "OpenTelemetry config updated successfully",
		})
	}
}
