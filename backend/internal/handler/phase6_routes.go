package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"mes/backend/internal/execution"
	"mes/backend/internal/model"
)

func registerPhase6Routes(v1 *gin.RouterGroup, auth gin.HandlerFunc, deps Dependencies) {
	// Production routes
	if deps.Production != nil {
		prod := v1.Group("/production", auth)
		prod.POST("/orders", func(c *gin.Context) {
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
			res, err := deps.Production.CreateOrder(c.Request.Context(), body.OrderNumber, body.ProductID, body.TargetQuantity, t)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		prod.GET("/orders", func(c *gin.Context) {
			res, err := deps.Production.ListOrders(c.Request.Context(), c.Query("status"), c.Query("productId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/orders/:id", func(c *gin.Context) {
			res, err := deps.Production.GetOrder(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.PATCH("/orders/:id/release", func(c *gin.Context) {
			res, err := deps.Production.SetOrderStatus(c.Request.Context(), c.Param("id"), "RELEASED")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.PATCH("/orders/:id/cancel", func(c *gin.Context) {
			res, err := deps.Production.SetOrderStatus(c.Request.Context(), c.Param("id"), "CANCELLED")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/orders/:id/steps", func(c *gin.Context) {
			res, err := deps.Production.ListOrderSteps(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.PATCH("/orders/:id/steps/:stepId", func(c *gin.Context) {
			var updates map[string]any
			if err := c.ShouldBindJSON(&updates); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Production.UpdateStepProgress(c.Request.Context(), c.Param("id"), c.Param("stepId"), updates)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/orders/:id/units", func(c *gin.Context) {
			res, err := deps.Production.ListOrderUnits(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/units/:serialNumber/genealogy", func(c *gin.Context) {
			res, err := deps.Production.GetUnitGenealogy(c.Request.Context(), c.Param("serialNumber"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/start", func(c *gin.Context) {
			var body struct {
				ProductionOrderID string  `json:"productionOrderId" binding:"required"`
				MachineID         string  `json:"machineId" binding:"required"`
				MoldID            *string `json:"moldId"`
				ToolingID         *string `json:"toolingId"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Production.StartRun(c.Request.Context(), body.ProductionOrderID, body.MachineID, body.MoldID, body.ToolingID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		prod.GET("/runs", func(c *gin.Context) {
			res, err := deps.Production.ListRuns(c.Request.Context(), c.Query("machineId"), c.Query("status"), c.Query("productionOrderId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/runs/active/:machineId", func(c *gin.Context) {
			res, err := deps.Production.GetActiveRunByMachine(c.Request.Context(), c.Param("machineId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.GET("/runs/:id", func(c *gin.Context) {
			res, err := deps.Production.GetRun(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/:id/pause", func(c *gin.Context) {
			res, err := deps.Production.TransitionRun(c.Request.Context(), c.Param("id"), "PAUSED", "production:run_paused")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/:id/resume", func(c *gin.Context) {
			res, err := deps.Production.TransitionRun(c.Request.Context(), c.Param("id"), "ACTIVE", "production:run_resumed")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/:id/release-to-active", func(c *gin.Context) {
			res, err := deps.Production.TransitionRun(c.Request.Context(), c.Param("id"), "ACTIVE", "production:run_released")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/:id/complete", func(c *gin.Context) {
			res, err := deps.Production.TransitionRun(c.Request.Context(), c.Param("id"), "COMPLETED", "production:run_completed")
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		prod.POST("/runs/:id/scrap", func(c *gin.Context) {
			var body struct {
				Quantity int `json:"quantity" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Production.RecordScrap(c.Request.Context(), c.Param("id"), body.Quantity)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Quality routes
	if deps.Quality != nil {
		qual := v1.Group("/quality", auth)
		qual.POST("/hydraulic-test", func(c *gin.Context) {
			var body struct {
				UnitID              string   `json:"unitId" binding:"required"`
				MachineID           string   `json:"machineId" binding:"required"`
				TestPressureBar     float64  `json:"testPressureBar"`
				HoldingTimeSeconds  int      `json:"holdingTimeSeconds"`
				PressureDropBar     float64  `json:"pressureDropBar"`
				ReliefValveCrackBar *float64 `json:"reliefValveCrackBar"`
				ResultStatus        string   `json:"resultStatus"`
				Notes               string   `json:"notes"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			insp, _ := uid.(string)
			res, err := deps.Quality.RecordHydraulicTest(c.Request.Context(), body.UnitID, body.MachineID, insp, body.TestPressureBar, body.PressureDropBar, body.HoldingTimeSeconds, body.ReliefValveCrackBar, body.ResultStatus, body.Notes)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		qual.GET("/hydraulic-tests", func(c *gin.Context) {
			res, err := deps.Quality.ListHydraulicTests(c.Request.Context(), c.Query("unitId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.GET("/plans", func(c *gin.Context) {
			res, err := deps.Quality.ListPlans(c.Request.Context(), c.Query("productId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.GET("/plans/:id", func(c *gin.Context) {
			res, err := deps.Quality.GetPlan(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.GET("/plans/product/:productId/active", func(c *gin.Context) {
			res, err := deps.Quality.GetActivePlanForProduct(c.Request.Context(), c.Param("productId"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.POST("/plans", func(c *gin.Context) {
			var body struct {
				ProductID string                     `json:"productId" binding:"required"`
				Name      string                     `json:"name" binding:"required"`
				Version   int                        `json:"version"`
				Items     []model.InspectionPlanItem `json:"items"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Quality.CreatePlan(c.Request.Context(), body.ProductID, body.Name, body.Version, body.Items)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		qual.POST("/checks", func(c *gin.Context) {
			var body struct {
				RunID                *string                    `json:"runId"`
				OrderOperationStepID *string                    `json:"orderOperationStepId"`
				SerializedUnitID     *string                    `json:"serializedUnitId"`
				CheckType            string                     `json:"checkType" binding:"required"`
				Disposition          string                     `json:"disposition"`
				Notes                string                     `json:"notes"`
				Samples              []model.QualityCheckSample `json:"samples"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			insp, _ := uid.(string)
			res, err := deps.Quality.RecordQualityCheck(c.Request.Context(), body.RunID, body.OrderOperationStepID, body.SerializedUnitID, insp, body.CheckType, body.Disposition, body.Notes, body.Samples)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		qual.GET("/checks/run/:runId", func(c *gin.Context) {
			res, err := deps.Quality.GetRunChecks(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.GET("/runs/:runId/first-piece-status", func(c *gin.Context) {
			res, err := deps.Quality.CheckFirstPieceStatus(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		qual.GET("/cpk", func(c *gin.Context) {
			res, err := deps.Quality.CalculateCpk(c.Request.Context(), c.Query("runId"), c.Query("planItemId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Materials routes
	if deps.Materials != nil {
		mat := v1.Group("/materials", auth)
		mat.POST("", func(c *gin.Context) {
			var body struct {
				Code        string   `json:"code" binding:"required"`
				Name        string   `json:"name" binding:"required"`
				Category    string   `json:"category" binding:"required"`
				DensityGcm3 *float64 `json:"densityGcm3"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Materials.CreateMaterial(c.Request.Context(), body.Code, body.Name, body.Category, body.DensityGcm3)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mat.GET("", func(c *gin.Context) {
			res, err := deps.Materials.ListMaterials(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.GET("/:id", func(c *gin.Context) {
			res, err := deps.Materials.GetMaterial(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.POST("/lots", func(c *gin.Context) {
			var body struct {
				MaterialID   string  `json:"materialId" binding:"required"`
				LotNumber    string  `json:"lotNumber" binding:"required"`
				SupplierLot  *string `json:"supplierLot"`
				InitialQtyKg float64 `json:"initialQtyKg" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Materials.CreateLot(c.Request.Context(), body.MaterialID, body.LotNumber, body.SupplierLot, body.InitialQtyKg)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mat.GET("/lots/list", func(c *gin.Context) {
			res, err := deps.Materials.ListLots(c.Request.Context(), c.Query("materialId"), c.Query("status"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.GET("/lots/detail/:lotNumber", func(c *gin.Context) {
			res, err := deps.Materials.GetLotByNumber(c.Request.Context(), c.Param("lotNumber"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.POST("/hopper-load", func(c *gin.Context) {
			var body struct {
				RunID         string  `json:"runId" binding:"required"`
				MaterialLotID string  `json:"materialLotId" binding:"required"`
				QuantityKg    float64 `json:"quantityKg" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			userID, _ := uid.(string)
			res, err := deps.Materials.LoadHopper(c.Request.Context(), body.RunID, body.MaterialLotID, userID, body.QuantityKg)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mat.GET("/genealogy/run/:runId", func(c *gin.Context) {
			res, err := deps.Materials.GetRunGenealogy(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.POST("/lots/:id/quarantine", func(c *gin.Context) {
			res, err := deps.Materials.QuarantineLot(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mat.GET("/hopper/levels", func(c *gin.Context) {
			res, err := deps.Materials.GetHopperLevels(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Packaging routes
	if deps.Packaging != nil {
		pkg := v1.Group("/packaging", auth)
		pkg.POST("/units", func(c *gin.Context) {
			var body struct {
				RunID     string  `json:"runId" binding:"required"`
				Barcode   string  `json:"barcode"`
				PartCount int     `json:"partCount" binding:"required"`
				PalletID  *string `json:"palletId"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			packagerID, _ := uid.(string)
			res, err := deps.Packaging.CreatePackagingUnit(c.Request.Context(), body.RunID, body.Barcode, body.PartCount, packagerID, body.PalletID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		pkg.GET("/units", func(c *gin.Context) {
			res, err := deps.Packaging.ListUnits(c.Request.Context(), c.Query("runId"), c.Query("palletId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		pkg.GET("/reconcile/run/:runId", func(c *gin.Context) {
			res, err := deps.Packaging.ReconcileRun(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		pkg.GET("/cartons/:barcode/zpl", func(c *gin.Context) {
			zpl, err := deps.Packaging.GenerateCartonZpl(c.Request.Context(), c.Param("barcode"), 1)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"barcode": c.Param("barcode"), "zpl": zpl})
		})
		pkg.POST("/printers/print-carton", func(c *gin.Context) {
			var body struct {
				Barcode     string `json:"barcode" binding:"required"`
				PrinterIP   string `json:"printerIp"`
				PrinterPort int    `json:"printerPort"`
				Copies      int    `json:"copies"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			zpl, err := deps.Packaging.GenerateCartonZpl(c.Request.Context(), body.Barcode, body.Copies)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			ip := body.PrinterIP
			if ip == "" {
				ip = "10.20.10.80"
			}
			if err := execution.PingAndPrintRawZPL(ip, body.PrinterPort, zpl); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"success": true, "barcode": body.Barcode})
		})
	}

	// Maintenance routes
	if deps.Maintenance != nil {
		mnt := v1.Group("/maintenance", auth)
		mnt.POST("/schedules", func(c *gin.Context) {
			var body struct {
				MoldID        string `json:"moldId" binding:"required"`
				PmLevel       string `json:"pmLevel" binding:"required"`
				IntervalShots int64  `json:"intervalShots" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Maintenance.CreateSchedule(c.Request.Context(), body.MoldID, body.PmLevel, body.IntervalShots)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mnt.GET("/schedules/mold/:moldId", func(c *gin.Context) {
			res, err := deps.Maintenance.GetSchedulesByMold(c.Request.Context(), c.Param("moldId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mnt.POST("/work-orders", func(c *gin.Context) {
			var body struct {
				MoldID    *string `json:"moldId"`
				ToolingID *string `json:"toolingId"`
				MachineID *string `json:"machineId"`
				WorkType  string  `json:"workType" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Maintenance.CreateWorkOrder(c.Request.Context(), body.MoldID, body.ToolingID, body.MachineID, body.WorkType)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mnt.GET("/work-orders", func(c *gin.Context) {
			res, err := deps.Maintenance.ListWorkOrders(c.Request.Context(), c.Query("moldId"), c.Query("machineId"), c.Query("status"), c.Query("workType"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mnt.GET("/work-orders/:id", func(c *gin.Context) {
			res, err := deps.Maintenance.GetWorkOrder(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mnt.PATCH("/work-orders/:id/status", func(c *gin.Context) {
			var body struct {
				Status string `json:"status" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Maintenance.UpdateWorkOrderStatus(c.Request.Context(), c.Param("id"), body.Status)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Scheduling routes
	if deps.Scheduling != nil {
		sch := v1.Group("/scheduling", auth)
		sch.GET("/timeline", func(c *gin.Context) {
			res, err := deps.Scheduling.GetTimeline(c.Request.Context(), c.Query("machineId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.GET("/backlog", func(c *gin.Context) {
			res, err := deps.Scheduling.GetBacklog(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.POST("/orders/:id/schedule", func(c *gin.Context) {
			var body struct {
				MachineID        string  `json:"machineId" binding:"required"`
				MoldID           *string `json:"moldId"`
				PlannedStartTime string  `json:"plannedStartTime" binding:"required"`
				PlannedEndTime   string  `json:"plannedEndTime" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			st, err1 := time.Parse(time.RFC3339, body.PlannedStartTime)
			et, err2 := time.Parse(time.RFC3339, body.PlannedEndTime)
			if err1 != nil || err2 != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": "invalid RFC3339 timestamps"})
				return
			}
			res, err := deps.Scheduling.ScheduleOrder(c.Request.Context(), c.Param("id"), body.MachineID, body.MoldID, st, et)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.POST("/orders/:id/unschedule", func(c *gin.Context) {
			res, err := deps.Scheduling.UnscheduleOrder(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.POST("/orders/:id/release", func(c *gin.Context) {
			res, err := deps.Scheduling.ReleaseOrder(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.GET("/changeovers", func(c *gin.Context) {
			res, err := deps.Scheduling.ListChangeovers(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		sch.PUT("/changeovers", func(c *gin.Context) {
			var body struct {
				FromMoldID   string `json:"fromMoldId" binding:"required"`
				ToMoldID     string `json:"toMoldId" binding:"required"`
				SetupMinutes int    `json:"setupMinutes"`
				PurgeMinutes int    `json:"purgeMinutes"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Scheduling.UpsertChangeover(c.Request.Context(), body.FromMoldID, body.ToMoldID, body.SetupMinutes, body.PurgeMinutes)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Traveler routes
	if deps.Traveler != nil {
		trav := v1.Group("/traveler", auth)
		trav.GET("/runs", func(c *gin.Context) {
			res, err := deps.Traveler.ListRuns(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		trav.GET("/:runId", func(c *gin.Context) {
			res, err := deps.Traveler.GetDigitalTraveler(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		trav.POST("/:runId/signoff", func(c *gin.Context) {
			var body struct {
				Inspector string `json:"inspector"`
				Notes     string `json:"notes"`
			}
			_ = c.ShouldBindJSON(&body)
			res, err := deps.Traveler.SignoffTraveler(c.Request.Context(), c.Param("runId"), body.Inspector, body.Notes)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		trav.GET("/:runId/coc", func(c *gin.Context) {
			res, err := deps.Traveler.GetCertificateOfConformance(c.Request.Context(), c.Param("runId"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Unused strconv guard
	_ = strconv.Itoa
}
