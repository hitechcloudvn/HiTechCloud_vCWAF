package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// Backup handlers

func CreateBackup(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			TenantID int64                  `json:"tenant_id"`
			Name     string                 `json:"name" binding:"required"`
			Type     string                 `json:"type"`
			Includes map[string]interface{} `json:"includes"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if req.Type == "" {
			req.Type = "full"
		}

		backup, err := svc.Create(req.TenantID, req.Name, req.Type, req.Includes)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Backup created successfully",
			Data:    backup,
		})
	}
}

func ListBackups(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
		backups, _, err := svc.List(tenantID, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, backups)
	}
}

func RestoreBackup(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid backup ID",
			})
			return
		}

		if err := svc.Restore(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Backup restored successfully",
		})
	}
}

func DeleteBackup(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid backup ID",
			})
			return
		}

		if err := svc.Delete(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Backup deleted successfully",
		})
	}
}

// Schedule handlers

func CreateBackupSchedule(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			TenantID      int64  `json:"tenant_id"`
			Name          string `json:"name" binding:"required"`
			Schedule      string `json:"schedule" binding:"required"`
			Type          string `json:"type"`
			RetentionDays int    `json:"retention_days"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		schedule := &models.BackupSchedule{
			TenantID:      req.TenantID,
			Name:          req.Name,
			Schedule:      req.Schedule,
			Type:          req.Type,
			RetentionDays: req.RetentionDays,
			Enabled:       true,
		}
		if err := svc.UpdateSchedule(req.TenantID, schedule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Backup schedule created successfully",
			Data:    schedule,
		})
	}
}

func ListBackupSchedules(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		schedule, err := svc.GetSchedule(tenantID)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Not Found",
				Message: "No schedule found",
			})
			return
		}

		c.JSON(http.StatusOK, schedule)
	}
}
