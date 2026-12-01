export type OrderStatus = 'DRAFT' | 'RELEASED' | 'IN_PROGRESS' | 'COMPLETED' | 'CANCELLED';
export type RunStatus = 'SETUP' | 'ACTIVE' | 'PAUSED' | 'COMPLETED';

export interface Product {
  id: string;
  partNumber: string;
  name: string;
  nominalCycleTimeSeconds: number;
}

export interface Mold {
  id: string;
  code: string;
  name: string;
  cavityCount: number;
  totalShots?: number | bigint;
  compatibilities?: Array<{
    id?: string;
    productId: string;
    idealCycleTime?: number;
  }>;
}

export interface OrderOperationStep {
  id: string;
  productionOrderId: string;
  sequence: number;
  operationName: 'MOLDING' | 'SECONDARY_FINISHING' | 'PACKAGING' | string;
  stationType: 'INJECTION_MACHINE' | 'MANUAL_WORKBENCH' | 'PACKAGING_STATION' | string;
  status: 'PENDING' | 'IN_PROGRESS' | 'COMPLETED' | 'SKIPPED';
  quantityIn: number;
  quantityPassed: number;
  quantityScrapped: number;
  startedAt?: string | null;
  completedAt?: string | null;
}

export interface ProductionOrder {
  id: string;
  orderNumber: string;
  productId: string;
  targetQuantity: number;
  packedQuantity?: number;
  status: OrderStatus;
  plannedStartTime: string;
  plannedEndTime?: string | null;
  actualStartTime?: string | null;
  actualEndTime?: string | null;
  assignedMachineId?: string | null;
  assignedMoldId?: string | null;
  priority?: number;
  sequenceOrder?: number;
  schedulingNotes?: string | null;
  externalOrderRef?: string | null;
  dueDate?: string | null;
  externalSyncStatus?: string;
  suggestedMachineCode?: string | null;
  product?: Product;
  assignedMachine?: { id: string; code: string; name: string };
  assignedMold?: Mold;
  operationSteps?: OrderOperationStep[];
  customerName?: string | null;
  chassisModel?: string | null;
  bodyFamily?: string | null;
  vinSerialPrefix?: string | null;
  erpWorkOrderRef?: string | null;
}

export interface UnitGenealogyComponent {
  id: string;
  componentPartNumber: string;
  componentDescription: string;
  supplierLotNumber?: string | null;
  heatNumber?: string | null;
  certificateNumber?: string | null;
  installedAt: string;
}

export interface HydraulicTestRecord {
  id: string;
  testBenchMachineId: string;
  testPressureBar: number;
  holdingDurationSec: number;
  pressureDropBar: number;
  isPass: boolean;
  testerStaffId: string;
  testedAt: string;
  notes?: string | null;
}

export interface SerializedUnit {
  id: string;
  serialNumber: string;
  productionOrderId: string;
  currentStepId?: string | null;
  status:
    | 'PENDING'
    | 'IN_FABRICATION'
    | 'WELDED'
    | 'PAINTED'
    | 'TEST_PASSED'
    | 'TEST_FAILED'
    | 'PDI_PASSED'
    | 'SHIPPED';
  qrCodeData?: string | null;
  heatNumber?: string | null;
  materialSpec?: string | null;
  createdAt: string;
  updatedAt: string;
  genealogyComponents?: UnitGenealogyComponent[];
  hydraulicTests?: HydraulicTestRecord[];
}

export interface ProductionRun {
  id: string;
  productionOrderId: string;
  machineId: string;
  moldId?: string | null;
  toolingId?: string | null;
  serializedUnitId?: string | null;
  status: RunStatus;
  totalShots: number;
  goodQuantity: number;
  rejectQuantity: number;
  startTime: string;
  endTime?: string | null;
  productionOrder?: ProductionOrder;
  mold?: Mold;
  tooling?: {
    id: string;
    code: string;
    name: string;
  } | null;
  machine?: {
    code: string;
    name: string;
  };
}
