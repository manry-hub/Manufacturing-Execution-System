import { Injectable, Logger } from '@nestjs/common';
import { PrismaService } from '../../../database/prisma.service.js';
import { PpssWebhookService } from './ppss-webhook.service.js';

@Injectable()
export class ErpOutboundSyncService {
  private readonly logger = new Logger(ErpOutboundSyncService.name);

  constructor(
    private readonly prisma: PrismaService,
    private readonly webhookService: PpssWebhookService,
  ) {}

  /**
   * Notifies external ERP of an operation step completion on the shop floor.
   */
  async notifyStepCompleted(orderId: string, stepId: string) {
    const order = await this.prisma.productionOrder.findUnique({
      where: { id: orderId },
      include: {
        operationSteps: { where: { id: stepId } },
      },
    });

    if (!order || !order.operationSteps[0]) {
      this.logger.warn(`Cannot notify ERP: order "${orderId}" or step "${stepId}" not found`);
      return false;
    }

    const step = order.operationSteps[0];
    const payload = {
      event: 'mes.operation.step_completed',
      erpWorkOrderRef: order.erpWorkOrderRef,
      orderNumber: order.orderNumber,
      sequence: step.sequence,
      operationCode: step.operationCode,
      operationName: step.operationName,
      stationType: step.stationType,
      quantityPassed: step.quantityPassed,
      quantityScrapped: step.quantityScrapped,
      completedAt: step.completedAt ? step.completedAt.toISOString() : new Date().toISOString(),
    };

    this.logger.log(
      `Dispatching step completion confirmation to ERP for Order "${order.orderNumber}", Step "${step.operationCode}"`,
    );

    return this.webhookService.dispatchWebhook('operation.step_completed', payload);
  }

  /**
   * Notifies external ERP of final unit completion with Hydraulic Test Certificate and PDI release.
   */
  async notifyUnitCompleted(unitId: string) {
    const unit = await this.prisma.serializedUnit.findUnique({
      where: { id: unitId },
      include: {
        productionOrder: true,
        hydraulicTests: { orderBy: { testedAt: 'desc' }, take: 1 },
        components: true,
      },
    });

    if (!unit) {
      this.logger.warn(`Cannot notify ERP: Serialized unit "${unitId}" not found`);
      return false;
    }

    const latestTest = unit.hydraulicTests[0];
    const payload = {
      event: 'mes.unit.completed',
      erpWorkOrderRef: unit.productionOrder.erpWorkOrderRef,
      orderNumber: unit.productionOrder.orderNumber,
      serialNumber: unit.serialNumber,
      chassisNumber: unit.chassisNumber,
      status: unit.status,
      hydraulicTestCertificate: latestTest
        ? {
            testPressureBar: Number(latestTest.testPressureBar),
            holdingTimeSeconds: latestTest.holdingTimeSeconds,
            pressureDropBar: Number(latestTest.pressureDropBar),
            resultStatus: latestTest.resultStatus,
            testedAt: latestTest.testedAt.toISOString(),
          }
        : null,
      installedComponents: unit.components.map((c) => ({
        type: c.componentType,
        lotOrSerialNo: c.lotOrSerialNo,
        installedAt: c.installedAt.toISOString(),
      })),
      completedAt: new Date().toISOString(),
    };

    this.logger.log(
      `Dispatching unit PDI completion & hydraulic certificate to ERP for Serial "${unit.serialNumber}"`,
    );

    return this.webhookService.dispatchWebhook('unit.completed', payload);
  }
}
