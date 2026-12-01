package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"

	"mes/edge-go/internal/analytics"
	"mes/edge-go/internal/andon"
	"mes/edge-go/internal/audit"
	"mes/edge-go/internal/auth"
	"mes/edge-go/internal/config"
	"mes/edge-go/internal/execution"
	"mes/edge-go/internal/handler"
	"mes/edge-go/internal/iam"
	"mes/edge-go/internal/integration"
	"mes/edge-go/internal/iot"
	"mes/edge-go/internal/masterdata"
	"mes/edge-go/internal/oee"
	"mes/edge-go/internal/simulator"
	"mes/edge-go/internal/telemetry"
	"mes/edge-go/internal/ws"
)

func main() {
	cfg := config.Load()

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required (SQL Server connection string)")
	}

	db, err := gorm.Open(sqlserver.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to SQL Server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bridge := telemetry.NewBridge(cfg.NestJSBridgeURL, cfg.InternalBridgeSecret, 1024)
	bridge.Start(ctx)
	defer bridge.Stop()

	wsHub := ws.NewHub()
	defer wsHub.Stop()

	repo := telemetry.NewGormRepository(db)
	teleSvc := telemetry.NewIngestionService(repo, bridge)
	teleSvc.SetBroadcaster(wsHub)

	andonSvc := andon.NewService(andon.NewGormRepository(db), wsHub)
	teleSvc.SetFaultHandler(andonSvc)

	auditSvc := audit.NewService(db)
	authSvc := auth.NewService(db, cfg.JWTSecret, auditSvc)
	iamSvc := iam.NewService(db, auditSvc)
	mdSvc := masterdata.NewService(db)

	prodSvc := execution.NewProductionService(db, wsHub)
	qualSvc := execution.NewQualityService(db, wsHub)
	matSvc := execution.NewMaterialsService(db, wsHub)
	pkgSvc := execution.NewPackagingService(db, wsHub)
	mntSvc := execution.NewMaintenanceService(db, wsHub)
	schSvc := execution.NewSchedulingService(db, wsHub)
	travSvc := execution.NewTravelerService(db)
	intgSvc := integration.NewService(db)

	selector := iot.NewIngestSourceSelector()
	mqttSvc := iot.NewMqttIngestionService(cfg.MQTTBrokerURL, teleSvc, selector)
	mqttSvc.Start(ctx)
	defer mqttSvc.Stop()

	modbusGw := iot.NewModbusTcpGateway(teleSvc, selector)
	opcuaDaemon := iot.NewOpcUaClientDaemon(teleSvc, selector)
	defer opcuaDaemon.StopAll(context.Background())

	simSvc := simulator.NewService(teleSvc, selector)
	defer simSvc.Stop()

	oeeSvc := oee.NewService(db)
	spcSvc := analytics.NewSpcService(db)
	fmeaSvc := analytics.NewFmeaService(db)

	r := gin.Default()
	handler.RegisterRoutes(r, handler.Dependencies{
		JWTSecret:      cfg.JWTSecret,
		BridgeSecret:   cfg.InternalBridgeSecret,
		EnablePprof:    cfg.EnablePprof,
		Telemetry:      teleSvc,
		Bridge:         bridge,
		Mqtt:           mqttSvc,
		Modbus:         modbusGw,
		OpcUa:          opcuaDaemon,
		IngestSelector: selector,
		Simulator:      simSvc,
		OEE:            oeeSvc,
		Spc:            spcSvc,
		Fmea:           fmeaSvc,
		WSHub:          wsHub,
		Andon:          andonSvc,
		Auth:           authSvc,
		IAM:            iamSvc,
		Audit:          auditSvc,
		MasterData:     mdSvc,
		Production:     prodSvc,
		Quality:        qualSvc,
		Materials:      matSvc,
		Packaging:      pkgSvc,
		Maintenance:    mntSvc,
		Scheduling:     schSvc,
		Traveler:       travSvc,
		Integration:    intgSvc,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("MES edge-go listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down edge-go...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
