package handler

import (
	"errors"
	"net/http"
	"net/http/pprof"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"mes/edge-go/internal/analytics"
	"mes/edge-go/internal/andon"
	"mes/edge-go/internal/iot"
	"mes/edge-go/internal/middleware"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/oee"
	"mes/edge-go/internal/simulator"
	"mes/edge-go/internal/telemetry"
	"mes/edge-go/internal/ws"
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
}
