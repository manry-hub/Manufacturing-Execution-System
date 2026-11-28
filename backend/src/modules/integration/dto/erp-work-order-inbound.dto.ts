import {
  IsString,
  IsNotEmpty,
  IsInt,
  Min,
  Max,
  IsOptional,
  IsDateString,
  IsArray,
  ValidateNested,
  IsBoolean,
  IsNumber,
} from 'class-validator';
import { Type } from 'class-transformer';

export class ErpRoutingStepDto {
  @IsInt()
  @Min(1)
  sequence!: number;

  @IsString()
  @IsNotEmpty()
  operationCode!: string; // e.g. "OP-SHEAR", "OP-BEND", "OP-HONE", "OP-WELD", "OP-PAINT", "OP-ASSY", "OP-TEST", "OP-PDI"

  @IsString()
  @IsNotEmpty()
  operationName!: string;

  @IsString()
  @IsNotEmpty()
  stationType!: string; // e.g. "SHEARING_CNC", "PRESS_BRAKE_BENDING", "VERTICAL_HONING", "WELDING_BAY", "CNC_PAINTING", "ASSEMBLY_BAY", "HYDRAULIC_TEST_BENCH", "PDI_STATION"

  @IsOptional()
  @IsInt()
  standardCycleTimeSec?: number;

  @IsOptional()
  @IsBoolean()
  requiresInspection?: boolean;

  @IsOptional()
  @IsString()
  parametersPayload?: string; // JSON configuration (e.g. cut length, bend angle, honing Ra, test pressure)
}

export class ErpBomItemDto {
  @IsString()
  @IsNotEmpty()
  itemCode!: string;

  @IsInt()
  @Min(1)
  stepSequence!: number;

  @IsNumber()
  @Min(0.001)
  requiredQuantity!: number;

  @IsString()
  @IsNotEmpty()
  uom!: string; // e.g. "SHEET", "METER", "SET", "KG", "PCS"
}

export class ErpSerializedUnitDto {
  @IsString()
  @IsNotEmpty()
  serialNumber!: string; // e.g. "HYD-DB-2026-0001", "CYL-TEL-2026-108"

  @IsOptional()
  @IsString()
  chassisNumber?: string; // e.g. "HINO-FM260-98213"
}

export class ErpWorkOrderInboundDto {
  @IsString()
  @IsNotEmpty()
  orderNumber!: string; // e.g. "WO-HYD-2026-0042"

  @IsString()
  @IsNotEmpty()
  erpWorkOrderRef!: string; // e.g. "ERP-WO-90812"

  @IsString()
  @IsNotEmpty()
  productPartNumber!: string; // e.g. "DUMP-BODY-U-TYPE-25M3"

  @IsOptional()
  @IsString()
  customerName?: string; // e.g. "PT United Tractors Tbk"

  @IsOptional()
  @IsString()
  salesOrderRef?: string;

  @IsOptional()
  @IsString()
  chassisModel?: string; // e.g. "HINO FM 260 JD"

  @IsOptional()
  @IsString()
  bodyFamily?: string; // e.g. "DUMP_U_TYPE", "DUMP_KOTAK_ADR", "TELESCOPIC_HOIST"

  @IsOptional()
  @IsString()
  vinSerialPrefix?: string;

  @IsInt()
  @Min(1)
  targetQuantity!: number;

  @IsDateString()
  plannedStartTime!: string;

  @IsDateString()
  dueDate!: string;

  @IsOptional()
  @IsInt()
  @Min(1)
  @Max(4)
  priority?: number;

  @IsOptional()
  @IsString()
  notes?: string;

  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => ErpRoutingStepDto)
  routingSteps!: ErpRoutingStepDto[];

  @IsOptional()
  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => ErpBomItemDto)
  bomItems?: ErpBomItemDto[];

  @IsOptional()
  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => ErpSerializedUnitDto)
  serializedUnits?: ErpSerializedUnitDto[];
}
