import { Injectable, NotFoundException, BadRequestException } from '@nestjs/common';
import { PrismaService } from '../../../database/prisma.service.js';
import { CreateProductionOrderDto } from '../dto/create-production-order.dto.js';

@Injectable()
export class OrdersService {
  constructor(private readonly prisma: PrismaService) {}

  async create(dto: CreateProductionOrderDto) {
    // Verify product exists
    const product = await this.prisma.product.findUnique({
      where: { id: dto.productId },
    });

    if (!product) {
      throw new NotFoundException(`Product with ID "${dto.productId}" not found`);
    }

    // Check unique orderNumber
    const existing = await this.prisma.productionOrder.findUnique({
      where: { orderNumber: dto.orderNumber },
    });

    if (existing) {
      throw new BadRequestException(`Order number "${dto.orderNumber}" already exists`);
    }

    const stepsData =
      dto.operationSteps && dto.operationSteps.length > 0
        ? dto.operationSteps.map((s, idx) => ({
            sequence: s.sequence,
            operationCode: s.operationCode,
            operationName: s.operationName,
            stationType: s.stationType,
            status: 'PENDING',
            quantityIn: idx === 0 ? dto.targetQuantity : 0,
            standardCycleTimeSec: s.standardCycleTimeSec ?? 1800,
            requiresInspection: s.requiresInspection ?? false,
            parametersPayload: s.parametersPayload,
          }))
        : [
            {
              sequence: 10,
              operationCode: 'OP-SHEAR',
              operationName: 'Plate Cutting & Shearing',
              stationType: 'SHEARING_CNC',
              status: 'PENDING',
              quantityIn: dto.targetQuantity,
              standardCycleTimeSec: 1800,
            },
            {
              sequence: 20,
              operationCode: 'OP-BEND',
              operationName: 'Press Brake Bending',
              stationType: 'PRESS_BRAKE_BENDING',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 3600,
            },
            {
              sequence: 30,
              operationCode: 'OP-HONE',
              operationName: 'Vertical Honing',
              stationType: 'VERTICAL_HONING',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 2400,
            },
            {
              sequence: 40,
              operationCode: 'OP-WELD',
              operationName: 'Body Fit-Up & Welding',
              stationType: 'WELDING_BAY',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 7200,
            },
            {
              sequence: 50,
              operationCode: 'OP-PAINT',
              operationName: 'Shot Blast & CNC Painting',
              stationType: 'CNC_PAINTING',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 5400,
            },
            {
              sequence: 60,
              operationCode: 'OP-ASSY',
              operationName: 'Chassis Mounting & Assembly',
              stationType: 'ASSEMBLY_BAY',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 7200,
            },
            {
              sequence: 70,
              operationCode: 'OP-TEST',
              operationName: 'Hydraulic Test Bench',
              stationType: 'HYDRAULIC_TEST_BENCH',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 1800,
              requiresInspection: true,
            },
            {
              sequence: 80,
              operationCode: 'OP-PDI',
              operationName: 'Final Inspection & PDI',
              stationType: 'PDI_STATION',
              status: 'PENDING',
              quantityIn: 0,
              standardCycleTimeSec: 1200,
              requiresInspection: true,
            },
          ];

    return this.prisma.productionOrder.create({
      data: {
        orderNumber: dto.orderNumber,
        productId: dto.productId,
        targetQuantity: dto.targetQuantity,
        status: 'DRAFT',
        plannedStartTime: new Date(dto.plannedStartTime),
        customerName: dto.customerName,
        chassisModel: dto.chassisModel,
        bodyFamily: dto.bodyFamily,
        vinSerialPrefix: dto.vinSerialPrefix,
        operationSteps: {
          create: stepsData,
        },
        serializedUnits:
          dto.serializedUnits && dto.serializedUnits.length > 0
            ? {
                create: dto.serializedUnits.map((u) => ({
                  serialNumber: u.serialNumber,
                  chassisNumber: u.chassisNumber,
                  currentStepSeq: stepsData[0].sequence,
                  status: 'IN_FABRICATION',
                })),
              }
            : undefined,
      },
      include: {
        product: true,
        operationSteps: {
          orderBy: { sequence: 'asc' },
        },
        serializedUnits: true,
      },
    });
  }

  async findAll(params?: { status?: string; productId?: string }) {
    return this.prisma.productionOrder.findMany({
      where: {
        status: params?.status,
        productId: params?.productId,
      },
      include: {
        product: true,
        operationSteps: {
          orderBy: { sequence: 'asc' },
        },
        runs: {
          include: {
            machine: { select: { id: true, code: true, name: true } },
            mold: { select: { id: true, code: true, name: true, cavityCount: true } },
          },
        },
      },
      orderBy: { plannedStartTime: 'desc' },
    });
  }

  async findOne(id: string) {
    const order = await this.prisma.productionOrder.findUnique({
      where: { id },
      include: {
        product: {
          include: {
            compatibilities: {
              include: { mold: true },
            },
          },
        },
        runs: {
          include: {
            machine: true,
            mold: true,
          },
        },
        operationSteps: {
          orderBy: { sequence: 'asc' },
        },
      },
    });

    if (!order) {
      throw new NotFoundException(`Production order with ID "${id}" not found`);
    }

    return order;
  }

  async findOrderSteps(orderId: string) {
    const order = await this.prisma.productionOrder.findUnique({
      where: { id: orderId },
      include: {
        operationSteps: {
          orderBy: { sequence: 'asc' },
        },
      },
    });

    if (!order) {
      throw new NotFoundException(`Production order with ID "${orderId}" not found`);
    }

    return order.operationSteps;
  }

  async updateStepProgress(
    orderId: string,
    stepId: string,
    data: {
      status?: string;
      quantityIn?: number;
      quantityPassed?: number;
      quantityScrapped?: number;
    },
  ) {
    const step = await this.prisma.orderOperationStep.findFirst({
      where: {
        id: stepId,
        productionOrderId: orderId,
      },
    });

    if (!step) {
      throw new NotFoundException(`Operation step "${stepId}" not found for order "${orderId}"`);
    }

    const isStarting = data.status === 'IN_PROGRESS' && step.status === 'PENDING';
    const isCompleting = data.status === 'COMPLETED' && step.status !== 'COMPLETED';

    return this.prisma.orderOperationStep.update({
      where: { id: stepId },
      data: {
        status: data.status ?? step.status,
        quantityIn: data.quantityIn !== undefined ? data.quantityIn : step.quantityIn,
        quantityPassed: data.quantityPassed !== undefined ? data.quantityPassed : step.quantityPassed,
        quantityScrapped: data.quantityScrapped !== undefined ? data.quantityScrapped : step.quantityScrapped,
        startedAt: isStarting ? new Date() : step.startedAt,
        completedAt: isCompleting ? new Date() : step.completedAt,
      },
    });
  }

  async release(id: string) {
    const order = await this.findOne(id);

    if (order.status !== 'DRAFT') {
      throw new BadRequestException(`Cannot release order in "${order.status}" status`);
    }

    return this.prisma.productionOrder.update({
      where: { id },
      data: { status: 'RELEASED' },
      include: { product: true },
    });
  }

  async cancel(id: string) {
    const order = await this.findOne(id);

    if (order.status === 'COMPLETED') {
      throw new BadRequestException('Cannot cancel an already completed order');
    }

    return this.prisma.productionOrder.update({
      where: { id },
      data: { status: 'CANCELLED' },
    });
  }

  async findSerializedUnits(orderId: string) {
    const order = await this.prisma.productionOrder.findUnique({
      where: { id: orderId },
      include: {
        serializedUnits: {
          include: {
            components: true,
            hydraulicTests: { orderBy: { testedAt: 'desc' } },
          },
        },
      },
    });

    if (!order) {
      throw new NotFoundException(`Production order "${orderId}" not found`);
    }

    return order.serializedUnits;
  }

  async getUnitGenealogy(serialNumber: string) {
    const unit = await this.prisma.serializedUnit.findUnique({
      where: { serialNumber },
      include: {
        productionOrder: {
          include: { product: true },
        },
        components: { orderBy: { installedAt: 'asc' } },
        hydraulicTests: { orderBy: { testedAt: 'desc' } },
        qualityChecks: { include: { inspector: { select: { id: true, name: true, username: true } } } },
      },
    });

    if (!unit) {
      throw new NotFoundException(`Serialized unit "${serialNumber}" not found`);
    }

    return unit;
  }
}
