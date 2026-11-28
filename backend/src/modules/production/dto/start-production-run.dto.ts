import { IsNotEmpty, IsOptional, IsString } from 'class-validator';

export class StartProductionRunDto {
  @IsString()
  @IsNotEmpty()
  productionOrderId!: string;

  @IsString()
  @IsNotEmpty()
  machineId!: string;

  @IsOptional()
  @IsString()
  moldId?: string;

  @IsOptional()
  @IsString()
  toolingId?: string;

  @IsOptional()
  @IsString()
  stepId?: string;

  @IsOptional()
  @IsString()
  serializedUnitId?: string;

  @IsOptional()
  @IsString()
  status?: string;
}
