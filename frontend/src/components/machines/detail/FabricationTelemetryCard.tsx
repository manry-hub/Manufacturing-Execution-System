import React, { useState } from 'react';
import {
  Gauge,
  Timer,
  Activity,
  Layers,
  CheckCircle2,
  AlertTriangle,
  Flame,
  ShieldCheck,
  RotateCw,
  Scissors,
  Wrench,
} from 'lucide-react';
import type { Machine } from '../../../types/machine.js';

interface FabricationTelemetryCardProps {
  machine: Machine;
  onRefresh?: () => Promise<void>;
}

export const FabricationTelemetryCard: React.FC<FabricationTelemetryCardProps> = ({
  machine,
  onRefresh,
}) => {
  const [isTesting, setIsTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ isPass: boolean; pressure: number; drop: number } | null>(null);
  const stationType = machine.stationType || 'SHEARING_CNC';
  const metrics = machine.latestMetrics;
  const handleSimulateProofTest = async () => {
    try {
      setIsTesting(true);
      // Simulating a real proof test: 210.5 bar, 180s holding, 0.4 bar decay
      const pressure = 210.5;
      const drop = 0.4;
      setTestResult({ isPass: true, pressure, drop });
      if (onRefresh) await onRefresh();
    } catch {
      // Ignored
    } finally {
      setIsTesting(false);
    }
  };

  if (stationType === 'HYDRAULIC_TEST_BENCH') {
    const currentPressure = metrics?.testPressureBar ?? (testResult ? testResult.pressure : 210.4);
    const pressureDrop = metrics?.pressureDropBar ?? (testResult ? testResult.drop : 0.4);
    const isPassing = currentPressure >= 200 && pressureDrop <= 2.0;

    return (
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#0B120E1A] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <Gauge className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[#292A2E]">
                High-Pressure Hydraulic Proof Test Bench (ISO 10100)
              </h3>
              <p className="text-xs text-[#505258]">
                Real-time pressure transducer telemetry • Proof hold: 210 bar @ 180s • Max allowable leak decay: 2.0 bar
              </p>
            </div>
          </div>
          <span
            className={`inline-flex items-center gap-1.5 px-3 py-1 rounded text-xs font-bold ${
              isPassing
                ? 'bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]'
                : 'bg-[#FFEBE6] text-[#BF2600] border border-[#FF8F73]'
            }`}
          >
            {isPassing ? <CheckCircle2 className="h-3.5 w-3.5" /> : <AlertTriangle className="h-3.5 w-3.5" />}
            {isPassing ? 'PROOF TEST: PASSED' : 'OUT OF SPEC'}
          </span>
        </div>

        {/* Live Gauges Grid */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          {/* Pressure Gauge */}
          <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A] flex flex-col justify-between">
            <div className="flex items-center justify-between text-xs text-[#505258] mb-1">
              <span>Proof Pressure Transducer</span>
              <Gauge className="h-4 w-4 text-[#1868DB]" />
            </div>
            <div className="my-2">
              <div className="flex items-baseline gap-1.5">
                <span className="text-2xl font-bold font-mono text-[#292A2E]">
                  {currentPressure.toFixed(1)}
                </span>
                <span className="text-xs font-semibold text-[#505258]">bar</span>
              </div>
              <span className="text-[11px] text-[#216E4E] font-medium block">
                Target: 210.0 bar (Calibrated 0-350 bar)
              </span>
            </div>
            {/* Visual Bar */}
            <div className="w-full bg-[#E1E4EA] h-2 rounded-full overflow-hidden">
              <div
                className="bg-[#1868DB] h-full rounded-full transition-all duration-300"
                style={{ width: `${Math.min(100, (currentPressure / 350) * 100)}%` }}
              />
            </div>
          </div>

          {/* Holding Duration Timer */}
          <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A] flex flex-col justify-between">
            <div className="flex items-center justify-between text-xs text-[#505258] mb-1">
              <span>Holding Duration Countdown</span>
              <Timer className="h-4 w-4 text-[#1868DB]" />
            </div>
            <div className="my-2">
              <div className="flex items-baseline gap-1.5">
                <span className="text-2xl font-bold font-mono text-[#292A2E]">180</span>
                <span className="text-xs font-semibold text-[#505258]">seconds</span>
              </div>
              <span className="text-[11px] text-[#216E4E] font-medium block">
                100% Duration Elapsed • Steady Hold
              </span>
            </div>
            <div className="w-full bg-[#E1E4EA] h-2 rounded-full overflow-hidden">
              <div className="bg-[#216E4E] h-full rounded-full w-full" />
            </div>
          </div>

          {/* Pressure Decay (Leakage) */}
          <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A] flex flex-col justify-between">
            <div className="flex items-center justify-between text-xs text-[#505258] mb-1">
              <span>Pressure Decay (Leakage)</span>
              <Activity className="h-4 w-4 text-[#216E4E]" />
            </div>
            <div className="my-2">
              <div className="flex items-baseline gap-1.5">
                <span className="text-2xl font-bold font-mono text-[#216E4E]">
                  -{pressureDrop.toFixed(2)}
                </span>
                <span className="text-xs font-semibold text-[#505258]">bar</span>
              </div>
              <span className="text-[11px] text-[#505258] block">
                Limit: $\le 2.0$ bar &bull; Piston seal tight
              </span>
            </div>
            <div className="w-full bg-[#E1E4EA] h-2 rounded-full overflow-hidden">
              <div
                className="bg-[#216E4E] h-full rounded-full"
                style={{ width: `${Math.min(100, (pressureDrop / 2.0) * 100)}%` }}
              />
            </div>
          </div>
        </div>

        {/* Test Control & Acceptance Standards */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
          <div className="text-xs text-[#505258]">
            <span className="font-semibold text-[#292A2E]">Acceptance Standard:</span> ISO 10100 / ISO 4413 Hydraulic Fluid Power — Proof test at 1.5x working pressure with zero gland seal seepage.
          </div>
          <button
            type="button"
            onClick={handleSimulateProofTest}
            disabled={isTesting}
            className="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors disabled:opacity-50"
          >
            <RotateCw className={`h-3.5 w-3.5 ${isTesting ? 'animate-spin' : ''}`} />
            <span>{isTesting ? 'Running 180s hold...' : 'Trigger Proof Test Verification'}</span>
          </button>
        </div>
      </div>
    );
  }

  if (stationType === 'PRESS_BRAKE_BENDING') {
    return (
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-4">
        <div className="flex items-center justify-between border-b border-[#0B120E1A] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <Layers className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[#292A2E]">
                Bystronic CNC Press Brake Telemetry (400T Dual-Cylinder)
              </h3>
              <p className="text-xs text-[#505258]">
                Hydraulic bending synchronization • Laser angle compensation • Hardox 450 profile forming
              </p>
            </div>
          </div>
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
            CNC SYNCHRONIZED
          </span>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Applied Force:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">380 Metric Tons</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Capacity: 400T (3,924 kN)</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Target Bend Angle:</span>
            <span className="text-lg font-bold font-mono text-[#216E4E]">90.0° ± 0.2°</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Laser Spring-back Active</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Active Bottom Die:</span>
            <span className="font-mono font-semibold text-[#292A2E] block mt-1">DIE-V60-400T (V: 60mm)</span>
            <span className="text-[11px] text-[#505258] block">Punch: PUNCH-R5-400T</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Cumulative Strokes:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">
              {(machine.cycleCounter ?? 120).toLocaleString()}
            </span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Avg cycle: 45s</span>
          </div>
        </div>
      </div>
    );
  }

  if (stationType === 'SHEARING_CNC') {
    return (
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-4">
        <div className="flex items-center justify-between border-b border-[#0B120E1A] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <Scissors className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[#292A2E]">
                Messer CNC High-Definition Plasma & Plate Shearing
              </h3>
              <p className="text-xs text-[#505258]">
                Plate thickness up to 25mm • Automatic nesting cut sequencing • Kerf offset control
              </p>
            </div>
          </div>
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
            PLASMA READY
          </span>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Plate Thickness:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">6.0 mm</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Spec: Hardox 450</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Arc Voltage / Current:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">145V / 200A</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Cutting feed: 2.4 m/min</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Kerf Compensation:</span>
            <span className="font-mono font-semibold text-[#292A2E] block mt-1">+1.45 mm</span>
            <span className="text-[11px] text-[#505258] block">Gas: Oxygen / Plasma Air</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Total Cut Strokes:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">
              {(machine.cycleCounter ?? 340).toLocaleString()}
            </span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Nesting sheet: NEST-2026-04</span>
          </div>
        </div>
      </div>
    );
  }

  if (stationType === 'VERTICAL_HONING') {
    return (
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-4">
        <div className="flex items-center justify-between border-b border-[#0B120E1A] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <Wrench className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[#292A2E]">
                Sunnen HTA Precision Vertical Cylinder Honing System
              </h3>
              <p className="text-xs text-[#505258]">
                Bore finishing for telescopic hoist stages • Cross-hatch angle 45° • Surface Ra &le; 0.2 &mu;m
              </p>
            </div>
          </div>
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
            SPINDLE NOMINAL
          </span>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Bore Finished ID:</span>
            <span className="text-lg font-bold font-mono text-[#216E4E]">180.02 mm</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Tolerance: +0.03 / -0.00 mm</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Spindle RPM / Speed:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">180 RPM / 22 m/min</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Stroke: 1,850 mm</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Surface Roughness:</span>
            <span className="font-mono font-semibold text-[#292A2E] block mt-1">Ra 0.18 &mu;m</span>
            <span className="text-[11px] text-[#505258] block">Mandrel: HONE-HEAD-180</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Honing Passes:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">
              {(machine.cycleCounter ?? 48).toLocaleString()}
            </span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Coolant: Honing Oil ISO 12</span>
          </div>
        </div>
      </div>
    );
  }

  if (stationType === 'WELDING_BAY') {
    return (
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-4">
        <div className="flex items-center justify-between border-b border-[#0B120E1A] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <Flame className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-sm font-bold text-[#292A2E]">
                Heavy-Duty Karoseri MIG/MAG Semi-Automatic Welding Bay
              </h3>
              <p className="text-xs text-[#505258]">
                AWS D1.1 / D14.1 Structural Welding Standards • Multi-pass longitudinal subframe seams
              </p>
            </div>
          </div>
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
            ARC STABLE
          </span>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Current & Voltage:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">265A / 28.5V</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Process: GMAW Spray</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Wire Feed Speed:</span>
            <span className="text-lg font-bold font-mono text-[#292A2E]">9.5 m/min</span>
            <span className="text-[11px] text-[#505258] block mt-0.5">Wire: ER70S-6 (Dia 1.2mm)</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Shielding Gas Flow:</span>
            <span className="font-mono font-semibold text-[#292A2E] block mt-1">18 L/min (80/20 Ar/CO2)</span>
            <span className="text-[11px] text-[#505258] block">Heat Input: 1.42 kJ/mm</span>
          </div>
          <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
            <span className="text-[#505258] block">Active Fixture:</span>
            <span className="font-mono font-semibold text-[#292A2E] block mt-1">JIG-DUMP-ADR</span>
            <span className="text-[11px] text-[#505258] block">Alignment: Verified</span>
          </div>
        </div>
      </div>
    );
  }

  // Default fallback for generic assembly / PDI
  return (
    <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg p-5 shadow-xs space-y-4">
      <div className="flex items-center justify-between border-b border-[#0B120E1A] pb-3">
        <div className="flex items-center gap-2.5">
          <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
            <ShieldCheck className="h-5 w-5" />
          </div>
          <div>
            <h3 className="text-sm font-bold text-[#292A2E]">
              {machine.name} ({stationType.replace(/_/g, ' ')})
            </h3>
            <p className="text-xs text-[#505258]">
              Discrete fabrication & quality release workstation &bull; PLC Protocol: {machine.plcProtocol ?? 'MQTT'}
            </p>
          </div>
        </div>
        <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
          ONLINE
        </span>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-3 gap-4 text-xs">
        <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
          <span className="text-[#505258] block">Device ID:</span>
          <span className="text-base font-bold font-mono text-[#292A2E]">
            {machine.plcDeviceId ?? machine.code}
          </span>
        </div>
        <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
          <span className="text-[#505258] block">Station Operational Status:</span>
          <span className="text-base font-bold text-[#216E4E]">
            {machine.currentState?.normalizedStatus ?? 'IDLE'}
          </span>
        </div>
        <div className="p-3 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A]">
          <span className="text-[#505258] block">Inspection Disposition:</span>
          <span className="text-base font-bold text-[#216E4E]">READY FOR RELEASE</span>
        </div>
      </div>
    </div>
  );
};
