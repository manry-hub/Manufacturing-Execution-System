import {
  IsInt,
  IsISO8601,
  IsNotEmpty,
  IsOptional,
  IsString,
  Min,
  IsArray,
  ValidateNested,
  IsBoolean,
} from 'class-validator';
import { Type } from 'class-transformer';

export class CreateOperationStepDto {
  @IsInt()
  @Min(1)
  sequence!: number;

  @IsString()
  @IsNotEmpty()
  operationCode!: string;

  @IsString()
  @IsNotEmpty()
  operationName!: string;

  @IsString()
  @IsNotEmpty()
  stationType!: string;

  @IsOptional()
  @IsInt()
  standardCycleTimeSec?: number;

  @IsOptional()
  @IsBoolean()
  requiresInspection?: boolean;

  @IsOptional()
  @IsString()
  parametersPayload?: string;
}

export class CreateSerializedUnitDto {
  @IsString()
  @IsNotEmpty()
  serialNumber!: string;

  @IsOptional()
  @IsString()
  chassisNumber?: string;
}

export class CreateProductionOrderDto {
  @IsString()
  @IsNotEmpty()
  orderNumber!: string;

  @IsString()
  @IsNotEmpty()
  productId!: string;

  @IsInt()
  @Min(1)
  targetQuantity!: number;

  @IsISO8601()
  plannedStartTime!: string;

  @IsOptional()
  @IsString()
  customerName?: string;

  @IsOptional()
  @IsString()
  chassisModel?: string;

  @IsOptional()
  @IsString()
  bodyFamily?: string;

  @IsOptional()
  @IsString()
  vinSerialPrefix?: string;

  @IsOptional()
  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => CreateOperationStepDto)
  operationSteps?: CreateOperationStepDto[];

  @IsOptional()
  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => CreateSerializedUnitDto)
  serializedUnits?: CreateSerializedUnitDto[];
}
