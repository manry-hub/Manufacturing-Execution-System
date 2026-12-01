import React, { useState, useEffect, useCallback } from 'react';
import {
  CheckCircle2,
  AlertTriangle,
  XCircle,
  ShieldCheck,
  ClipboardList,
  Plus,
  RefreshCw,
  Play,
  BarChart2,
  Gauge,
  Truck,
  FileCheck2,
} from 'lucide-react';
import { api } from '../../services/api.js';
import { useTelemetrySocket } from '../../hooks/useTelemetrySocket.js';
import type { ProductionRun } from '../../types/production.js';
import type {
  InspectionPlan,
  QualityCheck,
  FirstPieceReleaseStatus,
  CpkAnalyticsResponse,
  HydraulicTestRecordDto,
} from '../../types/quality.js';

interface QualityViewProps {
  runs: ProductionRun[];
  onRefreshRuns?: () => Promise<void> | void;
}

export const QualityView: React.FC<QualityViewProps> = ({ runs, onRefreshRuns }) => {
  const [selectedRunId, setSelectedRunId] = useState<string>(runs[0]?.id ?? '');
  const [activeTab, setActiveTab] = useState<'INSPECTION' | 'HYDRAULIC' | 'PDI'>('INSPECTION');
  const [plans, setPlans] = useState<InspectionPlan[]>([]);
  const [checks, setChecks] = useState<QualityCheck[]>([]);
  const [firstPieceStatus, setFirstPieceStatus] = useState<FirstPieceReleaseStatus | null>(null);
  const [cpkData, setCpkData] = useState<CpkAnalyticsResponse | null>(null);
  const [hydraulicTests, setHydraulicTests] = useState<HydraulicTestRecordDto[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [isSubmitting, setIsSubmitting] = useState<boolean>(false);
  const [isReleasingRun, setIsReleasingRun] = useState<boolean>(false);
  const [feedbackMessage, setFeedbackMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  // Form state: Dimensional QA Check
  const [isCheckModalOpen, setIsCheckModalOpen] = useState<boolean>(false);
  const [checkType, setCheckType] = useState<'FIRST_PIECE' | 'HOURLY_PATROL' | 'CONTAINMENT'>('FIRST_PIECE');
  const [checkNotes, setCheckNotes] = useState<string>('');
  const [sampleValues, setSampleValues] = useState<Record<string, { measuredValue?: number; isPassed?: boolean }>>({});
  const [autoReleaseRunOnPass, setAutoReleaseRunOnPass] = useState<boolean>(true);

  // Form state: Hydraulic Proof Test
  const [isHydraulicModalOpen, setIsHydraulicModalOpen] = useState<boolean>(false);
  const [hydUnitId, setHydUnitId] = useState<string>('');
  const [hydMachineId, setHydMachineId] = useState<string>('TB-350BAR-01');
  const [hydPressure, setHydPressure] = useState<number>(210);
  const [hydHoldTime, setHydHoldTime] = useState<number>(180);
  const [hydPressureDrop, setHydPressureDrop] = useState<number>(0.4);
  const [hydReliefCrack, setHydReliefCrack] = useState<number>(235);
  const [hydNotes, setHydNotes] = useState<string>('');

  // Form state: PDI Inspection
  const [isPdiModalOpen, setIsPdiModalOpen] = useState<boolean>(false);
  const [pdiUnitId, setPdiUnitId] = useState<string>('');
  const [pdiDisposition, setPdiDisposition] = useState<'RELEASED' | 'QUARANTINE' | 'REJECTED'>('RELEASED');
  const [pdiNotes, setPdiNotes] = useState<string>('');

  const selectedRun = runs.find((r) => r.id === selectedRunId) ?? runs[0];
  const targetProductId = selectedRun?.productionOrder?.productId;

  const loadQualityData = useCallback(async () => {
    setIsLoading(true);
    setFeedbackMessage(null);
    try {
      const [plansData, checksData, statusData, cpkAnalytics, hydTests] = await Promise.all([
        targetProductId ? api.getInspectionPlans(targetProductId) : Promise.resolve([]),
        selectedRunId ? api.getRunQualityChecks(selectedRunId) : Promise.resolve([]),
        selectedRunId ? api.getFirstPieceStatus(selectedRunId) : Promise.resolve(null),
        targetProductId ? api.getCpkAnalytics({ runId: selectedRunId, productId: targetProductId }) : Promise.resolve(null),
        api.getHydraulicTests().catch(() => []),
      ]);
      setPlans(plansData);
      setChecks(checksData);
      setFirstPieceStatus(statusData);
      setCpkData(cpkAnalytics);
      setHydraulicTests(hydTests);
    } catch (err) {
      console.error('Failed to load quality data:', err);
    } finally {
      setIsLoading(false);
    }
  }, [selectedRunId, targetProductId]);

  useEffect(() => {
    void loadQualityData();
  }, [loadQualityData]);

  // Sync selected run if runs prop changes
  useEffect(() => {
    if (runs.length > 0 && !selectedRunId) {
      setSelectedRunId(runs[0].id);
    }
  }, [runs, selectedRunId]);

  const handleQualityCheckRecorded = useCallback(
    ({ runId, check }: { runId: string; check: QualityCheck }) => {
      if (runId === selectedRunId) {
        setChecks((prev) => [check, ...prev.filter((c) => c.id !== check.id)]);
        void api.getFirstPieceStatus(runId).then(setFirstPieceStatus).catch(console.error);
        void api.getCpkAnalytics({ runId, productId: targetProductId }).then(setCpkData).catch(console.error);
      }
    },
    [selectedRunId, targetProductId],
  );

  const handleFirstPieceStatusChanged = useCallback(
    (statusData: FirstPieceReleaseStatus & { runId?: string }) => {
      if (statusData.runId === selectedRunId || !statusData.runId) {
        setFirstPieceStatus(statusData);
      }
    },
    [selectedRunId],
  );

  const handleProductionRunReleased = useCallback(
    ({ runId }: { runId: string }) => {
      if (runId === selectedRunId) {
        void loadQualityData();
        void onRefreshRuns?.();
      }
    },
    [selectedRunId, loadQualityData, onRefreshRuns],
  );

  const { connected, subscribeModule, unsubscribeModule } = useTelemetrySocket({
    onQualityCheckRecorded: handleQualityCheckRecorded,
    onFirstPieceStatusChanged: handleFirstPieceStatusChanged,
    onProductionRunReleased: handleProductionRunReleased,
  });

  useEffect(() => {
    subscribeModule('quality');
    subscribeModule('production');
    return () => {
      unsubscribeModule('quality');
      unsubscribeModule('production');
    };
  }, [subscribeModule, unsubscribeModule]);

  const activePlan = plans[0];

  const handleOpenModal = () => {
    const initialSamples: Record<string, { measuredValue?: number; isPassed?: boolean }> = {};
    if (activePlan?.items) {
      for (const item of activePlan.items) {
        if (item.measurementType === 'VARIABLE') {
          initialSamples[item.id] = { measuredValue: item.targetValue ? Number(item.targetValue) : 0 };
        } else {
          initialSamples[item.id] = { isPassed: true };
        }
      }
    }
    setSampleValues(initialSamples);
    setCheckNotes('');
    setIsCheckModalOpen(true);
  };

  const handleReleaseRun = async () => {
    if (!selectedRunId) return;
    setIsReleasingRun(true);
    setFeedbackMessage(null);
    try {
      await api.releaseRunToActive(selectedRunId);
      setFeedbackMessage({
        type: 'success',
        text: 'Machine interlock released. Production run transitioned from SETUP to ACTIVE.',
      });
      void loadQualityData();
      void onRefreshRuns?.();
    } catch (err) {
      setFeedbackMessage({
        type: 'error',
        text: err instanceof Error ? err.message : 'Failed to release production run.',
      });
    } finally {
      setIsReleasingRun(false);
    }
  };

  const handleSubmitCheck = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedRunId || !activePlan) return;

    setIsSubmitting(true);
    setFeedbackMessage(null);

    try {
      const samplesPayload = activePlan.items.map((item) => ({
        planItemId: item.id,
        measuredValue: sampleValues[item.id]?.measuredValue,
        isPassed: sampleValues[item.id]?.isPassed,
      }));

      const recordedCheck = await api.recordQualityCheck({
        runId: selectedRunId,
        checkType,
        notes: checkNotes,
        samples: samplesPayload,
      });

      let releaseMsg = '';
      if (
        checkType === 'FIRST_PIECE' &&
        recordedCheck.disposition === 'RELEASED' &&
        selectedRun?.status === 'SETUP' &&
        autoReleaseRunOnPass
      ) {
        try {
          await api.releaseRunToActive(selectedRunId);
          releaseMsg = ' Machine transitioned to ACTIVE.';
          void onRefreshRuns?.();
        } catch {
          releaseMsg = ' (Could not auto-release machine, please release manually).';
        }
      }

      setFeedbackMessage({
        type: recordedCheck.disposition === 'RELEASED' ? 'success' : 'error',
        text: `Inspection check (${checkType.toLowerCase().replace('_', ' ')}) recorded: ${recordedCheck.disposition}.${releaseMsg}`,
      });

      setIsCheckModalOpen(false);
      void loadQualityData();
    } catch (err) {
      setFeedbackMessage({
        type: 'error',
        text: err instanceof Error ? err.message : 'Failed to record quality check.',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleSubmitHydraulicTest = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!hydUnitId.trim()) {
      setFeedbackMessage({ type: 'error', text: 'Serialized Unit ID or Serial Number is required.' });
      return;
    }
    setIsSubmitting(true);
    try {
      const res = await api.recordHydraulicTest({
        unitId: hydUnitId.trim(),
        machineId: hydMachineId,
        testPressureBar: Number(hydPressure),
        holdingTimeSeconds: Number(hydHoldTime),
        pressureDropBar: Number(hydPressureDrop),
        reliefValveCrackBar: hydReliefCrack ? Number(hydReliefCrack) : undefined,
        notes: hydNotes.trim() || undefined,
      });
      setFeedbackMessage({
        type: res.resultStatus === 'PASSED' ? 'success' : 'error',
        text: `Hydraulic proof test recorded for unit "${res.unit?.serialNumber ?? hydUnitId}": ${res.resultStatus} (${res.testPressureBar} bar, ΔP ${res.pressureDropBar} bar).`,
      });
      setIsHydraulicModalOpen(false);
      setHydNotes('');
      const updated = await api.getHydraulicTests();
      setHydraulicTests(updated);
    } catch (err) {
      setFeedbackMessage({
        type: 'error',
        text: err instanceof Error ? err.message : 'Failed to record hydraulic test.',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleSubmitPdi = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!pdiUnitId.trim()) {
      setFeedbackMessage({ type: 'error', text: 'Serialized Unit ID or Serial Number is required.' });
      return;
    }
    setIsSubmitting(true);
    try {
      const res = await api.recordPdiInspection({
        unitId: pdiUnitId.trim(),
        disposition: pdiDisposition,
        notes: pdiNotes.trim() || undefined,
      });
      setFeedbackMessage({
        type: pdiDisposition === 'RELEASED' ? 'success' : 'error',
        text: `PDI Inspection recorded: Disposition ${res.disposition}.`,
      });
      setIsPdiModalOpen(false);
      setPdiNotes('');
      void loadQualityData();
    } catch (err) {
      setFeedbackMessage({
        type: 'error',
        text: err instanceof Error ? err.message : 'Failed to record PDI inspection.',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const isQuarantined =
    checks.some((c) => c.checkType === 'FIRST_PIECE' && c.disposition === 'QUARANTINE') &&
    !firstPieceStatus?.isReleased;

  return (
    <div className="space-y-6">
      {/* Page Title & Landmark */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-2 border-b border-[#0B120E24]">
        <div>
          <h1 className="text-xl font-bold text-[#292A2E] tracking-tight">Quality control & acceptance gates</h1>
          <p className="text-sm text-[#505258] mt-0.5">
            Discrete fabrication inspection, ISO 10100 hydraulic proof pressure testing, and Karoseri PDI homologation.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span
            className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold ${
              connected
                ? 'bg-[#EFFFD6] text-[#37471F] border border-[#6A9A23]'
                : 'bg-[#F1F2F4] text-[#505258] border border-[#DCDFE4]'
            }`}
          >
            <span
              className={`h-2 w-2 rounded-full ${
                connected ? 'bg-[#5B7F24] animate-pulse' : 'bg-[#8C8F97]'
              }`}
            />
            {connected ? 'Live Sync' : 'Connecting'}
          </span>
          <button
            type="button"
            onClick={() => void loadQualityData()}
            className="min-h-[32px] inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium bg-[#FFFFFF] hover:bg-[#F8F8F8] text-[#292A2E] border border-[#0B120E24] transition-colors"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            <span>Refresh</span>
          </button>
          {activeTab === 'INSPECTION' && (
            <button
              type="button"
              onClick={handleOpenModal}
              disabled={!selectedRunId || !activePlan}
              className="min-h-[32px] inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors disabled:opacity-50"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Record inspection</span>
            </button>
          )}
          {activeTab === 'HYDRAULIC' && (
            <button
              type="button"
              onClick={() => setIsHydraulicModalOpen(true)}
              className="min-h-[32px] inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors"
            >
              <Gauge className="h-3.5 w-3.5" />
              <span>Record proof test</span>
            </button>
          )}
          {activeTab === 'PDI' && (
            <button
              type="button"
              onClick={() => setIsPdiModalOpen(true)}
              className="min-h-[32px] inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors"
            >
              <Truck className="h-3.5 w-3.5" />
              <span>Perform PDI audit</span>
            </button>
          )}
        </div>
      </div>

      {feedbackMessage && (
        <div
          className={`p-4 rounded-md border text-sm flex items-center gap-3 ${
            feedbackMessage.type === 'success'
              ? 'bg-[#EFFFD6] border-[#6A9A23] text-[#37471F]'
              : 'bg-[#FFECEB] border-[#E2483D] text-[#5D1F1A]'
          }`}
        >
          {feedbackMessage.type === 'success' ? (
            <CheckCircle2 className="h-5 w-5 text-[#6A9A23] shrink-0" />
          ) : (
            <AlertTriangle className="h-5 w-5 text-[#C9372C] shrink-0" />
          )}
          <span>{feedbackMessage.text}</span>
        </div>
      )}

      {/* Quality Control Sub-Domain Navigation Tabs */}
      <div className="flex border-b border-[#0B120E24] gap-6 text-sm font-semibold">
        <button
          type="button"
          onClick={() => setActiveTab('INSPECTION')}
          className={`pb-2.5 flex items-center gap-2 border-b-2 transition-colors ${
            activeTab === 'INSPECTION'
              ? 'border-[#1868DB] text-[#1868DB]'
              : 'border-transparent text-[#505258] hover:text-[#292A2E]'
          }`}
        >
          <ShieldCheck className="h-4 w-4" />
          <span>In-Process & Dimensional QA</span>
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('HYDRAULIC')}
          className={`pb-2.5 flex items-center gap-2 border-b-2 transition-colors ${
            activeTab === 'HYDRAULIC'
              ? 'border-[#1868DB] text-[#1868DB]'
              : 'border-transparent text-[#505258] hover:text-[#292A2E]'
          }`}
        >
          <Gauge className="h-4 w-4" />
          <span>Hydraulic Proof Testing (ISO 10100)</span>
          {hydraulicTests.length > 0 && (
            <span className="px-1.5 py-0.2 rounded-full text-xs bg-[#E9F2FE] text-[#123263]">
              {hydraulicTests.length}
            </span>
          )}
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('PDI')}
          className={`pb-2.5 flex items-center gap-2 border-b-2 transition-colors ${
            activeTab === 'PDI'
              ? 'border-[#1868DB] text-[#1868DB]'
              : 'border-transparent text-[#505258] hover:text-[#292A2E]'
          }`}
        >
          <Truck className="h-4 w-4" />
          <span>Karoseri & Hoist PDI Inspections</span>
        </button>
      </div>

      {activeTab === 'INSPECTION' && (
        <div className="space-y-6">
          {/* Run Selector & Machine Meta Bar */}
          <div className="p-4 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <label htmlFor="quality-run-select" className="text-xs font-semibold text-[#505258] uppercase tracking-wider shrink-0">
                Active production run:
              </label>
              <select
                id="quality-run-select"
                value={selectedRunId}
                onChange={(e) => setSelectedRunId(e.target.value)}
                className="min-h-[32px] px-3 py-1 text-sm rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden font-medium"
              >
                {runs.map((r) => (
                  <option key={r.id} value={r.id}>
                    {r.machine?.code ?? 'Machine'} — {r.productionOrder?.orderNumber ?? 'Order'} ({r.productionOrder?.product?.name ?? 'Part'}) [{r.status}]
                  </option>
                ))}
              </select>
            </div>

            {selectedRun && (
              <div className="flex flex-wrap items-center gap-4 text-xs text-[#505258]">
                <div>
                  <span className="text-[#6B6E76]">Machine:</span>{' '}
                  <span className="font-semibold text-[#292A2E]">{selectedRun.machine?.name ?? selectedRun.machineId}</span>
                </div>
                <div>
                  <span className="text-[#6B6E76]">Status:</span>{' '}
                  <span
                    className={`font-bold px-2 py-0.5 rounded-[3px] border ${
                      selectedRun.status === 'ACTIVE'
                        ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                        : selectedRun.status === 'SETUP'
                        ? 'bg-[#FFF5DB] text-[#693200] border-[#E06C00]'
                        : 'bg-[#F1F2F4] text-[#505258] border-[#DCDFE4]'
                    }`}
                  >
                    {selectedRun.status}
                  </span>
                </div>
                <div>
                  <span className="text-[#6B6E76]">Tooling / Fixture:</span>{' '}
                  <span className="font-semibold text-[#292A2E]">{selectedRun.toolingId ?? selectedRun.mold?.code ?? selectedRun.moldId ?? 'Standard Setup'}</span>
                </div>
                <div>
                  <span className="text-[#6B6E76]">Output:</span>{' '}
                  <span className="font-semibold text-[#216E4E]">{selectedRun.goodQuantity}</span> good /{' '}
                  <span className="font-semibold text-[#AE2E24]">{selectedRun.rejectQuantity}</span> scrap
                </div>
              </div>
            )}
          </div>

          {/* First-Piece Release Gate Alert Banner */}
          {isQuarantined ? (
            <div className="p-4 rounded-lg border bg-[#FFECEB] border-[#E2483D] flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div className="flex items-start sm:items-center gap-3">
                <XCircle className="h-6 w-6 text-[#E2483D] shrink-0 mt-0.5 sm:mt-0" />
                <div>
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-bold text-[#292A2E]">First-piece inspection failed — machine interlocked</span>
                    <span className="text-xs font-bold uppercase tracking-wider px-2 py-0.5 rounded-[3px] border bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]">
                      Quarantine / Interlocked
                    </span>
                  </div>
                  <p className="text-xs text-[#505258] mt-0.5">
                    Out-of-tolerance dimensions detected. Machine transition to serial running is BLOCKED by quality interlock. Adjust tooling/process parameters and re-sample.
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => {
                  setCheckType('FIRST_PIECE');
                  handleOpenModal();
                }}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold bg-[#E2483D] hover:bg-[#C9372C] text-white shadow-xs shrink-0"
              >
                <Plus className="h-3.5 w-3.5" />
                <span>Re-sample first-piece</span>
              </button>
            </div>
          ) : selectedRun?.status === 'SETUP' ? (
            <div className="p-4 rounded-lg border bg-[#FFF5DB] border-[#E06C00] flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div className="flex items-start sm:items-center gap-3">
                <AlertTriangle className="h-6 w-6 text-[#E06C00] shrink-0 mt-0.5 sm:mt-0" />
                <div>
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-bold text-[#292A2E]">Machine in SETUP mode — First-piece sign-off required</span>
                    <span className="text-xs font-bold uppercase tracking-wider px-2 py-0.5 rounded-[3px] border bg-[#FFF5DB] text-[#693200] border-[#E06C00]">
                      Gate Pending
                    </span>
                  </div>
                  <p className="text-xs text-[#505258] mt-0.5">
                    {firstPieceStatus?.isReleased
                      ? 'First-piece sample has been approved. The machine is ready to be released into active production.'
                      : 'Initial parts must be inspected and released by QA before serial cycle count tracking begins.'}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                {firstPieceStatus?.isReleased ? (
                  <button
                    type="button"
                    onClick={() => void handleReleaseRun()}
                    disabled={isReleasingRun}
                    className="inline-flex items-center gap-1.5 px-4 py-1.5 rounded-md text-xs font-semibold bg-[#216E4E] hover:bg-[#1B573E] text-white shadow-xs disabled:opacity-50"
                  >
                    <Play className="h-3.5 w-3.5" />
                    <span>{isReleasingRun ? 'Releasing...' : 'Release to ACTIVE'}</span>
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={() => {
                      setCheckType('FIRST_PIECE');
                      handleOpenModal();
                    }}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-semibold bg-[#E06C00] hover:bg-[#B35600] text-white shadow-xs"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    <span>Inspect first-piece</span>
                  </button>
                )}
              </div>
            </div>
          ) : (
            <div className="p-3.5 rounded-lg border bg-[#EFFFD6] border-[#6A9A23] flex items-center justify-between">
              <div className="flex items-center gap-3">
                <ShieldCheck className="h-5 w-5 text-[#216E4E] shrink-0" />
                <span className="text-xs font-medium text-[#37471F]">
                  First-piece inspection released by {firstPieceStatus?.firstPieceCheck?.inspector?.username ?? 'QC'}. Machine cycle tracking is active.
                </span>
              </div>
              <span className="text-xs font-bold uppercase tracking-wider px-2 py-0.5 rounded-[3px] border bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]">
                Released
              </span>
            </div>
          )}

          {/* Statistical Process Control & Capability Metrics (Cpk) Card */}
          <div className="p-5 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-[#0B120E24]">
              <div className="flex items-center gap-2">
                <BarChart2 className="h-4 w-4 text-[#1868DB]" />
                <h2 className="text-sm font-bold text-[#292A2E]">Statistical process capability & tolerance metrics (Cp / Cpk)</h2>
              </div>
              {cpkData && (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-[#505258]">Overall Capability:</span>
                  <span
                    className={`text-xs font-bold uppercase tracking-wider px-2 py-0.5 rounded-[3px] border ${
                      cpkData.overallStatus === 'CAPABLE'
                        ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                        : cpkData.overallStatus === 'MARGINAL'
                        ? 'bg-[#FFF5DB] text-[#693200] border-[#E06C00]'
                        : cpkData.overallStatus === 'INCAPABLE'
                        ? 'bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]'
                        : 'bg-[#F1F2F4] text-[#505258] border-[#DCDFE4]'
                    }`}
                  >
                    {cpkData.overallStatus}
                  </span>
                </div>
              )}
            </div>

            {cpkData?.metrics && cpkData.metrics.length > 0 ? (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                {cpkData.metrics.map((m) => (
                  <div
                    key={m.planItemId}
                    className="p-3.5 rounded-lg border border-[#0B120E24] bg-[#F8F8F8] space-y-2.5"
                  >
                    <div className="flex items-start justify-between">
                      <div>
                        <span className="text-xs font-bold text-[#292A2E]">{m.parameterName}</span>
                        <p className="text-xs text-[#6B6E76]">Nominal: {m.targetValue ?? 'N/A'}</p>
                      </div>
                      <span
                        className={`text-xs font-bold px-2 py-0.5 rounded-[3px] border ${
                          m.status === 'CAPABLE'
                            ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                            : m.status === 'MARGINAL'
                            ? 'bg-[#FFF5DB] text-[#693200] border-[#E06C00]'
                            : m.status === 'INCAPABLE'
                            ? 'bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]'
                            : 'bg-[#F1F2F4] text-[#505258] border-[#DCDFE4]'
                        }`}
                      >
                        {m.status}
                      </span>
                    </div>

                    <div className="grid grid-cols-2 gap-2 text-xs pt-1 border-t border-[#0B120E24]">
                      <div>
                        <span className="text-[#6B6E76] block">Cpk Index</span>
                        <span
                          className={`font-mono font-bold text-sm ${
                            m.cpk !== null && m.cpk >= 1.33
                              ? 'text-[#216E4E]'
                              : m.cpk !== null && m.cpk >= 1.0
                              ? 'text-[#E06C00]'
                              : 'text-[#BF2600]'
                          }`}
                        >
                          {m.cpk !== null ? m.cpk.toFixed(2) : '—'}
                        </span>
                      </div>
                      <div>
                        <span className="text-[#6B6E76] block">Cp Index</span>
                        <span className="font-mono font-bold text-sm text-[#292A2E]">
                          {m.cp !== null ? m.cp.toFixed(2) : '—'}
                        </span>
                      </div>
                      <div>
                        <span className="text-[#6B6E76] block">Mean (x̄)</span>
                        <span className="font-mono font-bold text-xs text-[#292A2E]">{m.mean.toFixed(3)}</span>
                      </div>
                      <div>
                        <span className="text-[#6B6E76] block">Std Dev (σ)</span>
                        <span className="font-mono font-bold text-xs text-[#292A2E]">{m.standardDeviation.toFixed(3)}</span>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className="py-8 text-center text-xs text-[#6B6E76]">
                No variable dimensional inspection parameters available for this product.
              </div>
            )}
          </div>

          {/* Grid: Active Inspection Plan & Quality History */}
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            {/* Left Column: Inspection Plan Specification */}
            <div className="p-5 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs space-y-4">
              <div className="flex items-center justify-between pb-3 border-b border-[#0B120E24]">
                <div className="flex items-center gap-2">
                  <ClipboardList className="h-4 w-4 text-[#1868DB]" />
                  <h2 className="text-sm font-bold text-[#292A2E]">Active inspection plan</h2>
                </div>
                {activePlan && (
                  <span className="text-xs font-medium px-2 py-0.5 rounded-[3px] bg-[#E9F2FE] text-[#123263] border border-[#357DE8]">
                    v{activePlan.version}
                  </span>
                )}
              </div>

              {activePlan ? (
                <div className="space-y-3">
                  <div>
                    <p className="text-xs font-semibold text-[#6B6E76]">Plan name</p>
                    <p className="text-sm font-bold text-[#292A2E]">{activePlan.name}</p>
                  </div>

                  <div>
                    <p className="text-xs font-semibold text-[#6B6E76]">Target product</p>
                    <p className="text-xs font-medium text-[#292A2E]">
                      {activePlan.product?.partNumber} — {activePlan.product?.name}
                    </p>
                  </div>

                  <div className="pt-2">
                    <p className="text-xs font-semibold text-[#6B6E76] mb-2">Tolerance parameters ({activePlan.items.length})</p>
                    <div className="space-y-2">
                      {activePlan.items.map((item) => (
                        <div
                          key={item.id}
                          className="p-2.5 rounded-md bg-[#F8F8F8] border border-[#0B120E24] text-xs space-y-1"
                        >
                          <div className="flex items-center justify-between">
                            <span className="font-semibold text-[#292A2E]">{item.sequence}. {item.parameterName}</span>
                            <span className="px-1.5 py-0.2 rounded text-xs bg-[#F1F2F4] text-[#505258] border border-[#DCDFE4]">
                              {item.inspectionStage}
                            </span>
                          </div>
                          {item.measurementType === 'VARIABLE' ? (
                            <div className="text-xs text-[#505258] flex items-center justify-between">
                              <span>Target: <strong className="text-[#292A2E]">{Number(item.targetValue)}</strong></span>
                              <span>Tol: [{Number(item.lowerTolerance)} to {Number(item.upperTolerance)}]</span>
                            </div>
                          ) : (
                            <p className="text-xs text-[#6B6E76]">Visual attribute check (Pass / Fail)</p>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              ) : (
                <p className="text-xs text-[#6B6E76] py-6 text-center">No inspection plan linked to this product.</p>
              )}
            </div>

            {/* Right Columns: Inspection History Logs */}
            <div className="lg:col-span-2 p-5 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs space-y-4">
              <div className="flex items-center justify-between pb-3 border-b border-[#0B120E24]">
                <h2 className="text-sm font-bold text-[#292A2E]">Run inspection logs ({checks.length})</h2>
                <span className="text-xs text-[#6B6E76]">Ordered by most recent</span>
              </div>

              {isLoading ? (
                <div className="py-12 flex justify-center">
                  <div className="h-6 w-6 border-2 border-[#1868DB] border-t-transparent rounded-full animate-spin" />
                </div>
              ) : checks.length === 0 ? (
                <div className="py-12 text-center text-xs text-[#6B6E76]">
                  No inspection checks recorded yet for this run.
                </div>
              ) : (
                <div className="space-y-3">
                  {checks.map((chk) => (
                    <div
                      key={chk.id}
                      className="p-3.5 rounded-lg border border-[#0B120E24] bg-[#FFFFFF] space-y-2 text-xs"
                    >
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-2">
                          <span
                            className={`font-bold px-2 py-0.5 rounded-[3px] border ${
                              chk.disposition === 'RELEASED'
                                ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                                : chk.disposition === 'QUARANTINE'
                                ? 'bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]'
                                : 'bg-[#FFF5DB] text-[#693200] border-[#E06C00]'
                            }`}
                          >
                            {chk.disposition}
                          </span>
                          <span className="font-semibold text-[#292A2E]">
                            {chk.checkType.replace('_', ' ')}
                          </span>
                        </div>
                        <span className="text-[#6B6E76] font-mono">
                          {new Date(chk.checkedAt).toLocaleTimeString()} by {chk.inspector?.username ?? 'QC'}
                        </span>
                      </div>

                      {chk.notes && (
                        <p className="text-xs text-[#505258] bg-[#F8F8F8] p-2 rounded-md">
                          Note: {chk.notes}
                        </p>
                      )}

                      {/* Samples Table */}
                      <div className="border border-[#0B120E24] rounded-md overflow-hidden">
                        <table className="w-full text-left">
                          <thead className="bg-[#F8F8F8] text-[#505258] font-semibold border-b border-[#0B120E24]">
                            <tr>
                              <th className="p-2">Parameter</th>
                              <th className="p-2">Measured</th>
                              <th className="p-2 text-right">Result</th>
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-[#0B120E24]">
                            {chk.samples.map((s) => (
                              <tr key={s.id} className="hover:bg-[#F8F8F8]">
                                <td className="p-2 font-medium text-[#292A2E]">
                                  {s.planItem?.parameterName ?? 'Parameter'}
                                </td>
                                <td className="p-2 font-mono text-[#292A2E]">
                                  {s.measuredValue !== undefined && s.measuredValue !== null
                                    ? Number(s.measuredValue).toFixed(3)
                                    : 'Attribute check'}
                                </td>
                                <td className="p-2 text-right">
                                  <span
                                    className={`px-1.5 py-0.2 rounded font-bold text-xs ${
                                      s.isPassed ? 'text-[#216E4E]' : 'text-[#BF2600]'
                                    }`}
                                  >
                                    {s.isPassed ? 'PASS' : 'FAIL'}
                                  </span>
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Hydraulic Proof Testing (ISO 10100) Tab */}
      {activeTab === 'HYDRAULIC' && (
        <div className="space-y-6">
          {/* Summary KPI Cards */}
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="p-4 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs">
              <span className="text-xs font-bold text-[#6B6E76] uppercase tracking-wider block mb-1">
                Total Proof Tests
              </span>
              <span className="text-2xl font-black text-[#292A2E]">
                {hydraulicTests.length}
              </span>
            </div>
            <div className="p-4 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs">
              <span className="text-xs font-bold text-[#6B6E76] uppercase tracking-wider block mb-1">
                Pass Rate (ISO 10100)
              </span>
              <span className="text-2xl font-black text-[#216E4E]">
                {hydraulicTests.length > 0
                  ? `${(
                      (hydraulicTests.filter((t) => t.resultStatus === 'PASSED').length /
                        hydraulicTests.length) *
                      100
                    ).toFixed(1)}%`
                  : '100%'}
              </span>
            </div>
            <div className="p-4 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs">
              <span className="text-xs font-bold text-[#6B6E76] uppercase tracking-wider block mb-1">
                Acceptance Pressure Standard
              </span>
              <span className="text-2xl font-black text-[#1868DB]">
                ≥ 210 bar
              </span>
            </div>
            <div className="p-4 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs">
              <span className="text-xs font-bold text-[#6B6E76] uppercase tracking-wider block mb-1">
                Max Allowed Pressure Drop
              </span>
              <span className="text-2xl font-black text-[#292A2E]">
                ≤ 2.0 bar / 180s
              </span>
            </div>
          </div>

          {/* Test Records Table */}
          <div className="p-5 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-[#0B120E24]">
              <div className="flex items-center gap-2">
                <FileCheck2 className="h-4 w-4 text-[#1868DB]" />
                <h2 className="text-sm font-bold text-[#292A2E]">
                  Hydraulic Proof Pressure Test Certificates & Logs
                </h2>
              </div>
              <span className="text-xs text-[#6B6E76]">
                ISO 10100 / EN 10204 3.1 Traceable Records
              </span>
            </div>

            {hydraulicTests.length === 0 ? (
              <div className="py-12 text-center text-xs text-[#6B6E76]">
                No hydraulic proof tests recorded yet. Click "Record proof test" to submit test bench results.
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-xs text-left">
                  <thead className="bg-[#F8F8F8] text-[#505258] border-b border-[#0B120E24]">
                    <tr>
                      <th className="p-2.5 font-bold">Tested At</th>
                      <th className="p-2.5 font-bold">Unit Serial</th>
                      <th className="p-2.5 font-bold">Product / Order</th>
                      <th className="p-2.5 font-bold">Test Bench</th>
                      <th className="p-2.5 font-bold">Proof Pressure</th>
                      <th className="p-2.5 font-bold">Hold Time</th>
                      <th className="p-2.5 font-bold">Pressure Drop (ΔP)</th>
                      <th className="p-2.5 font-bold">Relief Valve Crack</th>
                      <th className="p-2.5 font-bold">Status</th>
                      <th className="p-2.5 font-bold">Inspector</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#0B120E24]">
                    {hydraulicTests.map((test) => (
                      <tr key={test.id} className="hover:bg-[#F8F8F8]">
                        <td className="p-2.5 font-mono text-[#6B6E76]">
                          {new Date(test.testedAt).toLocaleString()}
                        </td>
                        <td className="p-2.5 font-mono font-bold text-[#1868DB]">
                          {test.unit?.serialNumber ?? test.unitId}
                        </td>
                        <td className="p-2.5 font-medium text-[#292A2E]">
                          {test.unit?.productionOrder?.product?.name ?? 'Hydraulic Cylinder'}
                          <span className="block text-xs text-[#6B6E76]">
                            PO: {test.unit?.productionOrder?.orderNumber ?? 'N/A'}
                          </span>
                        </td>
                        <td className="p-2.5 font-bold text-[#292A2E]">
                          {test.machine?.code ?? test.machineId}
                        </td>
                        <td className="p-2.5 font-mono font-bold text-[#292A2E]">
                          {Number(test.testPressureBar).toFixed(1)} bar
                        </td>
                        <td className="p-2.5 font-mono text-[#292A2E]">
                          {test.holdingTimeSeconds}s
                        </td>
                        <td className="p-2.5 font-mono font-semibold text-[#216E4E]">
                          {Number(test.pressureDropBar).toFixed(2)} bar
                        </td>
                        <td className="p-2.5 font-mono text-[#6B6E76]">
                          {test.reliefValveCrackBar ? `${Number(test.reliefValveCrackBar).toFixed(1)} bar` : '—'}
                        </td>
                        <td className="p-2.5">
                          <span
                            className={`font-bold px-2 py-0.5 rounded-[3px] border ${
                              test.resultStatus === 'PASSED'
                                ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                                : 'bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]'
                            }`}
                          >
                            {test.resultStatus}
                          </span>
                        </td>
                        <td className="p-2.5 text-[#505258]">
                          {test.inspector?.username ?? 'QC Inspector'}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Karoseri & Hoist PDI Inspections Tab */}
      {activeTab === 'PDI' && (
        <div className="space-y-6">
          <div className="p-5 rounded-lg bg-[#FFFFFF] border border-[#0B120E24] shadow-xs space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-[#0B120E24]">
              <div className="flex items-center gap-2">
                <Truck className="h-4 w-4 text-[#1868DB]" />
                <h2 className="text-sm font-bold text-[#292A2E]">
                  Karoseri Pre-Delivery Inspection (PDI) & Homologation Gates
                </h2>
              </div>
              <span className="text-xs font-semibold text-[#216E4E]">
                PP No. 55 / 2012 & SRUT Ministry of Transportation
              </span>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="p-4 rounded-lg bg-[#F8F8F8] border border-[#0B120E24] space-y-2">
                <h3 className="font-bold text-[#292A2E]">Dump Body Commercial Vehicle Checklist</h3>
                <ul className="space-y-1.5 text-[#505258] list-disc list-inside">
                  <li>Dump body diagonal squareness within ±3.0 mm (Hardox floor)</li>
                  <li>Longitudinal subframe camber and weld penetration (AWS D1.1)</li>
                  <li>Tipping hinge bore alignment & grease nipple fitting</li>
                  <li>Epoxy primer + Polyurethane topcoat DFT ≥ 120 µm</li>
                  <li>Rear underrun protection (RUP) and side guard per UN/ECE R58/R73</li>
                </ul>
              </div>

              <div className="p-4 rounded-lg bg-[#F8F8F8] border border-[#0B120E24] space-y-2">
                <h3 className="font-bold text-[#292A2E]">Hydraulic Telescopic Hoist Checklist</h3>
                <ul className="space-y-1.5 text-[#505258] list-disc list-inside">
                  <li>Mandatory: Valid ISO 10100 proof pressure test passed (≥ 210 bar)</li>
                  <li>Full stroke extension and retraction cycle under dump simulation load</li>
                  <li>Zero hydraulic oil weeping on stage wiper seals & tube glands</li>
                  <li>Relief valve crack pressure verified (235 ± 5 bar)</li>
                  <li>Air bleeding completed; zero aeration in hydraulic oil reservoir</li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Record Check Modal */}
      {isCheckModalOpen && activePlan && (
        <dialog
          open
          className="fixed inset-0 z-50 m-0 h-full w-full max-w-none max-h-none bg-[#050C1F75] backdrop-blur-xs flex items-center justify-center p-4 border-none"
        >
          <div className="max-w-xl w-full bg-[#FFFFFF] rounded-lg border border-[#0B120E24] shadow-xl overflow-hidden animate-in fade-in zoom-in-95 duration-150">
            <div className="p-4 bg-[#FFFFFF] border-b border-[#0B120E24] flex items-center justify-between">
              <div>
                <h3 className="text-base font-bold text-[#292A2E]">Record quality inspection</h3>
                <p className="text-xs text-[#505258]">Product: {activePlan.product?.name} ({activePlan.name})</p>
              </div>
              <button
                type="button"
                onClick={() => setIsCheckModalOpen(false)}
                className="text-[#6B6E76] hover:text-[#292A2E] p-1 rounded-md text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSubmitCheck} className="p-5 space-y-4 max-h-[75vh] overflow-y-auto">
              <div>
                <label htmlFor="check-type-select" className="block text-xs font-semibold text-[#505258] mb-1">Check type</label>
                <select
                  id="check-type-select"
                  value={checkType}
                  onChange={(e) => setCheckType(e.target.value as 'FIRST_PIECE' | 'HOURLY_PATROL' | 'CONTAINMENT')}
                  className="w-full min-h-[32px] px-3 py-1.5 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden font-medium"
                >
                  <option value="FIRST_PIECE">First-piece sign-off (Pre-production release)</option>
                  <option value="HOURLY_PATROL">Hourly patrol inspection</option>
                  <option value="CONTAINMENT">Containment / Defect verification</option>
                </select>
              </div>

              <div className="space-y-3 pt-2">
                <p className="text-xs font-bold text-[#292A2E] border-b border-[#0B120E24] pb-1">
                  Sample measurements & parameters
                </p>

                {activePlan.items.map((item) => {
                  const currentVal = sampleValues[item.id];
                  const numVal = currentVal?.measuredValue !== undefined ? Number(currentVal.measuredValue) : 0;
                  const isWithin =
                    item.measurementType === 'VARIABLE' && item.lowerTolerance && item.upperTolerance
                      ? numVal >= Number(item.lowerTolerance) && numVal <= Number(item.upperTolerance)
                      : true;
                  const delta =
                    item.measurementType === 'VARIABLE' && item.targetValue
                      ? numVal - Number(item.targetValue)
                      : 0;

                  return (
                    <div key={item.id} className="p-3 rounded-md bg-[#F8F8F8] border border-[#0B120E24] space-y-1.5">
                      <div className="flex items-center justify-between">
                        <span className="text-xs font-semibold text-[#292A2E]">{item.sequence}. {item.parameterName}</span>
                        {item.measurementType === 'VARIABLE' && (
                          <span className={`text-xs font-bold px-1.5 py-0.2 rounded border ${
                            isWithin
                              ? 'bg-[#EFFFD6] text-[#37471F] border-[#6A9A23]'
                              : 'bg-[#FFECEB] text-[#5D1F1A] border-[#E2483D]'
                          }`}>
                            {isWithin ? 'In spec' : 'Out of spec'}
                          </span>
                        )}
                      </div>

                      {item.measurementType === 'VARIABLE' ? (
                        <div className="flex items-center gap-3">
                          <div className="flex-1">
                            <input
                              id={`sample-val-${item.id}`}
                              type="number"
                              step="0.001"
                              value={currentVal?.measuredValue ?? ''}
                              onChange={(e) =>
                                setSampleValues((prev) => ({
                                  ...prev,
                                  [item.id]: { measuredValue: parseFloat(e.target.value) || 0 },
                                }))
                              }
                              className="w-full min-h-[32px] px-3 py-1 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden font-medium"
                              placeholder="Enter measured value"
                              required
                            />
                          </div>
                          <span className="text-xs text-[#6B6E76] whitespace-nowrap">
                            Nominal: {Number(item.targetValue)} [{Number(item.lowerTolerance)} - {Number(item.upperTolerance)}]
                            <span className={`ml-1.5 font-mono font-bold ${isWithin ? 'text-[#37471F]' : 'text-[#AE2E24]'}`}>
                              (Δ {delta >= 0 ? `+${delta.toFixed(3)}` : delta.toFixed(3)})
                            </span>
                          </span>
                        </div>
                      ) : (
                        <div className="flex items-center gap-4 pt-1">
                          <label className="inline-flex items-center gap-1.5 text-xs font-medium text-[#292A2E] cursor-pointer">
                            <input
                              type="radio"
                              name={`attr-${item.id}`}
                              checked={currentVal?.isPassed === true}
                              onChange={() =>
                                setSampleValues((prev) => ({
                                  ...prev,
                                  [item.id]: { isPassed: true },
                                }))
                              }
                            />
                            <span>Pass (No defects)</span>
                          </label>
                          <label className="inline-flex items-center gap-1.5 text-xs font-medium text-[#AE2E24] cursor-pointer">
                            <input
                              type="radio"
                              name={`attr-${item.id}`}
                              checked={currentVal?.isPassed === false}
                              onChange={() =>
                                setSampleValues((prev) => ({
                                  ...prev,
                                  [item.id]: { isPassed: false },
                                }))
                              }
                            />
                            <span>Fail (Defect present)</span>
                          </label>
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>

              {checkType === 'FIRST_PIECE' && selectedRun?.status === 'SETUP' && (
                <div className="p-3 rounded-md bg-[#EFFFD6] border border-[#6A9A23] flex items-center gap-2">
                  <input
                    id="auto-release-checkbox"
                    type="checkbox"
                    checked={autoReleaseRunOnPass}
                    onChange={(e) => setAutoReleaseRunOnPass(e.target.checked)}
                    className="h-4 w-4 rounded border-gray-300 text-[#1868DB] focus:ring-[#4688EC]"
                  />
                  <label htmlFor="auto-release-checkbox" className="text-xs font-medium text-[#37471F] cursor-pointer">
                    Release machine from <strong>SETUP</strong> to <strong>ACTIVE</strong> serial production immediately if all tolerances pass
                  </label>
                </div>
              )}

              <div>
                <label htmlFor="check-notes-textarea" className="block text-xs font-semibold text-[#505258] mb-1">Inspector remarks / notes</label>
                <textarea
                  id="check-notes-textarea"
                  rows={2}
                  value={checkNotes}
                  onChange={(e) => setCheckNotes(e.target.value)}
                  placeholder="Optional observations or tool calibration references..."
                  className="w-full px-3 py-2 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div className="flex items-center justify-end gap-3 pt-3 border-t border-[#0B120E24]">
                <button
                  type="button"
                  onClick={() => setIsCheckModalOpen(false)}
                  className="min-h-[32px] px-3 py-1.5 rounded-md text-xs font-medium bg-[#FFFFFF] hover:bg-[#F8F8F8] text-[#292A2E] border border-[#0B120E24] transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={isSubmitting}
                  className="min-h-[32px] px-4 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors disabled:opacity-50"
                >
                  {isSubmitting ? 'Recording...' : 'Submit check & evaluate'}
                </button>
              </div>
            </form>
          </div>
        </dialog>
      )}

      {/* Hydraulic Proof Test Modal (ISO 10100) */}
      {isHydraulicModalOpen && (
        <dialog
          open
          className="fixed inset-0 z-50 m-0 h-full w-full max-w-none max-h-none bg-[#050C1F75] backdrop-blur-xs flex items-center justify-center p-4 border-none"
        >
          <div className="max-w-md w-full bg-[#FFFFFF] rounded-lg border border-[#0B120E24] shadow-xl overflow-hidden animate-in fade-in zoom-in-95 duration-150">
            <div className="p-4 bg-[#FFFFFF] border-b border-[#0B120E24] flex items-center justify-between">
              <div>
                <h3 className="text-base font-bold text-[#292A2E]">Record hydraulic proof test</h3>
                <p className="text-xs text-[#505258]">ISO 10100 Hydrostatic Pressure & Leak Audit</p>
              </div>
              <button
                type="button"
                onClick={() => setIsHydraulicModalOpen(false)}
                className="text-[#6B6E76] hover:text-[#292A2E] p-1 rounded-md text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSubmitHydraulicTest} className="p-5 space-y-4">
              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">
                  Serialized Unit ID or Serial Number *
                </label>
                <input
                  type="text"
                  required
                  placeholder="e.g. KP-2026-0001 or UUID"
                  value={hydUnitId}
                  onChange={(e) => setHydUnitId(e.target.value)}
                  className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">
                  Test Bench Machine Code *
                </label>
                <input
                  type="text"
                  required
                  value={hydMachineId}
                  onChange={(e) => setHydMachineId(e.target.value)}
                  className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[#505258] mb-1">
                    Test Pressure (bar) *
                  </label>
                  <input
                    type="number"
                    step="0.1"
                    min="100"
                    max="450"
                    required
                    value={hydPressure}
                    onChange={(e) => setHydPressure(parseFloat(e.target.value) || 0)}
                    className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                  />
                  <span className="text-[10px] text-[#6B6E76]">Pass standard: ≥ 200 bar</span>
                </div>

                <div>
                  <label className="block text-xs font-semibold text-[#505258] mb-1">
                    Holding Time (seconds) *
                  </label>
                  <input
                    type="number"
                    min="30"
                    max="600"
                    required
                    value={hydHoldTime}
                    onChange={(e) => setHydHoldTime(parseInt(e.target.value, 10) || 0)}
                    className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                  />
                  <span className="text-[10px] text-[#6B6E76]">Standard: ≥ 180s</span>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-[#505258] mb-1">
                    Pressure Drop ΔP (bar) *
                  </label>
                  <input
                    type="number"
                    step="0.01"
                    min="0"
                    max="50"
                    required
                    value={hydPressureDrop}
                    onChange={(e) => setHydPressureDrop(parseFloat(e.target.value) || 0)}
                    className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                  />
                  <span className="text-[10px] text-[#6B6E76]">Pass standard: ≤ 2.0 bar</span>
                </div>

                <div>
                  <label className="block text-xs font-semibold text-[#505258] mb-1">
                    Relief Crack (bar)
                  </label>
                  <input
                    type="number"
                    step="0.1"
                    value={hydReliefCrack}
                    onChange={(e) => setHydReliefCrack(parseFloat(e.target.value) || 0)}
                    className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                  />
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">Notes / Observations</label>
                <textarea
                  rows={2}
                  value={hydNotes}
                  onChange={(e) => setHydNotes(e.target.value)}
                  placeholder="e.g. Zero external weeping observed across gland seals..."
                  className="w-full px-3 py-2 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div className="flex items-center justify-end gap-3 pt-3 border-t border-[#0B120E24]">
                <button
                  type="button"
                  onClick={() => setIsHydraulicModalOpen(false)}
                  className="min-h-[32px] px-3 py-1.5 rounded-md text-xs font-medium bg-[#FFFFFF] hover:bg-[#F8F8F8] text-[#292A2E] border border-[#0B120E24] transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={isSubmitting}
                  className="min-h-[32px] px-4 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors disabled:opacity-50"
                >
                  {isSubmitting ? 'Evaluating...' : 'Submit & Certify'}
                </button>
              </div>
            </form>
          </div>
        </dialog>
      )}

      {/* Karoseri PDI Inspection Modal */}
      {isPdiModalOpen && (
        <dialog
          open
          className="fixed inset-0 z-50 m-0 h-full w-full max-w-none max-h-none bg-[#050C1F75] backdrop-blur-xs flex items-center justify-center p-4 border-none"
        >
          <div className="max-w-md w-full bg-[#FFFFFF] rounded-lg border border-[#0B120E24] shadow-xl overflow-hidden animate-in fade-in zoom-in-95 duration-150">
            <div className="p-4 bg-[#FFFFFF] border-b border-[#0B120E24] flex items-center justify-between">
              <div>
                <h3 className="text-base font-bold text-[#292A2E]">Perform Pre-Delivery Inspection (PDI)</h3>
                <p className="text-xs text-[#505258]">Final SRUT Homologation & Delivery Gate</p>
              </div>
              <button
                type="button"
                onClick={() => setIsPdiModalOpen(false)}
                className="text-[#6B6E76] hover:text-[#292A2E] p-1 rounded-md text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSubmitPdi} className="p-5 space-y-4">
              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">
                  Serialized Unit ID or Serial Number *
                </label>
                <input
                  type="text"
                  required
                  placeholder="e.g. KP-2026-0001"
                  value={pdiUnitId}
                  onChange={(e) => setPdiUnitId(e.target.value)}
                  className="w-full min-h-[32px] px-3 py-1.5 text-xs font-mono rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">
                  PDI Final Disposition *
                </label>
                <select
                  value={pdiDisposition}
                  onChange={(e) => setPdiDisposition(e.target.value as 'RELEASED' | 'QUARANTINE' | 'REJECTED')}
                  className="w-full min-h-[32px] px-3 py-1.5 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden font-medium"
                >
                  <option value="RELEASED">RELEASED (Homologation & Roadworthiness Conforming)</option>
                  <option value="QUARANTINE">QUARANTINE (Minor Touchup / Leakage Detected)</option>
                  <option value="REJECTED">REJECTED (Structural Defect / Failed Proof Test)</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-semibold text-[#505258] mb-1">Inspection Notes & SRUT Plate Number</label>
                <textarea
                  rows={3}
                  value={pdiNotes}
                  onChange={(e) => setPdiNotes(e.target.value)}
                  placeholder="Verify chassis subframe mounting, dump body clearance, paint DFT, and hydraulic hose routing..."
                  className="w-full px-3 py-2 text-xs rounded-md bg-[#FFFFFF] border border-[#8C8F97] focus:border-[#4688EC] text-[#292A2E] outline-hidden"
                />
              </div>

              <div className="flex items-center justify-end gap-3 pt-3 border-t border-[#0B120E24]">
                <button
                  type="button"
                  onClick={() => setIsPdiModalOpen(false)}
                  className="min-h-[32px] px-3 py-1.5 rounded-md text-xs font-medium bg-[#FFFFFF] hover:bg-[#F8F8F8] text-[#292A2E] border border-[#0B120E24] transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={isSubmitting}
                  className="min-h-[32px] px-4 py-1.5 rounded-md text-xs font-semibold bg-[#1868DB] hover:bg-[#1558BC] text-white shadow-xs transition-colors disabled:opacity-50"
                >
                  {isSubmitting ? 'Submitting...' : 'Sign PDI Approval'}
                </button>
              </div>
            </form>
          </div>
        </dialog>
      )}
    </div>
  );
};
