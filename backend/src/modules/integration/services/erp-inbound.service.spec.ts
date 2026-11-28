import { describe, it, expect, beforeEach, vi } from 'vitest';
import { ErpInboundService } from './erp-inbound.service.js';
import { NotFoundException, BadRequestException } from '@nestjs/common';
import { PrismaService } from '../../../database/prisma.service.js';
import { ErpWorkOrderInboundDto } from '../dto/erp-work-order-inbound.dto.js';
import { TelemetryGateway } from '../../telemetry/telemetry.gateway.js';

describe('ErpInboundService', () => {
  let service: ErpInboundService;
  let prismaMock: any;
  let gatewayMock: any;

  const validPayload: ErpWorkOrderInboundDto = {
    orderNumber: 'WO-HYD-2026-0042',
    erpWorkOrderRef: 'ERP-WO-90812',
    productPartNumber: 'DUMP-BODY-U-TYPE-25M3',
    customerName: 'PT United Tractors Tbk',
    salesOrderRef: 'SO-2026-1011',
    chassisModel: 'HINO FM 260 JD',
    bodyFamily: 'DUMP_U_TYPE',
    vinSerialPrefix: 'HYD-DB-2026',
    targetQuantity: 1,
    plannedStartTime: '2026-12-01T08:00:00Z',
    dueDate: '2026-12-05T17:00:00Z',
    priority: 1,
    notes: 'Urgent Mining Delivery',
    routingSteps: [
      { sequence: 10, operationCode: 'OP-SHEAR', operationName: 'Plate Cutting & Shearing', stationType: 'SHEARING_CNC', standardCycleTimeSec: 1800 },
      { sequence: 20, operationCode: 'OP-BEND', operationName: 'Press Brake Bending', stationType: 'PRESS_BRAKE_BENDING', standardCycleTimeSec: 3600 },
      { sequence: 30, operationCode: 'OP-HONE', operationName: 'Vertical Honing', stationType: 'VERTICAL_HONING', standardCycleTimeSec: 2400 },
      { sequence: 40, operationCode: 'OP-WELD', operationName: 'Body Fit-Up & Welding', stationType: 'WELDING_BAY', standardCycleTimeSec: 7200 },
      { sequence: 50, operationCode: 'OP-PAINT', operationName: 'Shot Blast & CNC Painting', stationType: 'CNC_PAINTING', standardCycleTimeSec: 5400 },
      { sequence: 60, operationCode: 'OP-ASSY', operationName: 'Chassis Mounting & Assembly', stationType: 'ASSEMBLY_BAY', standardCycleTimeSec: 7200 },
      { sequence: 70, operationCode: 'OP-TEST', operationName: 'Hydraulic Test Bench', stationType: 'HYDRAULIC_TEST_BENCH', standardCycleTimeSec: 1800, requiresInspection: true },
      { sequence: 80, operationCode: 'OP-PDI', operationName: 'Final Inspection & PDI', stationType: 'PDI_STATION', standardCycleTimeSec: 1200, requiresInspection: true },
    ],
    bomItems: [
      { itemCode: 'PLT-HARDOX-450-6MM', stepSequence: 10, requiredQuantity: 2.0, uom: 'SHEET' },
      { itemCode: 'PIPE-SEAMLESS-ST52', stepSequence: 30, requiredQuantity: 1.0, uom: 'METER' },
    ],
    serializedUnits: [
      { serialNumber: 'HYD-DB-2026-0001', chassisNumber: 'HINO-FM260-98213' },
    ],
  };

  beforeEach(() => {
    prismaMock = {
      product: {
        findUnique: vi.fn(),
      },
      productionOrder: {
        findFirst: vi.fn(),
        findUnique: vi.fn(),
        create: vi.fn(),
        findMany: vi.fn(),
      },
      material: {
        findMany: vi.fn(),
      },
      orderRequiredMaterial: {
        create: vi.fn(),
      },
      serializedUnit: {
        create: vi.fn(),
      },
      $transaction: vi.fn(async (cb) => {
        return cb(prismaMock);
      }),
    };

    gatewayMock = {
      broadcastSchedulingEvent: vi.fn(),
    };

    service = new ErpInboundService(prismaMock as unknown as PrismaService, gatewayMock as unknown as TelemetryGateway);
  });

  it('should successfully ingest an ERP Work Order with dynamic routing and pre-generated serialized units', async () => {
    prismaMock.product.findUnique.mockResolvedValue({
      id: 'prod-uuid-1',
      partNumber: 'DUMP-BODY-U-TYPE-25M3',
      name: 'Dump Body U-Type 25m3 Hardox',
    });
    prismaMock.productionOrder.findFirst.mockResolvedValue(null);
    prismaMock.productionOrder.findUnique.mockResolvedValueOnce(null); // uniqueness check

    prismaMock.material.findMany.mockResolvedValue([
      { id: 'mat-1', code: 'PLT-HARDOX-450-6MM' },
      { id: 'mat-2', code: 'PIPE-SEAMLESS-ST52' },
    ]);

    const mockCreatedOrder = {
      id: 'order-uuid-1',
      orderNumber: validPayload.orderNumber,
      erpWorkOrderRef: validPayload.erpWorkOrderRef,
      status: 'RELEASED',
      customerName: validPayload.customerName,
      targetQuantity: 1,
      operationSteps: validPayload.routingSteps.map((s) => ({
        id: `step-${s.sequence}`,
        sequence: s.sequence,
        operationCode: s.operationCode,
        operationName: s.operationName,
        stationType: s.stationType,
        status: 'PENDING',
      })),
      serializedUnits: [
        {
          id: 'unit-1',
          serialNumber: 'HYD-DB-2026-0001',
          chassisNumber: 'HINO-FM260-98213',
          status: 'IN_FABRICATION',
        },
      ],
      requiredMaterials: [
        { id: 'req-1', stepSequence: 10, materialId: 'mat-1' },
      ],
    };

    prismaMock.productionOrder.create.mockResolvedValue(mockCreatedOrder);
    prismaMock.productionOrder.findUnique.mockResolvedValueOnce(mockCreatedOrder); // final return

    const result = await service.ingestWorkOrder(validPayload);

    expect(prismaMock.product.findUnique).toHaveBeenCalledWith({
      where: { partNumber: 'DUMP-BODY-U-TYPE-25M3' },
    });
    expect(prismaMock.productionOrder.create).toHaveBeenCalled();
    expect(prismaMock.orderRequiredMaterial.create).toHaveBeenCalledTimes(2);
    expect(prismaMock.serializedUnit.create).toHaveBeenCalledTimes(1);
    expect(gatewayMock.broadcastSchedulingEvent).toHaveBeenCalledWith(
      'scheduling:timeline_updated',
      expect.objectContaining({
        action: 'ERP_ORDER_RELEASED',
        orderNumber: 'WO-HYD-2026-0042',
      }),
    );
    expect(result).toBeDefined();
    expect(result?.erpWorkOrderRef).toBe('ERP-WO-90812');
  });

  it('should throw NotFoundException if product does not exist in MES catalog', async () => {
    prismaMock.product.findUnique.mockResolvedValue(null);

    await expect(service.ingestWorkOrder(validPayload)).rejects.toThrow(NotFoundException);
  });

  it('should throw BadRequestException if orderNumber already exists', async () => {
    prismaMock.product.findUnique.mockResolvedValue({ id: 'p1' });
    prismaMock.productionOrder.findFirst.mockResolvedValue(null); // ref ok
    prismaMock.productionOrder.findUnique.mockResolvedValue({ id: 'existing-order' }); // dup orderNumber

    await expect(service.ingestWorkOrder(validPayload)).rejects.toThrow(BadRequestException);
  });
});
