import type { LoginResponse } from '../types/auth.js';
import type { Machine } from '../types/machine.js';
import type { AndonTicket } from '../types/andon.js';
import type { ProductionOrder, ProductionRun, Product, Mold, OrderOperationStep, SerializedUnit } from '../types/production.js';
import type { OeeCalculationResult, PlantOeeResponse, ExecutiveOeeAnalyticsResponse, ExecutiveOeeFilterParams } from '../types/oee.js';
import type { Material, MaterialLot, RunGenealogy, LotGenealogy, CartonGenealogy, QuarantineResponse, HopperLevel } from '../types/materials.js';
import type {
  InspectionPlan,
  QualityCheck,
  FirstPieceReleaseStatus,
  CpkAnalyticsResponse,
  HydraulicTestRecordDto,
  RecordHydraulicTestInput,
  RecordPdiInspectionInput,
} from '../types/quality.js';
import type { MoldPmSchedule, MaintenanceWorkOrder } from '../types/maintenance.js';
import type { PackagingUnit, RunReconciliation, NetworkPrinterInfo, PrintResult } from '../types/packaging.js';
import type { SchedulingTimelineResponse, MoldChangeoverRule } from '../types/scheduling.js';
import type {
  DigitalTravelerRecord,
  CertificateOfConformanceDto,
  TravelerRunSummaryDto,
  SignoffTravelerPayload,
} from '../types/traveler.js';
import type {
  IotGatewayStatus,
  RawPacketRecord,
  MachineIngestSource,
  ModbusGatewayStatus,
  IngestSourceMode,
  ModbusClientConfig,
} from '../types/iot-gateway.js';
import type {
  SpcParameter,
  SpcResponse,
  FmeaResponse,
  CycleTimeDistributionResponse,
} from '../types/analytics.js';
import type {
  ManagedUser,
  SystemRole,
  CreateUserPayload,
  UpdateUserPayload,
  AuditPaginatedResponse,
  AuditStats,
  AuditFilterParams,
} from '../types/user-admin.js';
import type {
  ScopeNode,
  IamPermission,
  IamRole,
  IamRoleAssignment,
  RoleImpactPreview,
  EffectiveAccessResponse,
  CanCheckResponse,
} from '../types/iam.js';

const API_BASE_URL = '/api/v1';

class ApiError extends Error {
  public status: number;
  public data?: unknown;

  constructor(status: number, message: string, data?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.data = data;
  }
}

class ApiService {
  private token: string | null = null;

  constructor() {
    this.token = localStorage.getItem('mes_auth_token');
  }

  public setToken(token: string | null) {
    this.token = token;
    if (token) {
      localStorage.setItem('mes_auth_token', token);
    } else {
      localStorage.removeItem('mes_auth_token');
    }
  }

  public getToken(): string | null {
    return this.token;
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string>),
    };

    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }

    const response = await fetch(url, {
      ...options,
      headers,
    });

    if (!response.ok) {
      let errorData: unknown;
      try {
        errorData = await response.json();
      } catch {
        errorData = await response.text();
      }
      const message =
        typeof errorData === 'object' && errorData !== null && 'message' in errorData
          ? String((errorData as { message: unknown }).message)
          : `HTTP ${response.status}: ${response.statusText}`;
      throw new ApiError(response.status, message, errorData);
    }

    if (response.status === 204) {
      return {} as T;
    }

    return response.json() as Promise<T>;
  }

  // --- Auth Endpoints ---
  public async login(username: string, password = 'password123'): Promise<LoginResponse> {
    const data = await this.request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    });
    this.setToken(data.accessToken);
    return data;
  }

  // --- Machine Endpoints ---
  public async getMachines(areaId?: string): Promise<Machine[]> {
    const query = areaId ? `?areaId=${encodeURIComponent(areaId)}` : '';
    return this.request<Machine[]>(`/machines${query}`);
  }

  public async getMachineById(id: string): Promise<Machine> {
    return this.request<Machine>(`/machines/${encodeURIComponent(id)}`);
  }

  // --- Master Data (Products & Molds) ---
  public async getProducts(): Promise<Product[]> {
    return this.request<Product[]>('/products');
  }

  public async getMolds(): Promise<Mold[]> {
    return this.request<Mold[]>('/molds');
  }

  // --- Simulator Endpoints ---
  public async getSimulatorStatus(): Promise<{
    isRunning: boolean;
    speedMultiplier: number;
    baseTickIntervalMs: number;
    currentSeed: number;
    nodes: Array<{
      machineCode: string;
      name: string;
      tonnage: number;
      normalizedStatus: string;
      rawStatus: string;
      cycleCounter: number;
      currentPhase: string;
      nominalCycleTimeSeconds: number;
      isSlowCycleActive: boolean;
      isFaultActive: boolean;
      activeFaultCode: string | null;
      isDisconnected: boolean;
      latestMetrics?: import('../types/machine.js').TelemetryMetrics;
    }>;
  }> {
    return this.request('/simulator/status');
  }

  public async startSimulator(): Promise<{ status: string }> {
    return this.request('/simulator/start', { method: 'POST' });
  }

  public async stopSimulator(): Promise<{ status: string }> {
    return this.request('/simulator/stop', { method: 'POST' });
  }

  public async setSimulatorSpeed(speedMultiplier: number): Promise<{ status: string; speedMultiplier: number }> {
    return this.request('/simulator/speed', {
      method: 'POST',
      body: JSON.stringify({ speedMultiplier }),
    });
  }

  public async resetSimulator(seed?: number): Promise<{ status: string }> {
    return this.request('/simulator/reset', {
      method: 'POST',
      body: JSON.stringify({ seed }),
    });
  }

  public async triggerScenario(dto: {
    machineCode: string;
    scenario: 'NORMAL' | 'SLOW_CYCLE' | 'HEATER_FAULT' | 'ESTOP' | 'DISCONNECT';
    customCycleTimeSeconds?: number;
    faultCode?: string;
  }): Promise<{ status: string; message: string }> {
    return this.request('/simulator/scenarios/trigger', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  // --- Production Endpoints ---
  public async getOrders(params?: { status?: string; productId?: string }): Promise<ProductionOrder[]> {
    const query = new URLSearchParams();
    if (params?.status) query.set('status', params.status);
    if (params?.productId) query.set('productId', params.productId);
    const qs = query.toString() ? `?${query.toString()}` : '';
    return this.request<ProductionOrder[]>(`/production/orders${qs}`);
  }

  public async createOrder(dto: {
    orderNumber: string;
    productId: string;
    targetQuantity: number;
    plannedStartTime: string;
  }): Promise<ProductionOrder> {
    return this.request<ProductionOrder>('/production/orders', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async releaseOrder(id: string): Promise<ProductionOrder> {
    return this.request<ProductionOrder>(`/production/orders/${encodeURIComponent(id)}/release`, {
      method: 'PATCH',
    });
  }

  public async getOrderSerializedUnits(orderId: string): Promise<SerializedUnit[]> {
    return this.request<SerializedUnit[]>(`/production/orders/${encodeURIComponent(orderId)}/units`);
  }

  public async getUnitGenealogy(serialNumber: string): Promise<SerializedUnit> {
    return this.request<SerializedUnit>(`/production/units/${encodeURIComponent(serialNumber)}/genealogy`);
  }

  public async getRuns(params?: { machineId?: string; status?: string }): Promise<ProductionRun[]> {
    const query = new URLSearchParams();
    if (params?.machineId) query.set('machineId', params.machineId);
    if (params?.status) query.set('status', params.status);
    const qs = query.toString() ? `?${query.toString()}` : '';
    return this.request<ProductionRun[]>(`/production/runs${qs}`);
  }

  public async getActiveRun(machineId: string): Promise<ProductionRun | null> {
    try {
      return await this.request<ProductionRun>(`/production/runs/active/${encodeURIComponent(machineId)}`);
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null;
      throw err;
    }
  }

  public async startRun(dto: {
    productionOrderId: string;
    machineId: string;
    moldId: string;
  }): Promise<ProductionRun> {
    return this.request<ProductionRun>('/production/runs/start', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async pauseRun(id: string): Promise<ProductionRun> {
    return this.request<ProductionRun>(`/production/runs/${encodeURIComponent(id)}/pause`, {
      method: 'POST',
    });
  }

  public async completeRun(id: string): Promise<ProductionRun> {
    return this.request<ProductionRun>(`/production/runs/${encodeURIComponent(id)}/complete`, {
      method: 'POST',
    });
  }

  public async releaseRunToActive(id: string): Promise<ProductionRun> {
    return this.request<ProductionRun>(`/production/runs/${encodeURIComponent(id)}/release-to-active`, {
      method: 'POST',
    });
  }

  public async recordScrap(runId: string, dto: {
    quantity: number;
    defectCode: string;
    notes?: string;
  }): Promise<ProductionRun> {
    return this.request<ProductionRun>(`/production/runs/${encodeURIComponent(runId)}/scrap`, {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  // --- OEE Endpoints ---
  public async getExecutiveOeeAnalytics(params?: ExecutiveOeeFilterParams): Promise<ExecutiveOeeAnalyticsResponse> {
    const query = new URLSearchParams();
    if (params?.areaId) query.set('areaId', params.areaId);
    if (params?.machineId) query.set('machineId', params.machineId);
    if (params?.window) query.set('window', params.window);
    if (params?.startDate) query.set('startDate', params.startDate);
    if (params?.endDate) query.set('endDate', params.endDate);
    const qs = query.toString() ? `?${query.toString()}` : '';
    return this.request<ExecutiveOeeAnalyticsResponse>(`/oee/executive${qs}`);
  }

  public async getMachineOee(machineId: string, window: 'RUN' | 'SHIFT' | 'DAY' = 'SHIFT'): Promise<OeeCalculationResult> {
    return this.request<OeeCalculationResult>(`/oee/machines/${encodeURIComponent(machineId)}?window=${window}`);
  }

  public async getPlantOee(window: 'SHIFT' | 'DAY' = 'SHIFT'): Promise<PlantOeeResponse> {
    return this.request<PlantOeeResponse>(`/oee/plant?window=${window}`);
  }

  // --- Andon Endpoints ---
  public async getAndonTickets(params?: { machineId?: string; status?: string }): Promise<AndonTicket[]> {
    const query = new URLSearchParams();
    if (params?.machineId) query.set('machineId', params.machineId);
    if (params?.status) query.set('status', params.status);
    const qs = query.toString() ? `?${query.toString()}` : '';
    return this.request<AndonTicket[]>(`/andon/tickets${qs}`);
  }

  public async createAndonTicket(dto: {
    machineId: string;
    category: string;
    description: string;
    priority?: string;
  }): Promise<AndonTicket> {
    return this.request<AndonTicket>('/andon/tickets', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async acknowledgeAndonTicket(id: string): Promise<AndonTicket> {
    return this.request<AndonTicket>(`/andon/tickets/${encodeURIComponent(id)}/acknowledge`, {
      method: 'POST',
    });
  }

  public async resolveAndonTicket(id: string, dto: {
    downtimeReasonId?: string;
    downtimeClassification?: string;
    correctiveAction?: string;
  }): Promise<AndonTicket> {
    return this.request<AndonTicket>(`/andon/tickets/${encodeURIComponent(id)}/resolve`, {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async getAndonPareto(): Promise<Array<{ downtimeCategory: string; count: number; totalDurationMinutes: number }>> {
    return this.request('/andon/analytics/pareto');
  }

  public async getAndonMttr(): Promise<{
    mttrMinutes: number;
    mttdMinutes: number;
    totalIncidents: number;
  }> {
    return this.request('/andon/analytics/mttr');
  }

  // --- Materials Endpoints ---
  public async getMaterials(): Promise<Material[]> {
    return this.request<Material[]>('/materials');
  }

  public async getMaterialLots(materialId?: string, status?: string): Promise<MaterialLot[]> {
    const params = new URLSearchParams();
    if (materialId) params.append('materialId', materialId);
    if (status) params.append('status', status);
    const query = params.toString() ? `?${params.toString()}` : '';
    return this.request<MaterialLot[]>(`/materials/lots/list${query}`);
  }

  public async loadHopper(dto: { runId: string; materialLotId: string; quantityKg: number }): Promise<unknown> {
    return this.request('/materials/hopper-load', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async getRunGenealogy(runId: string): Promise<RunGenealogy> {
    return this.request<RunGenealogy>(`/materials/genealogy/run/${encodeURIComponent(runId)}`);
  }

  public async getLotGenealogy(lotNumber: string): Promise<LotGenealogy> {
    return this.request<LotGenealogy>(`/materials/genealogy/lot/${encodeURIComponent(lotNumber)}`);
  }

  public async getCartonGenealogy(barcode: string): Promise<CartonGenealogy> {
    return this.request<CartonGenealogy>(`/materials/genealogy/carton/${encodeURIComponent(barcode)}`);
  }

  public async quarantineLot(lotId: string, reason?: string): Promise<QuarantineResponse> {
    return this.request<QuarantineResponse>(`/materials/lots/${encodeURIComponent(lotId)}/quarantine`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    });
  }

  public async getHopperLevels(): Promise<HopperLevel[]> {
    return this.request<HopperLevel[]>('/materials/hopper/levels');
  }

  // --- Quality Endpoints ---
  public async getInspectionPlans(productId?: string): Promise<InspectionPlan[]> {
    const query = productId ? `?productId=${encodeURIComponent(productId)}` : '';
    return this.request<InspectionPlan[]>(`/quality/plans${query}`);
  }

  public async getRunQualityChecks(runId: string): Promise<QualityCheck[]> {
    return this.request<QualityCheck[]>(`/quality/checks/run/${encodeURIComponent(runId)}`);
  }

  public async recordQualityCheck(dto: {
    runId: string;
    checkType: string;
    disposition?: string;
    notes?: string;
    samples: Array<{ planItemId: string; measuredValue?: number; isPassed?: boolean }>;
  }): Promise<QualityCheck> {
    return this.request<QualityCheck>('/quality/checks', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async getFirstPieceStatus(runId: string): Promise<FirstPieceReleaseStatus> {
    return this.request<FirstPieceReleaseStatus>(`/quality/runs/${encodeURIComponent(runId)}/first-piece-status`);
  }

  public async getCpkAnalytics(params?: {
    productId?: string;
    planItemId?: string;
    runId?: string;
  }): Promise<CpkAnalyticsResponse> {
    const queryParams = new URLSearchParams();
    if (params?.productId) queryParams.append('productId', params.productId);
    if (params?.planItemId) queryParams.append('planItemId', params.planItemId);
    if (params?.runId) queryParams.append('runId', params.runId);
    const query = queryParams.toString() ? `?${queryParams.toString()}` : '';
    return this.request<CpkAnalyticsResponse>(`/quality/cpk${query}`);
  }

  public async getHydraulicTests(unitId?: string): Promise<HydraulicTestRecordDto[]> {
    const qs = unitId ? `?unitId=${encodeURIComponent(unitId)}` : '';
    return this.request<HydraulicTestRecordDto[]>(`/quality/hydraulic-tests${qs}`);
  }

  public async recordHydraulicTest(data: RecordHydraulicTestInput): Promise<HydraulicTestRecordDto> {
    return this.request<HydraulicTestRecordDto>('/quality/hydraulic-test', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  public async recordPdiInspection(data: RecordPdiInspectionInput): Promise<QualityCheck> {
    return this.request<QualityCheck>('/quality/pdi-inspection', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  public async getToolings(stationType?: string): Promise<any[]> {
    const qs = stationType ? `?stationType=${encodeURIComponent(stationType)}` : '';
    return this.request<any[]>(`/toolings${qs}`);
  }

  // --- Maintenance Endpoints ---
  public async getMoldPmSchedules(moldId: string): Promise<MoldPmSchedule[]> {
    return this.request<MoldPmSchedule[]>(`/maintenance/schedules/mold/${encodeURIComponent(moldId)}`);
  }

  public async getMaintenanceWorkOrders(filter?: {
    moldId?: string;
    machineId?: string;
    status?: string;
    workType?: string;
  }): Promise<MaintenanceWorkOrder[]> {
    const params = new URLSearchParams();
    if (filter?.moldId) params.append('moldId', filter.moldId);
    if (filter?.machineId) params.append('machineId', filter.machineId);
    if (filter?.status) params.append('status', filter.status);
    if (filter?.workType) params.append('workType', filter.workType);
    const query = params.toString() ? `?${params.toString()}` : '';
    return this.request<MaintenanceWorkOrder[]>(`/maintenance/work-orders${query}`);
  }

  public async updateWorkOrderStatus(
    id: string,
    dto: { status?: string; assignedTechId?: string; checklistPayload?: string },
  ): Promise<MaintenanceWorkOrder> {
    return this.request<MaintenanceWorkOrder>(`/maintenance/work-orders/${encodeURIComponent(id)}/status`, {
      method: 'PATCH',
      body: JSON.stringify(dto),
    });
  }

  // --- Packaging Endpoints ---
  public async createPackagingUnit(dto: {
    runId: string;
    partCount: number;
    palletId?: string;
    barcode?: string;
  }): Promise<PackagingUnit> {
    return this.request<PackagingUnit>('/packaging/units', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async getPackagingUnits(runId?: string, palletId?: string): Promise<PackagingUnit[]> {
    const params = new URLSearchParams();
    if (runId) params.append('runId', runId);
    if (palletId) params.append('palletId', palletId);
    const query = params.toString() ? `?${params.toString()}` : '';
    return this.request<PackagingUnit[]>(`/packaging/units${query}`);
  }

  public async reconcileRunPackaging(runId: string): Promise<RunReconciliation> {
    return this.request<RunReconciliation>(`/packaging/reconcile/run/${encodeURIComponent(runId)}`);
  }

  public async getPackagingPrinters(): Promise<NetworkPrinterInfo[]> {
    return this.request<NetworkPrinterInfo[]>('/packaging/printers');
  }

  public async testNetworkPrinter(printerIp: string, printerPort = 9100): Promise<PrintResult & { isOnline: boolean }> {
    return this.request<PrintResult & { isOnline: boolean }>('/packaging/printers/test', {
      method: 'POST',
      body: JSON.stringify({ printerIp, printerPort }),
    });
  }

  public async getCartonZpl(barcode: string): Promise<{ barcode: string; zpl: string }> {
    return this.request<{ barcode: string; zpl: string }>(`/packaging/cartons/${encodeURIComponent(barcode)}/zpl`);
  }

  public async printCartonToNetwork(dto: {
    barcode: string;
    printerIp?: string;
    printerPort?: number;
    copies?: number;
  }): Promise<PrintResult> {
    return this.request<PrintResult>('/packaging/printers/print-carton', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  // --- Hybrid Operation Steps Endpoints ---
  public async getOrderOperationSteps(orderId: string): Promise<OrderOperationStep[]> {
    return this.request<OrderOperationStep[]>(`/production/orders/${encodeURIComponent(orderId)}/steps`);
  }

  public async updateOrderOperationStep(
    orderId: string,
    stepId: string,
    data: {
      status?: string;
      quantityIn?: number;
      quantityPassed?: number;
      quantityScrapped?: number;
    },
  ): Promise<OrderOperationStep> {
    return this.request<OrderOperationStep>(
      `/production/orders/${encodeURIComponent(orderId)}/steps/${encodeURIComponent(stepId)}`,
      {
        method: 'PATCH',
        body: JSON.stringify(data),
      },
    );
  }

  // --- Production Scheduling & Gantt Endpoints ---
  public async getSchedulingTimeline(startDate?: string, endDate?: string, areaId?: string): Promise<SchedulingTimelineResponse> {
    const params = new URLSearchParams();
    if (startDate) params.append('startDate', startDate);
    if (endDate) params.append('endDate', endDate);
    if (areaId) params.append('areaId', areaId);
    const query = params.toString() ? `?${params.toString()}` : '';
    return this.request<SchedulingTimelineResponse>(`/scheduling/timeline${query}`);
  }

  public async getSchedulingBacklog(): Promise<ProductionOrder[]> {
    return this.request<ProductionOrder[]>('/scheduling/backlog');
  }

  public async scheduleOrder(
    orderId: string,
    dto: {
      machineId: string;
      moldId?: string;
      toolingId?: string;
      plannedStartTime: string;
      plannedEndTime?: string;
      priority?: number;
      schedulingNotes?: string;
    },
  ): Promise<ProductionOrder> {
    return this.request<ProductionOrder>(`/scheduling/orders/${encodeURIComponent(orderId)}/schedule`, {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async rescheduleOrder(
    orderId: string,
    dto: {
      machineId?: string;
      moldId?: string;
      plannedStartTime: string;
      plannedEndTime?: string;
    },
  ): Promise<ProductionOrder> {
    return this.request<ProductionOrder>(`/scheduling/orders/${encodeURIComponent(orderId)}/reschedule`, {
      method: 'PATCH',
      body: JSON.stringify(dto),
    });
  }

  public async unscheduleOrder(orderId: string): Promise<ProductionOrder> {
    return this.request<ProductionOrder>(`/scheduling/orders/${encodeURIComponent(orderId)}/unschedule`, {
      method: 'POST',
    });
  }

  public async releaseScheduledOrder(orderId: string): Promise<ProductionOrder> {
    return this.request<ProductionOrder>(`/scheduling/orders/${encodeURIComponent(orderId)}/release`, {
      method: 'POST',
    });
  }

  public async getMoldChangeovers(): Promise<MoldChangeoverRule[]> {
    return this.request<MoldChangeoverRule[]>('/scheduling/changeovers');
  }

  public async upsertMoldChangeover(dto: {
    fromMoldId: string;
    toMoldId: string;
    setupMinutes: number;
    purgeMinutes: number;
  }): Promise<MoldChangeoverRule> {
    return this.request<MoldChangeoverRule>('/scheduling/changeovers', {
      method: 'PUT',
      body: JSON.stringify(dto),
    });
  }

  // --- External PPSS Integration Endpoints ---
  public async getPlantCapabilities(): Promise<any> {
    return this.request<any>('/integration/capabilities');
  }

  public async getIntegrationWebhookConfig(): Promise<any> {
    return this.request<any>('/integration/webhook-config');
  }

  public async updateIntegrationWebhookConfig(dto: {
    targetUrl: string;
    secretToken: string;
    isActive?: boolean;
    events?: string;
  }): Promise<any> {
    return this.request<any>('/integration/webhook-config', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async testIntegrationPing(): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>('/integration/test-ping', {
      method: 'POST',
    });
  }

  // --- PLM & Enterprise Integration Endpoints ---
  public async getPlmRecipes(): Promise<any[]> {
    return this.request<any[]>('/integration/plm/recipes');
  }

  public async getServiceAccounts(): Promise<any[]> {
    return this.request<any[]>('/integration/service-accounts');
  }

  public async syncPlmRecipe(dto: any): Promise<any> {
    return this.request<any>('/integration/plm/recipes', {
      method: 'PUT',
      body: JSON.stringify(dto),
    });
  }

  public async releaseQmsQc(dto: any): Promise<any> {
    return this.request<any>('/integration/qms/qc-release', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  // --- Digital Traveler & CoC Endpoints ---
  public async getTravelerRuns(): Promise<TravelerRunSummaryDto[]> {
    return this.request<TravelerRunSummaryDto[]>('/traveler/runs');
  }

  public async getDigitalTraveler(runId: string): Promise<DigitalTravelerRecord> {
    return this.request<DigitalTravelerRecord>(`/traveler/${encodeURIComponent(runId)}`);
  }

  public async signoffTraveler(
    runId: string,
    dto: SignoffTravelerPayload,
  ): Promise<{
    success: boolean;
    status: string;
    signedBy: string;
    tamperProofHash: string;
    signedAt: string;
  }> {
    return this.request(`/traveler/${encodeURIComponent(runId)}/signoff`, {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async getCertificateOfConformance(runId: string): Promise<CertificateOfConformanceDto> {
    return this.request<CertificateOfConformanceDto>(`/traveler/${encodeURIComponent(runId)}/coc`);
  }

  // --- Industrial IoT Gateway Endpoints ---
  public async getIotGatewayStatus(): Promise<IotGatewayStatus> {
    return this.request<IotGatewayStatus>('/iot-gateway/status');
  }

  public async getIotGatewayPackets(machineCode?: string, limit = 20): Promise<RawPacketRecord[]> {
    const params = new URLSearchParams();
    if (machineCode) params.append('machineCode', machineCode);
    if (limit) params.append('limit', limit.toString());
    const query = params.toString() ? `?${params.toString()}` : '';
    return this.request<RawPacketRecord[]>(`/iot-gateway/packets${query}`);
  }

  public async simulateEuromap77Packet(
    machineCode: string,
    overrides?: Record<string, unknown>,
  ): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>('/iot-gateway/simulate-euromap77', {
      method: 'POST',
      body: JSON.stringify({ machineCode, ...overrides }),
    });
  }

  public async getIngestSources(): Promise<MachineIngestSource[]> {
    return this.request<MachineIngestSource[]>('/iot-gateway/ingest-sources');
  }

  public async updateIngestSource(
    machineCode: string,
    data: { source: IngestSourceMode; modbusConfig?: ModbusClientConfig; mqttTopic?: string },
  ): Promise<MachineIngestSource> {
    return this.request<MachineIngestSource>(`/iot-gateway/ingest-sources/${encodeURIComponent(machineCode)}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  public async getModbusStatus(): Promise<ModbusGatewayStatus> {
    return this.request<ModbusGatewayStatus>('/iot-gateway/modbus/status');
  }

  public async writeModbusRegister(dto: {
    machineCode: string;
    registerAddress: number;
    value: number;
  }): Promise<{ success: boolean; machineCode: string; register: number; value: number }> {
    return this.request('/iot-gateway/modbus/write-register', {
      method: 'POST',
      body: JSON.stringify(dto),
    });
  }

  public async pollModbusMachine(machineCode: string): Promise<{ success: boolean; machineCode: string; polled?: string }> {
    return this.request(`/iot-gateway/modbus/poll/${encodeURIComponent(machineCode)}`, {
      method: 'POST',
    });
  }

  // --- Advanced Analytics (SPC & FMEA) ---
  public async getSpcData(
    machineCode: string = 'IMM-01',
    parameter: SpcParameter = 'cushionPositionMm',
    subgroupSize: number = 5,
    sampleCount: number = 100,
  ): Promise<SpcResponse> {
    const params = new URLSearchParams({
      machineCode,
      parameter,
      subgroupSize: subgroupSize.toString(),
      sampleCount: sampleCount.toString(),
    });
    return this.request<SpcResponse>(`/analytics/spc?${params.toString()}`);
  }

  public async getFmeaData(machineCode?: string, riskFilter: string = 'ALL'): Promise<FmeaResponse> {
    const params = new URLSearchParams();
    if (machineCode) params.set('machineCode', machineCode);
    if (riskFilter) params.set('riskFilter', riskFilter);
    return this.request<FmeaResponse>(`/analytics/fmea?${params.toString()}`);
  }

  public async getCycleTimeDistribution(
    machineCode: string = 'IMM-01',
    sampleCount: number = 100,
  ): Promise<CycleTimeDistributionResponse> {
    const params = new URLSearchParams({
      machineCode,
      sampleCount: sampleCount.toString(),
    });
    return this.request<CycleTimeDistributionResponse>(`/analytics/cycle-time-distribution?${params.toString()}`);
  }

  // --- User Administration ---
  public async getManagedUsers(search?: string, role?: string, isActive?: boolean): Promise<ManagedUser[]> {
    const params = new URLSearchParams();
    if (search) params.set('search', search);
    if (role) params.set('role', role);
    if (isActive !== undefined) params.set('isActive', String(isActive));
    return this.request<ManagedUser[]>(`/users?${params.toString()}`);
  }

  public async getSystemRoles(): Promise<SystemRole[]> {
    return this.request<SystemRole[]>('/users/roles');
  }

  public async createManagedUser(payload: CreateUserPayload): Promise<ManagedUser> {
    return this.request<ManagedUser>('/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }

  public async updateManagedUser(id: string, payload: UpdateUserPayload): Promise<ManagedUser> {
    return this.request<ManagedUser>(`/users/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    });
  }

  public async resetUserPassword(id: string, newPassword: string): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/users/${encodeURIComponent(id)}/reset-password`, {
      method: 'PUT',
      body: JSON.stringify({ newPassword }),
    });
  }

  public async toggleUserActive(id: string, isActive: boolean): Promise<ManagedUser> {
    return this.request<ManagedUser>(`/users/${encodeURIComponent(id)}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ isActive }),
    });
  }

  // --- Security Audit Log Explorer ---
  public async getAuditLogs(params?: AuditFilterParams): Promise<AuditPaginatedResponse> {
    const query = new URLSearchParams();
    if (params?.entityType) query.set('entityType', params.entityType);
    if (params?.action) query.set('action', params.action);
    if (params?.userId) query.set('userId', params.userId);
    if (params?.startDate) query.set('startDate', params.startDate);
    if (params?.endDate) query.set('endDate', params.endDate);
    if (params?.search) query.set('search', params.search);
    if (params?.page) query.set('page', params.page.toString());
    if (params?.limit) query.set('limit', params.limit.toString());

    return this.request<AuditPaginatedResponse>(`/audit?${query.toString()}`);
  }

  public async getAuditStats(): Promise<AuditStats> {
    return this.request<AuditStats>('/audit/stats');
  }

  public async getAuditEntityTypes(): Promise<string[]> {
    return this.request<string[]>('/audit/entities');
  }

  public async getAuditActions(): Promise<string[]> {
    return this.request<string[]>('/audit/actions');
  }

  // --- Hierarchical IAM & Scoped RBAC ---

  public async getIamPermissions(): Promise<IamPermission[]> {
    return this.request<IamPermission[]>('/iam/permissions');
  }

  public async getIamRoles(): Promise<IamRole[]> {
    return this.request<IamRole[]>('/iam/roles');
  }

  public async getIamRole(id: string): Promise<IamRole> {
    return this.request<IamRole>(`/iam/roles/${encodeURIComponent(id)}`);
  }

  public async createIamRole(payload: {
    name: string;
    description?: string;
    applicableNodeTypes: string[];
    permissionIds: string[];
  }): Promise<IamRole> {
    return this.request<IamRole>('/iam/roles', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }

  public async previewIamRoleUpdate(
    id: string,
    permissionIds?: string[],
  ): Promise<RoleImpactPreview> {
    return this.request<RoleImpactPreview>(`/iam/roles/${encodeURIComponent(id)}/preview`, {
      method: 'POST',
      body: JSON.stringify({ permissionIds }),
    });
  }

  public async updateIamRole(
    id: string,
    payload: {
      name?: string;
      description?: string;
      applicableNodeTypes?: string[];
      permissionIds?: string[];
    },
  ): Promise<IamRole> {
    return this.request<IamRole>(`/iam/roles/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    });
  }

  public async deleteIamRole(id: string): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/iam/roles/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  }

  public async getScopeTree(includeInactive = false): Promise<ScopeNode[]> {
    return this.request<ScopeNode[]>(`/iam/scope-nodes/tree?includeInactive=${includeInactive}`);
  }

  public async getScopeNode(id: string): Promise<ScopeNode> {
    return this.request<ScopeNode>(`/iam/scope-nodes/${encodeURIComponent(id)}`);
  }

  public async createScopeNode(payload: {
    parentId?: string | null;
    type: string;
    code: string;
    name: string;
    plantId?: string;
    areaId?: string;
    machineId?: string;
  }): Promise<ScopeNode> {
    return this.request<ScopeNode>('/iam/scope-nodes', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }

  public async updateScopeNode(
    id: string,
    payload: {
      parentId?: string | null;
      code?: string;
      name?: string;
      isActive?: boolean;
    },
  ): Promise<ScopeNode> {
    return this.request<ScopeNode>(`/iam/scope-nodes/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    });
  }

  public async deactivateScopeNode(id: string): Promise<ScopeNode> {
    return this.request<ScopeNode>(`/iam/scope-nodes/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  }

  public async getRoleAssignments(params?: {
    userId?: string;
    roleId?: string;
    scopeNodeId?: string;
    activeOnly?: boolean;
  }): Promise<IamRoleAssignment[]> {
    const query = new URLSearchParams();
    if (params?.userId) query.set('userId', params.userId);
    if (params?.roleId) query.set('roleId', params.roleId);
    if (params?.scopeNodeId) query.set('scopeNodeId', params.scopeNodeId);
    if (params?.activeOnly) query.set('activeOnly', 'true');

    return this.request<IamRoleAssignment[]>(`/iam/assignments?${query.toString()}`);
  }

  public async createRoleAssignment(payload: {
    userId: string;
    roleId: string;
    scopeNodeId: string;
    validFrom?: string;
    validTo?: string | null;
  }): Promise<IamRoleAssignment> {
    return this.request<IamRoleAssignment>('/iam/assignments', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }

  public async revokeRoleAssignment(id: string): Promise<{ success: boolean; message: string }> {
    return this.request<{ success: boolean; message: string }>(`/iam/assignments/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
  }

  public async getEffectiveAccess(userId: string, nodeId: string): Promise<EffectiveAccessResponse> {
    return this.request<EffectiveAccessResponse>(
      `/iam/users/${encodeURIComponent(userId)}/effective-access?node_id=${encodeURIComponent(nodeId)}`,
    );
  }

  public async checkIamPermission(payload: {
    userId: string;
    permission: string;
    nodeId: string;
  }): Promise<CanCheckResponse> {
    return this.request<CanCheckResponse>('/iam/check', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  }
}

export const api = new ApiService();
