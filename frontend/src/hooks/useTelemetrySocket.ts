import { useEffect, useRef, useState, useCallback } from 'react';
import type { TelemetryEventPayload } from '../types/machine.js';
import type { PackagingUnit, RunReconciliation } from '../types/packaging.js';
import type { MaintenanceWorkOrder } from '../types/maintenance.js';
import type { QualityCheck, FirstPieceReleaseStatus } from '../types/quality.js';
import type { MoldChangeoverRule } from '../types/scheduling.js';
import type { ProductionRun } from '../types/production.js';

export interface UseTelemetrySocketOptions {
  onEvent?: (event: TelemetryEventPayload) => void;
  onCycleCompleted?: (event: TelemetryEventPayload) => void;
  onStateChanged?: (event: TelemetryEventPayload) => void;
  onFaultAsserted?: (event: TelemetryEventPayload) => void;
  onFaultCleared?: (event: TelemetryEventPayload) => void;

  // Packaging Events
  onPackagingUnitCreated?: (data: { runId: string; unit: PackagingUnit; orderNumber?: string }) => void;
  onPackagingReconciled?: (data: RunReconciliation) => void;

  // Maintenance Events
  onMaintenanceWoCreated?: (data: { workOrder: MaintenanceWorkOrder; moldId?: string; moldCode?: string; reason?: string }) => void;
  onMaintenanceWoUpdated?: (data: { workOrder: MaintenanceWorkOrder; moldId?: string; isCompleted?: boolean }) => void;
  onMoldStrokeAccumulated?: (data: { moldId: string; machineId: string; totalShots: number }) => void;

  // Quality & Interlock Events
  onQualityCheckRecorded?: (data: { runId: string; check: QualityCheck; disposition: string }) => void;
  onFirstPieceStatusChanged?: (data: FirstPieceReleaseStatus & { runId?: string }) => void;
  onMachineInterlockState?: (data: { machineId: string; isInterlocked: boolean; reason?: string }) => void;

  // Production Run Events
  onProductionRunReleased?: (data: { runId: string; run: ProductionRun }) => void;

  // Material Events
  onHopperLoaded?: (data: {
    runId: string;
    machineId: string;
    materialLotId: string;
    lotNumber: string;
    quantityKg: number;
    remainingLotQtyKg: number;
  }) => void;
  onHopperDepleted?: (data: { runId: string; machineId: string; consumedKg: number }) => void;
  onLotStockUpdated?: (data: { lotId: string; lotNumber: string; remainingQtyKg: number; status: string }) => void;

  // Scheduling Events
  onSchedulingUpdated?: (data: { action?: string; orderId?: string; changeover?: MoldChangeoverRule }) => void;
}

interface WsEnvelope {
  event: string;
  data: any;
}

export function useTelemetrySocket(options: UseTelemetrySocketOptions = {}) {
  const [connected, setConnected] = useState<boolean>(false);
  const [latencyMs, setLatencyMs] = useState<number>(12);
  const [lastEvent, setLastEvent] = useState<TelemetryEventPayload | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const subscribedMachinesRef = useRef<Set<string>>(new Set());
  const subscribedModulesRef = useRef<Set<string>>(new Set());

  const callbacksRef = useRef(options);
  useEffect(() => {
    callbacksRef.current = options;
  }, [options]);

  const sendCommand = useCallback((payload: Record<string, unknown>) => {
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(payload));
    }
  }, []);

  useEffect(() => {
    let disposed = false;
    let reconnectTimer: ReturnType<typeof setTimeout> | undefined;
    let pingInterval: ReturnType<typeof setInterval> | undefined;
    let attempt = 0;

    const getWsUrl = () => {
      if (typeof window === 'undefined') return 'ws://localhost:8080/ws/telemetry';
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      return `${proto}//${window.location.host}/ws/telemetry`;
    };

    const connect = () => {
      if (disposed) return;
      const ws = new WebSocket(getWsUrl());
      wsRef.current = ws;

      ws.onopen = () => {
        attempt = 0;
        setConnected(true);
        ws.send(JSON.stringify({ type: 'subscribe:plant' }));
        subscribedMachinesRef.current.forEach((machineId) => {
          ws.send(JSON.stringify({ type: 'subscribe:machine', machineId }));
        });
        subscribedModulesRef.current.forEach((module) => {
          ws.send(JSON.stringify({ type: 'subscribe:module', module }));
        });
      };

      ws.onclose = () => {
        setConnected(false);
        if (disposed) return;
        const delay = Math.min(5000, 1000 * Math.pow(1.5, attempt));
        attempt += 1;
        reconnectTimer = setTimeout(connect, delay);
      };

      ws.onerror = () => {
        setConnected(false);
      };

      ws.onmessage = (evt) => {
        let msg: WsEnvelope;
        try {
          msg = JSON.parse(String(evt.data));
        } catch {
          return;
        }

        const cb = callbacksRef.current;
        switch (msg.event) {
          case 'pong':
            if (typeof msg.data?.ts === 'number') {
              setLatencyMs(Math.max(1, Date.now() - msg.data.ts));
            }
            break;
          case 'telemetry:event':
            setLastEvent(msg.data);
            cb.onEvent?.(msg.data);
            break;
          case 'machine:cycle_completed':
            cb.onCycleCompleted?.(msg.data);
            break;
          case 'machine:state_changed':
            cb.onStateChanged?.(msg.data);
            break;
          case 'machine:fault_asserted':
            cb.onFaultAsserted?.(msg.data);
            break;
          case 'machine:fault_cleared':
            cb.onFaultCleared?.(msg.data);
            break;
          case 'packaging:unit_created':
            cb.onPackagingUnitCreated?.(msg.data);
            break;
          case 'packaging:reconciled':
            cb.onPackagingReconciled?.(msg.data);
            break;
          case 'maintenance:work_order_created':
            cb.onMaintenanceWoCreated?.(msg.data);
            break;
          case 'maintenance:work_order_updated':
            cb.onMaintenanceWoUpdated?.(msg.data);
            break;
          case 'mold:stroke_accumulated':
            cb.onMoldStrokeAccumulated?.(msg.data);
            break;
          case 'quality:check_recorded':
            cb.onQualityCheckRecorded?.(msg.data);
            break;
          case 'quality:first_piece_status_changed':
            cb.onFirstPieceStatusChanged?.(msg.data);
            break;
          case 'machine:interlock_state':
            cb.onMachineInterlockState?.(msg.data);
            break;
          case 'production:run_released':
            cb.onProductionRunReleased?.(msg.data);
            break;
          case 'materials:hopper_loaded':
            cb.onHopperLoaded?.(msg.data);
            break;
          case 'materials:hopper_depleted':
            cb.onHopperDepleted?.(msg.data);
            break;
          case 'materials:lot_stock_updated':
            cb.onLotStockUpdated?.(msg.data);
            break;
          case 'scheduling:timeline_updated':
            cb.onSchedulingUpdated?.(msg.data);
            break;
          case 'scheduling:order_scheduled':
            cb.onSchedulingUpdated?.({ action: 'SCHEDULE', ...msg.data });
            break;
          case 'scheduling:order_rescheduled':
            cb.onSchedulingUpdated?.({ action: 'RESCHEDULE', ...msg.data });
            break;
          case 'scheduling:order_unscheduled':
            cb.onSchedulingUpdated?.({ action: 'UNSCHEDULE', ...msg.data });
            break;
          case 'scheduling:changeover_updated':
            cb.onSchedulingUpdated?.({ action: 'CHANGEOVER', ...msg.data });
            break;
        }
      };
    };

    connect();

    pingInterval = setInterval(() => {
      sendCommand({ type: 'ping', ts: Date.now() });
    }, 10000);

    return () => {
      disposed = true;
      if (reconnectTimer) clearTimeout(reconnectTimer);
      if (pingInterval) clearInterval(pingInterval);
      wsRef.current?.close();
      wsRef.current = null;
    };
  }, [sendCommand]);

  const subscribeMachine = useCallback(
    (machineId: string) => {
      subscribedMachinesRef.current.add(machineId);
      sendCommand({ type: 'subscribe:machine', machineId });
    },
    [sendCommand],
  );

  const unsubscribeMachine = useCallback(
    (machineId: string) => {
      subscribedMachinesRef.current.delete(machineId);
      sendCommand({ type: 'unsubscribe:machine', machineId });
    },
    [sendCommand],
  );

  const subscribeModule = useCallback(
    (module: string) => {
      subscribedModulesRef.current.add(module);
      sendCommand({ type: 'subscribe:module', module });
    },
    [sendCommand],
  );

  const unsubscribeModule = useCallback(
    (module: string) => {
      subscribedModulesRef.current.delete(module);
      sendCommand({ type: 'unsubscribe:module', module });
    },
    [sendCommand],
  );

  return {
    connected,
    latencyMs,
    lastEvent,
    subscribeMachine,
    unsubscribeMachine,
    subscribeModule,
    unsubscribeModule,
  };
}
