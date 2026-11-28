# 040 — Transformasi Arsitektur MES untuk Fabrikasi Karoseri & Manufaktur Hidraulik PT Hydraxle Perkasa

Date: 2026-11-29

## Checklist

- [x] Evolusi skema Prisma database: menambahkan kapabilitas stasiun fabrikasi dan PLC pada Machine, Tooling opsional, SerializedUnit, UnitGenealogyComponent, HydraulicTestRecord, OrderRequiredMaterial.
- [x] Pembuatan DTO dan layanan integrasi ERP eksternal (`ErpInboundService` dan `ErpOutboundSyncService`) untuk Work Order dinamis, mBOM, dan unit berseri pre-generated.
- [x] Refaktor core `OrdersService` dan `RunsService` agar bebas dari keterikatan wajib cetakan plastik (`moldId`) dan mendukung pencatatan unit berseri.
- [x] Pembaruan model event telemetri dengan metrik fabrikasi (stroke cut, bend cycle, honing stroke, test pressure bar) dan protokol industri MQTT/REST.
- [x] Penambahan modul quality gate pengujian hidraulik 210 bar (`recordHydraulicTest`) dan inspeksi akhir PDI (`recordPdiInspection`).
- [x] Pembuatan skrip seed realistis `seed-hydraxle.ts` untuk fasilitas pabrik, mesin ber-PLC, dan portofolio produk Hydraxle.
- [x] Eksekusi unit test suite vitest komprehensif pada modul integration, production, dan quality dengan hasil lulus 100%.
- [x] Implementasi Master Data Tooling (`ToolingsService`, `ToolingsController`) dan kartu visualisasi kesehatan tooling keausan siklus pada modul Pemeliharaan (`MaintenanceView`).
- [x] Penambahan tab pengujian hidraulik ISO 10100 dan formulir audit PDI Homologasi Karoseri pada antarmuka Quality (`QualityView`).
- [x] Adaptasi Digital Traveler dan Sertifikat Kesesuaian (*Certificate of Conformance* / COC) otomatis untuk standar ISO 10100 & SRUT Kemenhub RI (`TravelerService`, `TravelerView`).
- [x] Penyesuaian antarmuka Penjadwalan Dispatch Gantt (`SchedulingView`) untuk operasi non-mold dan batas kuantitas pesanan diskrit (`CreateOrderModal`).

## Change Description

Mentransformasikan sistem MES secara menyeluruh dari asumsi tunggal *Plastic Injection Molding* menjadi platform eksekusi manufaktur diskrit logam dan perakitan hidraulik untuk PT Hydraxle Perkasa. Sistem kini memperlakukan ERP eksternal sebagai *System of Record* untuk Work Order dan mBOM, mendukung ingesti telemetri PLC via broker MQTT industri lokal (primer) dan REST (sekunder), melacak siklus hidup individual unit fisik berseri (*Dump Body* dan *Hydraulic Hoist*), memvalidasi sertifikat uji tahan tekanan hidraulik 210 bar secara otomatis, menyediakan manajemen tooling fabrikasi (punch, die, honing head, fixture), serta menyajikan pelacakan genealogi material dan sertifikat kelaikan jalan (SRUT Kemenhub RI / PP No. 55 Tahun 2012).

## Modified Files

- `backend/prisma/schema.prisma` — edit: evolusi skema Machine, Tooling, ProductionOrder, OrderOperationStep, SerializedUnit, UnitGenealogyComponent, HydraulicTestRecord, OrderRequiredMaterial.
- `backend/prisma/seed-hydraxle.ts` — add: skrip master data fasilitas Cikupa, mesin PLC, tooling fabrikasi, produk, dan material PT Hydraxle Perkasa.
- `backend/prisma/seed.ts` — edit: registrasi pemanggilan seedHydraxleFabrication dalam seed utama.
- `backend/src/modules/integration/dto/erp-work-order-inbound.dto.ts` — add: DTO Work Order inbound dari ERP eksternal dengan dynamic routing, mBOM, dan pre-generated serials.
- `backend/src/modules/integration/services/erp-inbound.service.ts` — add: layanan ingesti Work Order ERP dengan transaksi pembuatan order, langkah operasi, material, dan unit berseri.
- `backend/src/modules/integration/services/erp-outbound-sync.service.ts` — add: layanan sinkronisasi outbound konfirmasi pengerjaan dan sertifikat uji hidraulik ke ERP.
- `backend/src/modules/integration/services/erp-inbound.service.spec.ts` — add: unit test suite untuk ErpInboundService.
- `backend/src/modules/integration/integration.controller.ts` — edit: ekspos endpoint `/api/v1/integration/erp/work-orders`.
- `backend/src/modules/integration/integration.module.ts` — edit: registrasi providers dan exports ErpInboundService dan ErpOutboundSyncService.
- `backend/src/modules/master-data/services/toolings.service.ts` — add: layanan master data tooling fabrikasi (punch, die, honing head, fixture).
- `backend/src/modules/master-data/toolings.controller.ts` — add: REST endpoint `/toolings` untuk inventarisasi tooling diskrit.
- `backend/src/modules/master-data/master-data.module.ts` — edit: registrasi ToolingsController dan ToolingsService.
- `backend/src/modules/production/dto/create-production-order.dto.ts` — edit: dukungan atribut fabrikasi dan array dinamis operation steps dan serialized units.
- `backend/src/modules/production/dto/start-production-run.dto.ts` — edit: moldId dijadikan opsional, penambahan toolingId dan serializedUnitId.
- `backend/src/modules/production/services/orders.service.ts` — edit: penggantian hardcoded injection steps dengan langkah fabrikasi diskrit dan metode genealogi unit.
- `backend/src/modules/production/services/runs.service.ts` — edit: penghapusan validasi wajib moldId, penanganan run stasiun kerja fabrikasi.
- `backend/src/modules/production/production.controller.ts` — edit: penambahan endpoint `/orders/:id/units` dan `/units/:serialNumber/genealogy`.
- `backend/src/modules/telemetry/dto/normalized-machine-event.dto.ts` — edit: penambahan metrik fabrikasi (cutStrokes, bendCycles, honingStrokes, testPressureBar).
- `backend/src/modules/telemetry/telemetry.gateway.ts` — edit: penambahan event `quality:hydraulic_test_completed` pada broadcastQualityEvent.
- `backend/src/modules/quality/dto/record-hydraulic-test.dto.ts` — add: DTO pencatatan uji tekanan hidraulik dan inspeksi PDI.
- `backend/src/modules/quality/quality.service.ts` — edit: method recordHydraulicTest, recordPdiInspection, dan findAllHydraulicTests.
- `backend/src/modules/quality/quality.controller.ts` — edit: ekspos endpoint `/quality/hydraulic-test`, `/quality/hydraulic-tests`, dan `/quality/pdi-inspection`.
- `backend/src/modules/quality/quality.service.spec.ts` — edit: unit test suite untuk pengujian hidraulik dan PDI.
- `backend/src/modules/scheduling/dto/schedule-order.dto.ts` — edit: moldId dijadikan opsional untuk mendukung penjadwalan stasiun kerja fabrikasi diskrit.
- `backend/src/modules/scheduling/scheduling.service.ts` — edit: penanganan durasi order non-mold dan pencegahan false alarm tonnage mismatch.
- `backend/src/modules/simulator/simulator.service.ts` — edit: pendaftaran 8 mesin fabrikasi & hidraulik Hydraxle ke dalam armada simulasi (total 18 node).
- `backend/src/modules/simulator/simulator.service.spec.ts` — edit: penyesuaian ekspektasi jumlah mesin aktif pada suite simulator.
- `backend/src/modules/simulator/virtual-machine-node.ts` — edit: generasi telemetri fabrikasi nyata (uji hidraulik 210 bar, bend cycles, cut strokes, honing strokes).
- `backend/src/modules/iot-gateway/services/euromap77-mapper.service.ts` — edit: dukungan pemetaan metrik fabrikasi dan parsing topic MQTT multi-segment.
- `backend/src/modules/traveler/traveler.service.ts` — edit: adaptive Certificate of Conformance (COC) untuk ISO 10100 (Silinder Hidraulik) dan SRUT Kemenhub / AWS D1.1 (Karoseri Dump Body).
- `frontend/src/types/machine.ts` — edit: penambahan stationType, plcProtocol, plcDeviceId, dan metrik telemetri fabrikasi.
- `frontend/src/types/production.ts` — edit: penambahan tipe data SerializedUnit, UnitGenealogyComponent, dan HydraulicTestRecord.
- `frontend/src/types/quality.ts` — edit: penambahan tipe HydraulicTestRecordDto, RecordHydraulicTestInput, RecordPdiInspectionInput.
- `frontend/src/services/api.ts` — edit: API client getOrderSerializedUnits, getUnitGenealogy, getHydraulicTests, recordHydraulicTest, recordPdiInspection, getToolings.
- `frontend/src/components/machines/MachineCard.tsx` — edit: tampilan badge stationType fabrikasi cerdas pada kartu armada mesin.
- `frontend/src/components/machines/detail/FabricationTelemetryCard.tsx` — add: kartu telemetri fabrikasi adaptif (uji tekanan 210 bar ISO 10100, press brake 400T, plasma shear, vertical honing, MIG welding).
- `frontend/src/components/machines/detail/MachineDetailView.tsx` — edit: integrasi rendering adaptif telemetri fabrikasi vs injeksi plastik.
- `frontend/src/components/production/SerializedUnitsModal.tsx` — add: modal penelusuran digital unit berseri, nomor heat plat, sertifikasi uji hidraulik ISO 10100, dan as-built genealogy.
- `frontend/src/components/production/ProductionOrdersView.tsx` — edit: tombol integrasi 'Units' dan modal viewer pada tabel production orders.
- `frontend/src/components/production/RecordScrapModal.tsx` — edit: kode cacat diskrit (karoseri, pengelasan AWS D1.1, bending, honing, kebocoran seal silinder).
- `frontend/src/components/production/CreateOrderModal.tsx` — edit: penyesuaian kuantitas batch diskrit (min=1, default=10).
- `frontend/src/components/quality/QualityView.tsx` — edit: sub-domain tabs (Dimensional QA, ISO 10100 Hydraulic Proof Testing, Karoseri PDI Homologasi).
- `frontend/src/components/scheduling/SchedulingView.tsx` — edit: penjadwalan non-mold dan bypass validasi tonase injeksi pada mesin diskrit.
- `frontend/src/components/maintenance/MaintenanceView.tsx` — edit: visualisasi scorecards keausan Tooling Fabrikasi (siklus pakai vs batas maksimal).
- `frontend/src/components/materials/MaterialsView.tsx` — edit: terminologi stok bahan baku pelat baja, pipa silinder, dan seal kit.
- `frontend/src/components/traveler/TravelerView.tsx` — edit: rebranding dinamis PT Hydraxle Perkasa, nomor heat plat EN 10204 3.1, dan Plant ID HYDRAXLE-CIKUPA-01.
- `.agent-knowledge/dynamic/workflows/016-hydraxle-fabrication-and-hydraulic-mes-transformation.md` — add: dokumen workflow pelaksanaan proyek.

## Review

- Result: Arsitektur MES berhasil ditransformasikan secara utuh untuk kebutuhan fabrikasi karoseri dan silinder hidraulik PT Hydraxle Perkasa, dilengkapi dengan adaptasi kualitas (ISO 10100), digital traveler/COC homologasi (SRUT Kemenhub), pemantauan kesehatan tooling fabrikasi, telemetri IoT adaptif, dan simulasi diskrit.
- Verification: Skema Prisma valid (`pnpm prisma validate`), Prisma Client ter-generate bersih, monorepo build lulus 100% (`pnpm -r build`), dan seluruh 36 unit test suite vitest lulus tanpa error (211/211 passed).
- Follow-up: Hubungkan simulator MQTT lokal pada pengujian end-to-end lapangan.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Ingesti Work Order ERP 8 langkah fabrikasi lengkap dengan BOM & serialized units | Pass |
| 2 | Penolakan Work Order jika nomor order duplikat atau produk tidak terdaftar | Pass |
| 3 | Pembuatan Production Run fabrikasi tanpa cetakan (non-mold) pada stasiun Bending & Honing | Pass |
| 4 | Validasi otomatis uji hidraulik 210 bar (Pass saat tekanan >= 200 bar, waktu tahan >= 180s, drop <= 2 bar) | Pass |
| 5 | Pemblokiran rilis PDI jika unit belum lulus uji tekanan hidraulik | Pass |
| 6 | Penelusuran silsilah genealogi unit berseri (*As-Built Traveler*) via API & UI Modal | Pass |
| 7 | Fullstack Monorepo compilation check (`pnpm -r build`) | Pass |
| 8 | SQL Server Schema Sync (`prisma db push`) & PT Hydraxle Perkasa DB Seeding | Pass |
| 9 | Runtime verification of `station_type`, `tooling_id`, and `erp_work_order_ref` columns | Pass |
| 10 | Master data Tooling REST API (`GET /toolings`) & Maintenance Tooling health scorecard | Pass |
| 11 | Quality Control UI Hydraulic Test Bench ISO 10100 modal & log table integration | Pass |
| 12 | Adaptive Electronic Traveler & Certificate of Conformance (ISO 10100 & SRUT Kemenhub) | Pass |
