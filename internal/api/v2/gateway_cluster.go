package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// Gateway handlers

func ListGatewayRoutes(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		routes, err := svc.ListRoutes(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, routes)
	}
}

func CreateGatewayRoute(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var route models.GatewayRoute
		if err := c.ShouldBindJSON(&route); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateRoute(&route); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Gateway route created successfully",
			Data:    route,
		})
	}
}

func GetGatewayRoute(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid route ID",
			})
			return
		}

		route, err := svc.GetRouteByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "Not Found",
				Message: "Gateway route not found",
			})
			return
		}

		c.JSON(http.StatusOK, route)
	}
}

func UpdateGatewayRoute(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid route ID",
			})
			return
		}

		var route models.GatewayRoute
		if err := c.ShouldBindJSON(&route); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		route.ID = id
		if err := svc.UpdateRoute(&route); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Gateway route updated successfully",
			Data:    route,
		})
	}
}

func DeleteGatewayRoute(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: "Invalid route ID",
			})
			return
		}

		if err := svc.DeleteRoute(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Gateway route deleted successfully",
		})
	}
}

func ListGatewayConsumers(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		consumers, err := svc.ListConsumers(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, consumers)
	}
}

func CreateGatewayConsumer(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var consumer models.GatewayConsumer
		if err := c.ShouldBindJSON(&consumer); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreateConsumer(&consumer); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Gateway consumer created successfully",
			Data:    consumer,
		})
	}
}

func ListGatewayPlugins(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		plugins, err := svc.ListPlugins(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, plugins)
	}
}

func CreateGatewayPlugin(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var plugin models.GatewayPlugin
		if err := c.ShouldBindJSON(&plugin); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.CreatePlugin(&plugin); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Gateway plugin created successfully",
			Data:    plugin,
		})
	}
}

func GetGatewayAnalytics(svc *services.GatewayService) gin.HandlerFunc {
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

// Cluster handlers

func ListClusterNodes(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		nodes, err := svc.ListNodes()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, nodes)
	}
}

func AddClusterNode(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var node models.ClusterNode
		if err := c.ShouldBindJSON(&node); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "Bad Request",
				Message: err.Error(),
			})
			return
		}

		if err := svc.AddNode(&node); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, models.SuccessResponse{
			Success: true,
			Message: "Cluster node added successfully",
			Data:    node,
		})
	}
}

func GetClusterHealth(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		health, err := svc.GetClusterHealth()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, health)
	}
}

func ForceClusterSync(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := svc.ForceSync(); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.SuccessResponse{
			Success: true,
			Message: "Cluster sync initiated",
		})
	}
}

func GetClusterStatus(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		status, err := svc.GetClusterStatus()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, status)
	}
}
