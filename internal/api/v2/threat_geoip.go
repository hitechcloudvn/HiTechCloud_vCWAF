package v2

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// IP Reputation handlers

func ListIPReputation(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.Query("ip")
		if ip == "" {
			analytics, err := svc.GetAnalytics()
			if err != nil {
				c.JSON(http.StatusInternalServerError, models.ErrorResponse{
					Error:   "Internal Server Error",
					Message: err.Error(),
				})
				return
			}
			c.JSON(http.StatusOK, analytics)
			return
		}
		rep, err := svc.GetByIP(ip)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Not Found",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, rep)
	}
}

func AddIPReputation(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var ip models.IPReputation
		if err := c.ShouldBindJSON(&ip); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.Update(&ip); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "IP reputation added successfully",
			Data:    ip,
		})
	}
}

func CheckIPReputation(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.Query("ip")
		if ip == "" {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "IP address is required",
			})
			return
		}

		score, classification, err := svc.CheckIP(ip)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ip": ip, "score": score, "classification": classification})
	}
}

func GetIPReputationHistory(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.Query("ip")
		if ip == "" {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "IP address is required",
			})
			return
		}

		history, err := svc.GetHistory(ip, 100)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, history)
	}
}

func GetIPReputationSources(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		sources, err := svc.ListSources()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, sources)
	}
}

// Threat Intelligence handlers

func ListThreatFeeds(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		feeds, err := svc.ListFeeds()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, feeds)
	}
}

func CreateThreatFeed(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var feed models.ThreatFeed
		if err := c.ShouldBindJSON(&feed); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateFeed(&feed); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Threat feed created successfully",
			Data:    feed,
		})
	}
}

func ListThreatIOCs(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		feedID, _ := strconv.ParseInt(c.Query("feed_id"), 10, 64)
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "100"))
		iocs, _, err := svc.ListIOCs(feedID, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, iocs)
	}
}

func ImportThreatIOCs(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			FeedID int64                `json:"feed_id" binding:"required"`
			IOCs   []models.ThreatIOC   `json:"iocs" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		data, err := json.Marshal(req.IOCs)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Failed to marshal IOCs",
			})
			return
		}

		if err := svc.ImportIOCs(req.FeedID, data); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "IOCs imported successfully",
		})
	}
}

func SyncThreatFeed(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid feed ID",
			})
			return
		}

		if err := svc.SyncFeed(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Feed synced successfully",
		})
	}
}

// GeoIP handlers

func ListGeoBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		blocklist, err := svc.GetBlocklist(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, blocklist)
	}
}

func AddGeoBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var entry models.GeoBlocklist
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.AddBlocklistEntry(&entry); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Geo blocklist entry added successfully",
			Data:    entry,
		})
	}
}

func ListASNBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		blocklist, err := svc.GetASNBlocklist(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, blocklist)
	}
}

func AddASNBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var entry models.ASNBlocklist
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.BlockASN(int(entry.TenantID), entry.ASN, entry.Org, entry.Action, entry.Description); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "ASN blocklist entry added successfully",
			Data:    entry,
		})
	}
}

func GetGeoAnalytics(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		siteID, _ := strconv.ParseInt(c.Query("site_id"), 10, 64)
		days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
		analytics, err := svc.GetAnalytics(siteID, days)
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
