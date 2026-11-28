import {
  Injectable,
  NotFoundException,
  BadRequestException,
  Logger,
  Optional,
} from '@nestjs/common';
import { PrismaService } from '../../../database/prisma.service.js';
import { ErpWorkOrderInboundDto } from '../dto/erp-work-order-inbound.dto.js';
import { TelemetryGateway } from '../../telemetry/telemetry.gateway.js';
import { Prisma } from '@prisma/client';

@Injectable()
export class ErpInboundService {
  private readonly logger = new Logger(ErpInboundService.name);

  constructor(
    private readonly prisma: PrismaService,
    @Optional() private readonly gateway?: TelemetryGateway,
  ) {}

  /**
   * Ingests a planned Work Order from external ERP with dynamic routing,
   * required BOM materials, and pre-generated serialized units.
   */
  async ingestWorkOrder(dto: ErpWorkOrderInboundDto) {
    // 1. Verify product exists in catalog
    const product = await this.prisma.product.findUnique({
      where: { partNumber: dto.productPartNumber },
    });

    if (!product) {
      throw new NotFoundException(
        `Product with part number "${dto.productPartNumber}" not found in MES catalog`,
      );
    }

    // 2. Validate external reference uniqueness
    const existingRef = await this.prisma.productionOrder.findFirst({
      where: {
        OR: [
          { erpWorkOrderRef: dto.erpWorkOrderRef },
          { externalOrderRef: dto.erpWorkOrderRef },
        ],
      },
    });

    if (existingRef) {
      throw new BadRequestException(
        `Work order with ERP reference "${dto.erpWorkOrderRef}" already exists (Order: ${existingRef.orderNumber})`,
      );
    }

    // 3. Validate order number uniqueness
    const existingOrder = await this.prisma.productionOrder.findUnique({
      where: { orderNumber: dto.orderNumber },
    });

    if (existingOrder) {
      throw new BadRequestException(
        `Production order number "${dto.orderNumber}" already exists in MES`,
      );
    }

    // 4. Resolve BOM materials map
    const materialCodeToId = new Map<string, string>();
    if (dto.bomItems && dto.bomItems.length > 0) {
      const itemCodes = [...new Set(dto.bomItems.map((b) => b.itemCode))];
      const materials = await this.prisma.material.findMany({
        where: { code: { in: itemCodes } },
        select: { id: true, code: true },
      });

      for (const m of materials) {
        materialCodeToId.set(m.code, m.id);
      }
    }

    // Sort routing steps by sequence ascending
    const sortedSteps = [...dto.routingSteps].sort((a, b) => a.sequence - b.sequence);

    // 5. Execute transactional creation
    const createdOrder = await this.prisma.$transaction(async (tx) => {
      const order = await tx.productionOrder.create({
        data: {
          orderNumber: dto.orderNumber,
          erpWorkOrderRef: dto.erpWorkOrderRef,
          externalOrderRef: dto.erpWorkOrderRef,
          productId: product.id,
          targetQuantity: dto.targetQuantity,
          status: 'RELEASED', // Work orders pushed from ERP are immediately released to shop floor
          plannedStartTime: new Date(dto.plannedStartTime),
          dueDate: new Date(dto.dueDate),
          priority: dto.priority ?? 3,
          customerName: dto.customerName,
          salesOrderRef: dto.salesOrderRef,
          chassisModel: dto.chassisModel,
          bodyFamily: dto.bodyFamily,
          vinSerialPrefix: dto.vinSerialPrefix,
          schedulingNotes: dto.notes,
          externalSyncStatus: 'SYNCED_FROM_ERP',
          operationSteps: {
            create: sortedSteps.map((step, idx) => ({
              sequence: step.sequence,
              operationCode: step.operationCode,
              operationName: step.operationName,
              stationType: step.stationType,
              status: idx === 0 ? 'PENDING' : 'PENDING',
              standardCycleTimeSec: step.standardCycleTimeSec ?? 600,
              requiresInspection: step.requiresInspection ?? false,
              parametersPayload: step.parametersPayload,
              quantityIn: idx === 0 ? dto.targetQuantity : 0,
            })),
          },
        },
        include: {
          product: true,
          operationSteps: {
            orderBy: { sequence: 'asc' },
          },
        },
      });

      // Insert BOM requirements if supplied
      if (dto.bomItems && dto.bomItems.length > 0) {
        for (const item of dto.bomItems) {
          const materialId = materialCodeToId.get(item.itemCode);
          if (materialId) {
            await tx.orderRequiredMaterial.create({
              data: {
                productionOrderId: order.id,
                stepSequence: item.stepSequence,
                materialId,
                requiredQuantity: new Prisma.Decimal(item.requiredQuantity),
                uom: item.uom,
              },
            });
          }
        }
      }

      // Insert pre-generated Serialized Units from ERP if supplied
      if (dto.serializedUnits && dto.serializedUnits.length > 0) {
        const firstSeq = sortedSteps[0]?.sequence ?? 10;
        for (const unit of dto.serializedUnits) {
          await tx.serializedUnit.create({
            data: {
              productionOrderId: order.id,
              serialNumber: unit.serialNumber,
              chassisNumber: unit.chassisNumber,
              currentStepSeq: firstSeq,
              status: 'IN_FABRICATION',
            },
          });
        }
      }

      return order;
    });

    this.logger.log(
      `Successfully ingested ERP Work Order "${createdOrder.orderNumber}" (Ref: ${dto.erpWorkOrderRef}) with ${sortedSteps.length} routing steps and ${dto.serializedUnits?.length ?? 0} serialized units.`,
    );

    // Broadcast live event to shop floor displays
    if (this.gateway) {
      this.gateway.broadcastSchedulingEvent('scheduling:timeline_updated', {
        action: 'ERP_ORDER_RELEASED',
        orderId: createdOrder.id,
        orderNumber: createdOrder.orderNumber,
        customerName: createdOrder.customerName,
      });
    }

    return this.prisma.productionOrder.findUnique({
      where: { id: createdOrder.id },
      include: {
        product: true,
        operationSteps: { orderBy: { sequence: 'asc' } },
        serializedUnits: true,
        requiredMaterials: { include: { material: true } },
      },
    });
  }

  /**
   * Retrieves summary of active ERP-synced orders.
   */
  async getActiveErpOrders() {
    return this.prisma.productionOrder.findMany({
      where: {
        externalSyncStatus: 'SYNCED_FROM_ERP',
        status: { in: ['RELEASED', 'IN_PROGRESS'] },
      },
      include: {
        product: true,
        operationSteps: { orderBy: { sequence: 'asc' } },
        serializedUnits: true,
      },
      orderBy: { plannedStartTime: 'asc' },
    });
  }
}
