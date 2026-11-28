import { Injectable, NotFoundException } from '@nestjs/common';
import { PrismaService } from '../../../database/prisma.service.js';

@Injectable()
export class ToolingsService {
  constructor(private readonly prisma: PrismaService) {}

  async findAll(toolingType?: string) {
    return this.prisma.tooling.findMany({
      where: toolingType ? { toolingType } : undefined,
      orderBy: { code: 'asc' },
    });
  }

  async findOne(id: string) {
    const tooling = await this.prisma.tooling.findUnique({
      where: { id },
    });

    if (!tooling) {
      throw new NotFoundException(`Tooling with ID "${id}" not found`);
    }

    return tooling;
  }
}
