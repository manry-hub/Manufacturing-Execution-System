import { PrismaClient, Prisma } from '@prisma/client';

export async function seedHydraxleFabrication(prisma: PrismaClient) {
  console.log('🏭 Seeding PT Hydraxle Perkasa Fabrication & Hydraulic Master Data...');

  // 1. Plant
  const plant = await prisma.plant.upsert({
    where: { code: 'PLANT-HYD-CIKUPA' },
    update: {},
    create: {
      code: 'PLANT-HYD-CIKUPA',
      name: 'PT Hydraxle Perkasa - Cikupa Plant',
      timezone: 'Asia/Jakarta',
    },
  });

  // 2. Production Areas
  const areaDefs = [
    { code: 'AREA-CUT-BEND', name: 'Fabrikasi Plat & Pembentukan Logam' },
    { code: 'AREA-MACH-HONE', name: 'Pemesinan Presisi & Vertical Honing Silinder' },
    { code: 'AREA-WELD', name: 'Perakitan Rangka & Pengelasan Bodi Karoseri' },
    { code: 'AREA-PAINT', name: 'Shot Blasting & CNC Spray Painting' },
    { code: 'AREA-ASSY-HYD', name: 'Pemasangan Hidraulik & Perakitan Chassis' },
    { code: 'AREA-TEST-BENCH', name: 'Bangku Uji Tekanan & Kebocoran Hidraulik' },
    { code: 'AREA-PDI', name: 'Pre-Delivery Inspection (PDI) & Quality Release' },
  ];

  const areaMap = new Map<string, string>();
  for (const def of areaDefs) {
    const area = await prisma.productionArea.upsert({
      where: {
        uq_area_plant_code: {
          plantId: plant.id,
          code: def.code,
        },
      },
      update: { name: def.name },
      create: {
        plantId: plant.id,
        code: def.code,
        name: def.name,
      },
    });
    areaMap.set(def.code, area.id);
  }

  // 3. Fabrication & Hydraulic Machinery with PLC Configurations
  const machineDefs = [
    {
      code: 'CUT-CNC-01',
      name: 'Messer CNC Plasma & Plate Shearing System',
      areaCode: 'AREA-CUT-BEND',
      stationType: 'SHEARING_CNC',
      plcIp: '192.168.10.11',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'PLC-SHEAR-01',
    },
    {
      code: 'BEND-BYSTRONIC-01',
      name: 'Bystronic Xpert 400T CNC Press Brake',
      areaCode: 'AREA-CUT-BEND',
      stationType: 'PRESS_BRAKE_BENDING',
      plcIp: '192.168.10.12',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'PLC-BEND-01',
    },
    {
      code: 'HONE-SUNNEN-01',
      name: 'Sunnen HTA Vertical Honing Machine',
      areaCode: 'AREA-MACH-HONE',
      stationType: 'VERTICAL_HONING',
      plcIp: '192.168.10.13',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'PLC-HONE-01',
    },
    {
      code: 'WELD-BAY-01',
      name: 'Heavy Duty MIG/MAG Karoseri Welding Bay 1',
      areaCode: 'AREA-WELD',
      stationType: 'WELDING_BAY',
      plcIp: '192.168.10.14',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'IOT-WELD-01',
    },
    {
      code: 'PAINT-BOOTH-01',
      name: 'Automated Down-Draft Spray & Bake Painting Booth',
      areaCode: 'AREA-PAINT',
      stationType: 'CNC_PAINTING',
      plcIp: '192.168.10.15',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'PLC-PAINT-01',
    },
    {
      code: 'ASSY-BAY-01',
      name: 'Chassis Mounting & Final Vehicle Assembly Bay',
      areaCode: 'AREA-ASSY-HYD',
      stationType: 'ASSEMBLY_BAY',
      plcIp: '192.168.10.16',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'IOT-ASSY-01',
    },
    {
      code: 'TB-350BAR-01',
      name: 'High-Pressure Hydraulic Cylinder Test Bench (350 Bar)',
      areaCode: 'AREA-TEST-BENCH',
      stationType: 'HYDRAULIC_TEST_BENCH',
      plcIp: '192.168.10.17',
      plcPort: 1883,
      plcProtocol: 'MQTT',
      plcDeviceId: 'PLC-TBENCH-01',
    },
    {
      code: 'PDI-BAY-01',
      name: 'Vehicle Pre-Delivery Inspection & Road Test Bay',
      areaCode: 'AREA-PDI',
      stationType: 'PDI_STATION',
      plcIp: null,
      plcPort: null,
      plcProtocol: 'REST_IOT',
      plcDeviceId: 'TERMINAL-PDI-01',
    },
  ];

  for (const m of machineDefs) {
    const areaId = areaMap.get(m.areaCode)!;
    await prisma.machine.upsert({
      where: { code: m.code },
      update: {
        stationType: m.stationType,
        plcIpAddress: m.plcIp,
        plcPort: m.plcPort,
        plcProtocol: m.plcProtocol,
        plcDeviceId: m.plcDeviceId,
      },
      create: {
        code: m.code,
        name: m.name,
        areaId,
        stationType: m.stationType,
        plcIpAddress: m.plcIp,
        plcPort: m.plcPort,
        plcProtocol: m.plcProtocol,
        plcDeviceId: m.plcDeviceId,
        isVirtual: false,
      },
    });

    // Ensure machine current state exists
    const mac = await prisma.machine.findUnique({ where: { code: m.code } });
    if (mac) {
      await prisma.machineCurrentState.upsert({
        where: { machineId: mac.id },
        update: {},
        create: {
          machineId: mac.id,
          normalizedStatus: 'IDLE',
          connectionStatus: 'ONLINE',
          lastEventTimestamp: new Date(),
        },
      });
    }
  }

  // 4. Fabrication Toolings & Fixtures
  const toolingDefs = [
    { code: 'DIE-V60-400T', name: 'Bystronic Bending V-Die Opening 60mm', type: 'BENDING_DIE' },
    { code: 'PUNCH-R5-400T', name: 'Bystronic Bending Top Punch Radius 5mm', type: 'BENDING_PUNCH' },
    { code: 'HONE-HEAD-180', name: 'Sunnen Multi-Stone Honing Mandrel 180mm', type: 'HONING_HEAD' },
    { code: 'JIG-DUMP-ADR', name: 'Welding Alignment Fixture Dump Body ADR 25m3', type: 'WELDING_FIXTURE' },
    { code: 'TEST-ADAPTER-G1', name: 'High-Pressure Test Coupler & Hose Adapter G 1"', type: 'TEST_FIXTURE' },
  ];

  for (const t of toolingDefs) {
    await prisma.tooling.upsert({
      where: { code: t.code },
      update: { name: t.name, toolingType: t.type },
      create: {
        code: t.code,
        name: t.name,
        toolingType: t.type,
        maxCycles: 50000,
        currentCycles: 120,
        status: 'AVAILABLE',
      },
    });
  }

  // 5. Products (Hydraxle Portfolio)
  const productDefs = [
    {
      partNumber: 'DUMP-BODY-U-TYPE-25M3',
      name: 'Dump Body U-Type 25m³ High Tensile Hardox',
      category: 'DUMP_BODY',
      cycleTime: 7200.0,
    },
    {
      partNumber: 'DUMP-BODY-ADR-KOTAK-28M3',
      name: 'Dump Body Kotak ADR Heavy Duty 28m³ Mining Spec',
      category: 'DUMP_BODY',
      cycleTime: 9000.0,
    },
    {
      partNumber: 'CYL-TELESCOPIC-5STAGE-180',
      name: 'Hydraxle Telescopic Hoist Multi-Stage Cylinder 180mm (210 Bar)',
      category: 'HYDRAULIC_HOIST',
      cycleTime: 3600.0,
    },
  ];

  for (const p of productDefs) {
    await prisma.product.upsert({
      where: { partNumber: p.partNumber },
      update: { name: p.name, category: p.category, standardCycleTime: new Prisma.Decimal(p.cycleTime) },
      create: {
        partNumber: p.partNumber,
        name: p.name,
        category: p.category,
        standardCycleTime: new Prisma.Decimal(p.cycleTime),
      },
    });
  }

  // 6. Materials (Plates, Tubes, Chrome Rods, Valves, Paint)
  const materialDefs = [
    { code: 'PLT-HARDOX-450-6MM', name: 'Pelat Baja Tahan Gesek Hardox 450 6mm x 2m x 6m', category: 'STEEL_PLATE' },
    { code: 'PIPE-SEAMLESS-ST52', name: 'Pipa Baja Seamless Honed DIN 2391 / ST52 (ID 180mm)', category: 'SEAMLESS_PIPE' },
    { code: 'ROD-CHROME-CK45', name: 'Piston Rod Hard Chrome Plated CK45 (Dia 150mm)', category: 'CYLINDER_COMPONENT' },
    { code: 'VALVE-PROP-HYD-210', name: 'Proportional Hoist Control Valve 210 Bar', category: 'HYDRAULIC_VALVE' },
    { code: 'PUMP-PISTON-80CC', name: 'Axial Piston Hydraulic Pump 80cc (ISO 4-Bolt)', category: 'HYDRAULIC_VALVE' },
    { code: 'SEAL-KIT-POLY-180', name: 'High-Pressure Hydraulic Seal Kit Polyurethane 180mm', category: 'CYLINDER_COMPONENT' },
    { code: 'PAINT-POLYURETHANE-TOP', name: 'Industrial Polyurethane Top Coat (Safety Yellow)', category: 'COATING_PAINT' },
  ];

  for (const mat of materialDefs) {
    await prisma.material.upsert({
      where: { code: mat.code },
      update: { name: mat.name, category: mat.category },
      create: {
        code: mat.code,
        name: mat.name,
        category: mat.category,
      },
    });
  }

  console.log('✓ Successfully seeded PT Hydraxle Perkasa master data.');
}
