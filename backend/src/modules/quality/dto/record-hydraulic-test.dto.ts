import {
  IsNotEmpty,
  IsNumber,
  IsOptional,
  IsString,
  Min,
} from 'class-validator';

export class RecordHydraulicTestDto {
  @IsString()
  @IsNotEmpty()
  unitId!: string;

  @IsString()
  @IsNotEmpty()
  machineId!: string;

  @IsNumber()
  @Min(0)
  testPressureBar!: number; // e.g. 210.0 bar

  @IsNumber()
  @Min(1)
  holdingTimeSeconds!: number; // e.g. 180 seconds

  @IsNumber()
  @Min(0)
  pressureDropBar!: number; // e.g. 0.5 bar

  @IsOptional()
  @IsNumber()
  reliefValveCrackBar?: number; // e.g. 235.0 bar

  @IsOptional()
  @IsString()
  notes?: string;
}

export class RecordPdiInspectionDto {
  @IsString()
  @IsNotEmpty()
  unitId!: string;

  @IsString()
  @IsNotEmpty()
  disposition!: 'RELEASED' | 'REWORK' | 'SCRAP'; // PDI outcome

  @IsOptional()
  @IsString()
  notes?: string;
}
