import {
  Controller,
  Post,
  Get,
  Body,
  Param,
  Headers,
  UseGuards,
  HttpCode,
  HttpStatus,
  UnauthorizedException,
} from '@nestjs/common';
import { TelemetryIngestionService } from './telemetry.service.js';
import { TelemetryGateway } from './telemetry.gateway.js';
import { NormalizedMachineEventDto } from './dto/normalized-machine-event.dto.js';
import { JwtAuthGuard } from '../../common/guards/jwt-auth.guard.js';

@Controller('telemetry')
export class TelemetryController {
  constructor(
    private readonly telemetryService: TelemetryIngestionService,
    private readonly telemetryGateway: TelemetryGateway,
  ) {}

  @Post('internal/broadcast')
  @HttpCode(HttpStatus.OK)
  broadcastFromEdge(
    @Headers('x-internal-bridge-secret') secret: string | undefined,
    @Body() body: { event: NormalizedMachineEventDto; internalMachineId: string },
  ) {
    const expected = process.env.INTERNAL_BRIDGE_SECRET ?? 'mes-internal-bridge-secret';
    if (secret !== expected) {
      throw new UnauthorizedException('Invalid internal bridge secret');
    }
    this.telemetryGateway.broadcastTelemetry(body.event, body.internalMachineId);
    return { status: 'BROADCASTED' };
  }

  @Post('events')
  @HttpCode(HttpStatus.OK)
  @UseGuards(JwtAuthGuard)
  async ingestEvent(@Body() event: NormalizedMachineEventDto) {
    return this.telemetryService.ingestEvent(event);
  }

  @Post('events/batch')
  @HttpCode(HttpStatus.OK)
  @UseGuards(JwtAuthGuard)
  async ingestBatch(@Body() events: NormalizedMachineEventDto[]) {
    return this.telemetryService.ingestBatch(events);
  }

  @Get('machines/:identifier/latest')
  @UseGuards(JwtAuthGuard)
  async getMachineSnapshot(@Param('identifier') identifier: string) {
    return this.telemetryService.getMachineSnapshot(identifier);
  }
}
