package handler

import (
	"errors"
	"net/http"
	"net/http/pprof"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"mes/backend/internal/analytics"
	"mes/backend/internal/andon"
	"mes/backend/internal/audit"
	"mes/backend/internal/auth"
	"mes/backend/internal/execution"
	"mes/backend/internal/iam"
	"mes/backend/internal/integration"
	"mes/backend/internal/iot"
	"mes/backend/internal/masterdata"
	"mes/backend/internal/middleware"
	"mes/backend/internal/model"
	"mes/backend/internal/oee"
	"mes/backend/internal/simulator"
	"mes/backend/internal/telemetry"
	"mes/backend/internal/ws"
)

type Dependencies struct {
	JWTSecret      string
	BridgeSecret   string
	EnablePprof    bool
	Telemetry      *telemetry.IngestionService
	Bridge         *telemetry.Bridge
	Mqtt           *iot.MqttIngestionService
	Modbus         *iot.ModbusTcpGateway
	OpcUa          *iot.OpcUaClientDaemon
	IngestSelector *iot.IngestSourceSelector
	Simulator      *simulator.Service
	OEE            *oee.Service
	Spc            *analytics.SpcService
	Fmea           *analytics.FmeaService
	WSHub          *ws.Hub
	Andon          *andon.Service
	Auth           *auth.Service
	IAM            *iam.Service
	Audit          *audit.Service
	MasterData     *masterdata.Service
	Production     *execution.ProductionService
	Quality        *execution.QualityService
	Materials      *execution.MaterialsService
	Packaging      *execution.PackagingService
	Maintenance    *execution.MaintenanceService
	Scheduling     *execution.SchedulingService
	Traveler       *execution.TravelerService
	Integration    *integration.Service
}

// RegisterRoutes mounts all API v1 endpoints with exact NestJS path parity.
func RegisterRoutes(r *gin.Engine, deps Dependencies) {
	r.GET("/health", func(c *gin.Context) {
		delivered, dropped := int64(0), int64(0)
		if deps.Bridge != nil {
			delivered, dropped = deps.Bridge.Stats()
		}
		c.JSON(http.StatusOK, gin.H{
			"status":          "ok",
			"service":         "edge-go",
			"bridgeDelivered": delivered,
			"bridgeDropped":   dropped,
		})
	})

	if deps.EnablePprof {
		dbg := r.Group("/debug/pprof")
		dbg.GET("/", gin.WrapF(pprof.Index))
		dbg.GET("/cmdline", gin.WrapF(pprof.Cmdline))
		dbg.GET("/profile", gin.WrapF(pprof.Profile))
		dbg.GET("/symbol", gin.WrapF(pprof.Symbol))
		dbg.GET("/trace", gin.WrapF(pprof.Trace))
	}

	if deps.WSHub != nil {
		r.GET("/ws/telemetry", func(c *gin.Context) {
			deps.WSHub.ServeWS(c.Writer, c.Request)
		})
	}

	auth := middleware.JWTAuth(deps.JWTSecret)
	v1 := r.Group("/api/v1")

	if deps.WSHub != nil {
		v1.POST("/ws/internal/publish", func(c *gin.Context) {
			if deps.BridgeSecret != "" && c.GetHeader("X-Internal-Bridge-Secret") != deps.BridgeSecret {
				c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid internal bridge secret"})
				return
			}
			var body struct {
				Rooms []string `json:"rooms" binding:"required"`
				Event string   `json:"event" binding:"required"`
				Data  any      `json:"data"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			deps.WSHub.BroadcastToRooms(body.Rooms, body.Event, body.Data)
			c.JSON(http.StatusOK, gin.H{"status": "PUBLISHED"})
		})
	}

	// Telemetry routes
	tele := v1.Group("/telemetry")
	{
		tele.POST("/events", auth, func(c *gin.Context) {
			var ev model.NormalizedMachineEvent
			if err := c.ShouldBindJSON(&ev); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Telemetry.IngestEvent(c.Request.Context(), ev)
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, telemetry.ErrMachineNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		tele.POST("/events/batch", auth, func(c *gin.Context) {
			var events []model.NormalizedMachineEvent
			if err := c.ShouldBindJSON(&events); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Telemetry.IngestBatch(c.Request.Context(), events)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		tele.GET("/machines/:identifier/latest", auth, func(c *gin.Context) {
			snap, err := deps.Telemetry.GetMachineSnapshot(c.Request.Context(), c.Param("identifier"))
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, telemetry.ErrMachineNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, snap)
		})
	}

	// IoT Gateway routes
	gw := v1.Group("/iot-gateway")
	{
		gw.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.Mqtt.GetStatus())
		})

		gw.GET("/ingest-sources", func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.IngestSelector.GetAllSources())
		})

		gw.PUT("/ingest-sources/:machineCode", auth, func(c *gin.Context) {
			var req iot.UpdateIngestSourceRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, deps.IngestSelector.SetMachineSource(c.Param("machineCode"), req))
		})

		gw.GET("/modbus/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.Modbus.GetStatus())
		})

		gw.POST("/modbus/write-register", auth, func(c *gin.Context) {
			var body struct {
				MachineCode     string `json:"machineCode" binding:"required"`
				RegisterAddress uint16 `json:"registerAddress"`
				Value           uint16 `json:"value"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			if err := deps.Modbus.WriteRegisterByMachine(body.MachineCode, body.RegisterAddress, body.Value); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"success":     true,
				"machineCode": body.MachineCode,
				"register":    body.RegisterAddress,
				"value":       body.Value,
			})
		})

		gw.POST("/modbus/write-multiple-registers", auth, func(c *gin.Context) {
			var body struct {
				MachineCode  string   `json:"machineCode" binding:"required"`
				StartAddress uint16   `json:"startAddress"`
				Values       []uint16 `json:"values" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			if err := deps.Modbus.WriteMultipleRegistersByMachine(body.MachineCode, body.StartAddress, body.Values); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"success":      true,
				"machineCode":  body.MachineCode,
				"startAddress": body.StartAddress,
				"count":        len(body.Values),
			})
		})

		gw.POST("/modbus/poll/:machineCode", auth, func(c *gin.Context) {
			mc := c.Param("machineCode")
			src, ok := deps.IngestSelector.GetMachineSource(mc)
			if !ok || src.ModbusConfig == nil {
				c.JSON(http.StatusOK, gin.H{"success": false, "message": "Machine " + mc + " has no Modbus configuration"})
				return
			}
			if err := deps.Modbus.PollRemoteModbusDevice(c.Request.Context(), mc, src.ModbusConfig.Host, src.ModbusConfig.Port, src.ModbusConfig.UnitID); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"success": true, "machineCode": mc})
		})

		gw.GET("/packets", func(c *gin.Context) {
			limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
			c.JSON(http.StatusOK, deps.Mqtt.GetRecentPackets(c.Query("machineCode"), limit))
		})

		gw.POST("/test-publish", auth, func(c *gin.Context) {
			var body struct {
				Topic   string         `json:"topic"`
				Payload map[string]any `json:"payload"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			if body.Topic == "" {
				body.Topic = "factory/plant-1/IMM-01/euromap77"
			}
			if body.Payload == nil {
				body.Payload = map[string]any{}
			}
			res, err := deps.Mqtt.PublishTestPacket(c.Request.Context(), body.Topic, body.Payload)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		gw.POST("/simulate-euromap77", auth, func(c *gin.Context) {
			var body struct {
				MachineCode           string    `json:"machineCode"`
				CycleTime             *float64  `json:"cycleTime"`
				InjectionTime         *float64  `json:"injectionTime"`
				Cushion               *float64  `json:"cushion"`
				PeakInjectionPressure *float64  `json:"peakInjectionPressure"`
				ClampingForce         *float64  `json:"clampingForce"`
				BarrelTemperatures    []float64 `json:"barrelTemperatures"`
				MachineStatus         string    `json:"machineStatus"`
			}
			_ = c.ShouldBindJSON(&body)
			mc := body.MachineCode
			if mc == "" {
				mc = "IMM-01"
			}
			status := body.MachineStatus
			if status == "" {
				status = "RUNNING"
			}
			ct := 22.4
			if body.CycleTime != nil {
				ct = *body.CycleTime
			}
			it := 3.8
			if body.InjectionTime != nil {
				it = *body.InjectionTime
			}
			cush := 4.25
			if body.Cushion != nil {
				cush = *body.Cushion
			}
			pip := 136.2
			if body.PeakInjectionPressure != nil {
				pip = *body.PeakInjectionPressure
			}
			cf := 1470.0
			if body.ClampingForce != nil {
				cf = *body.ClampingForce
			}
			temps := body.BarrelTemperatures
			if len(temps) == 0 {
				temps = []float64{205.1, 215.4, 228.2, 230.0}
			}

			topic := "factory/plant-1/" + mc + "/euromap77"
			payload := map[string]any{
				"timestamp":   time.Now().UTC().Format(time.RFC3339Nano),
				"machineCode": mc,
				"protocol":    "EUROMAP_77",
				"version":     "1.0",
				"cyclicParameters": map[string]any{
					"cycleTime":             ct,
					"injectionTime":         it,
					"cushion":               cush,
					"peakInjectionPressure": pip,
				},
				"clampingUnit": map[string]any{
					"clampingForce": cf,
					"mouldStatus":   "CLOSED",
				},
				"heatingZones": map[string]any{
					"zoneTemperatures":  temps,
					"nozzleTemperature": 232.0,
				},
				"production": map[string]any{
					"totalParts": 1420,
					"goodParts":  1390,
					"badParts":   30,
				},
				"machineStatus": status,
			}
			res, err := deps.Mqtt.PublishTestPacket(c.Request.Context(), topic, payload)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		gw.GET("/opcua/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.OpcUa.GetStatus())
		})

		gw.POST("/opcua/connect/:machineCode", auth, func(c *gin.Context) {
			var cfg iot.OpcUaClientConfig
			_ = c.ShouldBindJSON(&cfg)
			st, err := deps.OpcUa.ConnectMachine(c.Request.Context(), c.Param("machineCode"), &cfg)
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"session": st, "message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, st)
		})

		gw.POST("/opcua/disconnect/:machineCode", auth, func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.OpcUa.DisconnectMachine(c.Request.Context(), c.Param("machineCode")))
		})

		gw.POST("/opcua/read/:machineCode", auth, func(c *gin.Context) {
			res, err := deps.OpcUa.ReadMachineNodes(c.Request.Context(), c.Param("machineCode"))
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Simulator routes
	sim := v1.Group("/simulator", auth)
	{
		sim.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, deps.Simulator.GetStatus())
		})
		sim.POST("/start", func(c *gin.Context) {
			deps.Simulator.Start(c.Request.Context())
			c.JSON(http.StatusOK, gin.H{"status": "STARTED", "message": "Simulator tick loop started"})
		})
		sim.POST("/stop", func(c *gin.Context) {
			deps.Simulator.Stop()
			c.JSON(http.StatusOK, gin.H{"status": "STOPPED", "message": "Simulator tick loop paused"})
		})
		sim.POST("/speed", func(c *gin.Context) {
			var body struct {
				SpeedMultiplier float64 `json:"speedMultiplier" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			if err := deps.Simulator.SetSpeed(c.Request.Context(), body.SpeedMultiplier); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "UPDATED", "speedMultiplier": body.SpeedMultiplier})
		})
		sim.POST("/reset", func(c *gin.Context) {
			var body struct {
				Seed *int64 `json:"seed"`
			}
			_ = c.ShouldBindJSON(&body)
			deps.Simulator.Reset(c.Request.Context(), body.Seed)
			c.JSON(http.StatusOK, gin.H{"status": "RESET", "message": "Simulator reset to baseline"})
		})
		sim.POST("/scenarios/trigger", func(c *gin.Context) {
			var body struct {
				MachineCode  string  `json:"machineCode" binding:"required"`
				Scenario     string  `json:"scenario" binding:"required"`
				FaultCode    string  `json:"faultCode"`
				DelayPercent float64 `json:"delayPercent"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Simulator.TriggerScenario(c.Request.Context(), body.MachineCode, body.Scenario, body.FaultCode, body.DelayPercent)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// OEE routes (Phase 2)
	if deps.OEE != nil {
		oeeGroup := v1.Group("/oee", auth)
		oeeGroup.GET("/executive", func(c *gin.Context) {
			res, err := deps.OEE.GetExecutiveAnalytics(
				c.Request.Context(),
				c.Query("machineId"),
				c.Query("areaId"),
				c.Query("startDate"),
				c.Query("endDate"),
				c.DefaultQuery("window", "SHIFT"),
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		oeeGroup.GET("/machines/:identifier", func(c *gin.Context) {
			res, err := deps.OEE.CalculateMachineOee(c.Request.Context(), c.Param("identifier"), c.DefaultQuery("window", "SHIFT"))
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, oee.ErrMachineNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		oeeGroup.GET("/plant", func(c *gin.Context) {
			res, err := deps.OEE.CalculatePlantOee(c.Request.Context(), c.DefaultQuery("window", "SHIFT"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		oeeGroup.GET("/runs/:runId", func(c *gin.Context) {
			res, err := deps.OEE.CalculateRunOee(c.Request.Context(), c.Param("runId"))
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, oee.ErrRunNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Analytics routes (Phase 2)
	if deps.Spc != nil && deps.Fmea != nil {
		anGroup := v1.Group("/analytics", auth)
		anGroup.GET("/spc", func(c *gin.Context) {
			sgSize, _ := strconv.Atoi(c.DefaultQuery("subgroupSize", "5"))
			res, err := deps.Spc.CalculateSpc(c.Request.Context(), c.Query("machineCode"), c.DefaultQuery("parameter", "CYCLE_TIME"), sgSize)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		anGroup.GET("/fmea", func(c *gin.Context) {
			days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
			res, err := deps.Fmea.GetFmeaAnalysis(c.Request.Context(), c.Query("machineCode"), days)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		anGroup.GET("/cycle-time-distribution", func(c *gin.Context) {
			bins, _ := strconv.Atoi(c.DefaultQuery("bins", "10"))
			res, err := deps.Fmea.GetCycleTimeDistribution(c.Request.Context(), c.Query("machineCode"), bins)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Andon routes (Phase 4)
	if deps.Andon != nil {
		andonGroup := v1.Group("/andon", auth)
		andonGroup.GET("/tickets", func(c *gin.Context) {
			res, err := deps.Andon.FindAll(c.Request.Context(), c.Query("machineId"), c.Query("status"), c.Query("category"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		andonGroup.POST("/tickets", func(c *gin.Context) {
			var req andon.CreateTicketRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			userID, _ := c.Get("userId")
			uid, _ := userID.(string)
			res, err := deps.Andon.CreateTicket(c.Request.Context(), req, uid)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		andonGroup.GET("/tickets/:id", func(c *gin.Context) {
			res, err := deps.Andon.FindOne(c.Request.Context(), c.Param("id"))
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, andon.ErrTicketNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		andonGroup.POST("/tickets/:id/acknowledge", func(c *gin.Context) {
			userID, _ := c.Get("userId")
			uid, _ := userID.(string)
			res, err := deps.Andon.AcknowledgeTicket(c.Request.Context(), c.Param("id"), uid)
			if err != nil {
				status := http.StatusBadRequest
				if errors.Is(err, andon.ErrTicketNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		andonGroup.POST("/tickets/:id/resolve", func(c *gin.Context) {
			var req andon.ResolveTicketRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Andon.ResolveTicket(c.Request.Context(), c.Param("id"), req)
			if err != nil {
				status := http.StatusBadRequest
				if errors.Is(err, andon.ErrTicketNotFound) {
					status = http.StatusNotFound
				}
				c.JSON(status, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		andonGroup.GET("/analytics/pareto", func(c *gin.Context) {
			res, err := deps.Andon.GetParetoAnalytics(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		andonGroup.GET("/analytics/mttr", func(c *gin.Context) {
			res, err := deps.Andon.GetMttrAnalytics(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Auth & Users routes (Phase 5)
	if deps.Auth != nil {
		authGroup := v1.Group("/auth")
		authGroup.POST("/login", func(c *gin.Context) {
			var body struct {
				Username string `json:"username" binding:"required"`
				Password string `json:"password" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Auth.Login(c.Request.Context(), body.Username, body.Password, c.ClientIP(), c.Request.UserAgent())
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
				return
			}
			c.SetCookie("refreshToken", res.RefreshToken, 7*24*3600, "/api/v1/auth", "", false, true)
			c.JSON(http.StatusOK, res)
		})
		authGroup.POST("/refresh", func(c *gin.Context) {
			var body struct {
				RefreshToken string `json:"refreshToken"`
			}
			_ = c.ShouldBindJSON(&body)
			tok := body.RefreshToken
			if tok == "" {
				tok, _ = c.Cookie("refreshToken")
			}
			res, err := deps.Auth.Refresh(c.Request.Context(), tok, c.ClientIP(), c.Request.UserAgent())
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
				return
			}
			c.SetCookie("refreshToken", res.RefreshToken, 7*24*3600, "/api/v1/auth", "", false, true)
			c.JSON(http.StatusOK, res)
		})
		authGroup.POST("/logout", func(c *gin.Context) {
			var body struct {
				RefreshToken string `json:"refreshToken"`
			}
			_ = c.ShouldBindJSON(&body)
			tok := body.RefreshToken
			if tok == "" {
				tok, _ = c.Cookie("refreshToken")
			}
			_ = deps.Auth.Logout(c.Request.Context(), tok)
			c.SetCookie("refreshToken", "", -1, "/api/v1/auth", "", false, true)
			c.JSON(http.StatusOK, gin.H{"status": "LOGGED_OUT"})
		})
		authGroup.POST("/token", func(c *gin.Context) {
			var body struct {
				ClientID     string `json:"clientId" binding:"required"`
				ClientSecret string `json:"clientSecret" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.Auth.AuthenticateServiceAccount(c.Request.Context(), body.ClientID, body.ClientSecret)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		authGroup.GET("/me", auth, func(c *gin.Context) {
			uid, _ := c.Get("userId")
			userID, _ := uid.(string)
			res, err := deps.Auth.GetProfile(c.Request.Context(), userID)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		usersGroup := v1.Group("/users", auth)
		usersGroup.GET("", func(c *gin.Context) {
			list, err := deps.Auth.ListUsers(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, list)
		})
		usersGroup.GET("/:id", func(c *gin.Context) {
			u, err := deps.Auth.GetUser(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, u)
		})
		usersGroup.POST("", func(c *gin.Context) {
			var body struct {
				Username string `json:"username" binding:"required"`
				Email    string `json:"email" binding:"required"`
				Password string `json:"password" binding:"required"`
				Name     string `json:"name"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			actor, _ := uid.(string)
			u, err := deps.Auth.CreateUser(c.Request.Context(), body.Username, body.Email, body.Password, body.Name, actor)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, u)
		})
		usersGroup.PUT("/:id/reset-password", func(c *gin.Context) {
			var body struct {
				NewPassword string `json:"newPassword" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			actor, _ := uid.(string)
			if err := deps.Auth.ResetPassword(c.Request.Context(), c.Param("id"), body.NewPassword, actor); err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "Password reset successfully"})
		})
		usersGroup.PATCH("/:id/status", func(c *gin.Context) {
			var body struct {
				IsActive bool `json:"isActive"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			actor, _ := uid.(string)
			u, err := deps.Auth.ToggleUserStatus(c.Request.Context(), c.Param("id"), body.IsActive, actor)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, u)
		})
	}

	// IAM routes (Phase 5)
	if deps.IAM != nil {
		iamGroup := v1.Group("/iam", auth)
		iamGroup.GET("/permissions", func(c *gin.Context) {
			res, err := deps.IAM.GetPermissions(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.GET("/roles", func(c *gin.Context) {
			res, err := deps.IAM.GetRoles(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.GET("/roles/:id", func(c *gin.Context) {
			res, err := deps.IAM.GetRole(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.GET("/scope-nodes/tree", func(c *gin.Context) {
			res, err := deps.IAM.GetScopeTree(c.Request.Context(), c.Query("includeInactive") == "true")
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.GET("/scope-nodes/:id", func(c *gin.Context) {
			res, err := deps.IAM.GetScopeNode(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.GET("/assignments", func(c *gin.Context) {
			res, err := deps.IAM.GetAssignments(c.Request.Context(), c.Query("userId"), c.Query("scopeNodeId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.POST("/assignments", func(c *gin.Context) {
			var body struct {
				UserID      string `json:"userId" binding:"required"`
				RoleID      string `json:"roleId" binding:"required"`
				ScopeNodeID string `json:"scopeNodeId" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			uid, _ := c.Get("userId")
			actor, _ := uid.(string)
			res, err := deps.IAM.CreateAssignment(c.Request.Context(), body.UserID, body.RoleID, body.ScopeNodeID, actor)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		iamGroup.DELETE("/assignments/:id", func(c *gin.Context) {
			uid, _ := c.Get("userId")
			actor, _ := uid.(string)
			if err := deps.IAM.RevokeAssignment(c.Request.Context(), c.Param("id"), actor); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"revoked": true})
		})
		iamGroup.GET("/users/:id/effective-access", func(c *gin.Context) {
			res, err := deps.IAM.GetEffectiveAccess(c.Request.Context(), c.Param("id"), c.Query("node_id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		iamGroup.POST("/check", func(c *gin.Context) {
			var body struct {
				UserID     string `json:"userId" binding:"required"`
				Permission string `json:"permission" binding:"required"`
				NodeID     string `json:"nodeId" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.IAM.Can(c.Request.Context(), body.UserID, body.Permission, body.NodeID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Audit routes (Phase 5)
	if deps.Audit != nil {
		auditGroup := v1.Group("/audit", auth)
		auditGroup.GET("", func(c *gin.Context) {
			page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
			limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
			res, err := deps.Audit.GetPaginatedLogs(c.Request.Context(), audit.Query{
				Page:       page,
				Limit:      limit,
				EntityType: c.Query("entityType"),
				EntityID:   c.Query("entityId"),
				Action:     c.Query("action"),
				Actor:      c.Query("actor"),
				Status:     c.Query("status"),
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		auditGroup.GET("/stats", func(c *gin.Context) {
			res, err := deps.Audit.GetStats(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		auditGroup.GET("/entities", func(c *gin.Context) {
			res, err := deps.Audit.GetDistinctEntityTypes(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		auditGroup.GET("/actions", func(c *gin.Context) {
			res, err := deps.Audit.GetDistinctActions(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// Master Data routes (Phase 5)
	if deps.MasterData != nil {
		mdAuth := v1.Group("", auth)
		mdAuth.GET("/plants", func(c *gin.Context) {
			res, err := deps.MasterData.ListPlants(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/plants/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetPlant(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.POST("/plants", func(c *gin.Context) {
			var body struct {
				Code     string `json:"code" binding:"required"`
				Name     string `json:"name" binding:"required"`
				Timezone string `json:"timezone"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			res, err := deps.MasterData.CreatePlant(c.Request.Context(), body.Code, body.Name, body.Timezone)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, res)
		})
		mdAuth.GET("/areas", func(c *gin.Context) {
			res, err := deps.MasterData.ListAreas(c.Request.Context(), c.Query("plantId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/areas/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetArea(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/machines", func(c *gin.Context) {
			res, err := deps.MasterData.ListMachines(c.Request.Context(), c.Query("areaId"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/machines/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetMachine(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/products", func(c *gin.Context) {
			res, err := deps.MasterData.ListProducts(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/products/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetProduct(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/molds", func(c *gin.Context) {
			res, err := deps.MasterData.ListMolds(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/molds/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetMold(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/toolings", func(c *gin.Context) {
			res, err := deps.MasterData.ListToolings(c.Request.Context(), c.Query("toolingType"))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
		mdAuth.GET("/toolings/:id", func(c *gin.Context) {
			res, err := deps.MasterData.GetTooling(c.Request.Context(), c.Param("id"))
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	registerPhase6Routes(v1, auth, deps)
	registerPhase7Routes(v1, auth, deps)
}
