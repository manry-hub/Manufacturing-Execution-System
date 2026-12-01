package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mes/backend/internal/integration"
)

func registerPhase7Routes(v1 *gin.RouterGroup, auth gin.HandlerFunc, deps Dependencies) {
	if deps.Integration == nil {
		return
	}
	intg := v1.Group("/integration", auth)
	{
		intg.POST("/erp/work-orders", func(c *gin.Context) {
			var body struct {
				OrderNumber      string `json:"orderNumber"`
				ProductID        string `json:"productId" binding:"required"`
				TargetQuantity   int    `json:"targetQuantity" binding:"required"`
				PlannedStartTime string `json:"plannedStartTime"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			t := time.Now().UTC()
			if body.PlannedStartTime != "" {
				if parsed, err := time.Parse(time.RFC3339, body.PlannedStartTime); err == nil {
					t = parsed
				}
			}
			res, err := deps.Integration.IngestErpWorkOrder(c.Request.Context(), body.OrderNumber, body.ProductID, body.TargetQuantity, t)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		intg.GET("/erp/work-orders", func(c *gin.Context) {
			res, err := deps.Integration.ListErpOrders(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.POST("/orders", func(c *gin.Context) {
			var body struct {
				OrderNumber      string `json:"orderNumber"`
				ProductID        string `json:"productId" binding:"required"`
				TargetQuantity   int    `json:"targetQuantity" binding:"required"`
				PlannedStartTime string `json:"plannedStartTime"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Integration.IngestErpWorkOrder(c.Request.Context(), body.OrderNumber, body.ProductID, body.TargetQuantity, time.Now().UTC())
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		intg.PATCH("/orders/:externalRef", func(c *gin.Context) {
			var updates map[string]any
			if err := c.ShouldBindJSON(&updates); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Integration.UpdateOrderByRef(c.Request.Context(), c.Param("externalRef"), updates)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.DELETE("/orders/:externalRef", func(c *gin.Context) {
			res, err := deps.Integration.CancelOrderByRef(c.Request.Context(), c.Param("externalRef"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.GET("/capabilities", func(c *gin.Context) {
			res, err := deps.Integration.GetPlantCapabilities(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.GET("/webhook-config", func(c *gin.Context) {
			res, err := deps.Integration.GetWebhookConfig(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.POST("/webhook-config", func(c *gin.Context) {
			var body struct {
				TargetURL   string `json:"targetUrl" binding:"required"`
				SecretToken string `json:"secretToken" binding:"required"`
				Events      string `json:"events"`
				IsActive    bool   `json:"isActive"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Integration.UpsertWebhookConfig(c.Request.Context(), body.TargetURL, body.SecretToken, body.Events, body.IsActive)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.POST("/test-ping", func(c *gin.Context) {
			ok := deps.Integration.DispatchWebhook(c.Request.Context(), "system.ping", map[string]any{
				"source":    "MES",
				"status":    "ONLINE",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
			c.JSON(http.StatusOK, gin.H{"success": ok})
		})
		intg.GET("/plm/recipes", func(c *gin.Context) {
			res, err := deps.Integration.ListRecipes(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.PUT("/plm/recipes", func(c *gin.Context) {
			var rec integration.RecipeMaster
			if err := c.ShouldBindJSON(&rec); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Integration.SyncRecipe(c.Request.Context(), rec)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.GET("/plm/recipes/:productId/:moldId", func(c *gin.Context) {
			res, err := deps.Integration.GetRecipe(c.Request.Context(), c.Param("productId"), c.Param("moldId"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.POST("/qms/qc-release", func(c *gin.Context) {
			var body struct {
				RunID       string `json:"runId" binding:"required"`
				Disposition string `json:"disposition"`
				Inspector   string `json:"inspector"`
				Notes       string `json:"notes"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Integration.ProcessQmsQcRelease(c.Request.Context(), body.RunID, body.Disposition, body.Inspector, body.Notes)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		intg.GET("/service-accounts", func(c *gin.Context) {
			res, err := deps.Integration.ListServiceAccounts(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}
}
