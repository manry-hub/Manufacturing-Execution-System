import { Controller, Get, Param, Query, UseGuards } from '@nestjs/common';
import { ToolingsService } from './services/toolings.service.js';
import { JwtAuthGuard } from '../../common/guards/jwt-auth.guard.js';

@Controller('toolings')
@UseGuards(JwtAuthGuard)
export class ToolingsController {
  constructor(private readonly toolingsService: ToolingsService) {}

  @Get()
  async findAll(@Query('toolingType') toolingType?: string) {
    return this.toolingsService.findAll(toolingType);
  }

  @Get(':id')
  async findOne(@Param('id') id: string) {
    return this.toolingsService.findOne(id);
  }
}
