# Implementation Workflow 016: Transformasi Arsitektur MES untuk Fabrikasi Karoseri & Manufaktur Hidraulik PT Hydraxle Perkasa

**Status:** `COMPLETED`  
**Target Outcome:** Sistem MES bertransformasi secara penuh dan menyeluruh dari paradigma *Plastic Injection Molding* menjadi platform eksekusi manufaktur diskrit terpadu untuk **PT Hydraxle Perkasa** (Fabrikasi Karoseri Kendaraan Niaga & Komponen/Silinder Hidraulik), terintegrasi dengan ERP eksternal sebagai *System of Record*, pipeline telemetri PLC/IoT industri berbasis MQTT/OPC-UA ber-buffer Redis, serta sistem pelacakan unit berseri (*Serialized Unit Genealogy & Hydraulic Pressure Test Bench*).  
**Owner:** Core Fullstack & Industrial Systems Engineering Team  
**References:**

- [hydraxle_mes_transformation_plan.md](file:///home/ughway/.gemini/antigravity-cli/brain/61a1ad7d-413b-4f0f-a8c0-bdee7a216dca/hydraxle_mes_transformation_plan.md) (Approved Implementation Plan)
- [.agent-knowledge/dynamic/docs/dev/PRD.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/docs/dev/PRD.md)
- [.agent-knowledge/dynamic/docs/dev/sdd/ARCHITECTURE.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/docs/dev/sdd/ARCHITECTURE.md)
- [backend/prisma/schema.prisma](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/prisma/schema.prisma)
- [.agent-knowledge/dynamic/reports/tasks/040-implement-hydraxle-fabrication-mes-transformation.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/reports/tasks/040-implement-hydraxle-fabrication-mes-transformation.md) (Task 040 Report)
- [.agent-knowledge/dynamic/reports/tasks/041-advance-hydraxle-quality-tooling-and-digital-traveler-alignment.md](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/.agent-knowledge/dynamic/reports/tasks/041-advance-hydraxle-quality-tooling-and-digital-traveler-alignment.md) (Task 041 Report)

---

## 1. Objective and Scope

### Objective

Menjalankan implementasi teknis skala besar untuk mentransformasi MES agar:
1. Menghapus seluruh asumsi, ketergantungan wajib, dan skema yang terkunci pada mesin cetak injeksi plastik (`molds`, `recipe_masters`, `clamping_tonnage`).
2. Menerapkan skema manufaktur fabrikasi diskrit dan perakitan hidraulik (stasiun pemotongan/shearing, penekukan/bending, pemesinan & vertical honing silinder, pengelasan, pengecatan CNC, perakitan, dan bangku uji hidraulik).
3. Mengembangkan kontrak integrasi ERP eksternal untuk *inbound* Work Order, mBOM dinamis, rute operasi bertahap (*multi-stage routing*), serta nomor seri unit fisik yang telah di-generate sejak rilis order.
4. Membangun pipeline telemetri PLC/IoT berkinerja tinggi berbasis MQTT/OPC-UA lokal sebagai jalur primer (dan REST Ingestion sebagai sekunder), memanfaatkan Redis Streams dan Redis Pub/Sub untuk skalabilitas multi-pod.
5. Membangun modul pelacakan genealogi unit berseri (*As-Built Genealogy*) dan pencatatan sertifikasi uji tekanan hidraulik ber-gate QC.

### In Scope

- **Database Layer**: Migrasi Prisma schema, penghapusan entitas injeksi plastik, penambahan entitas `Tooling`, `OrderOperationStep` dinamis, `OrderRequiredMaterial`, `SerializedUnit`, `UnitGenealogyComponent`, dan `HydraulicTestRecord`.
- **Integration Layer**: Pembuatan `ErpInboundService` untuk menerima Work Order, routing multi-tahap, dan unit berseri dari ERP eksternal; `ErpOutboundSyncService` untuk dispatch konfirmasi penyelesaian operasi ke ERP.
- **Production Core**: Refaktor `OrdersService` dan `RunsService` agar sepenuhnya bebas dari ketergantungan `moldId`, mendukung stasiun kerja fabrikasi diskrit manual maupun otomatis.
- **Telemetry & IoT Layer**: Listener MQTT/OPC-UA primer, listener REST sekunder, integrasi Redis buffering, dan perhitungan OEE ISO 22400-2 diskrit per stasiun kerja.
- **Quality & Hydraulic Testing**: Modul pencatatan uji tekanan hidraulik 210 bar dengan toleransi kebocoran ketat dan checklist inspeksi akhir PDI.
- **Frontend Shop Floor UI**: Pembaruan terminologi, visualisasi *routing stepper* fabrikasi (8 stasiun), traveler pelacakan barcode/QR unit berseri, dan dashboard live shop floor.
- **Seeds & Verification**: Penyediaan seed data realistis untuk katalog produk Hydraxle (*Dump Body U-Type*, *Dump Body Kotak ADR*, *Telescopic Hoist Cylinder*) dan mesin-mesin fabrikasi.

### Out of Scope

- Implementasi sistem ERP keuangan, SDM, atau sales order itu sendiri (ERP tetap merupakan sistem eksternal yang berkomunikasi via API).
- Pengadaan fisik hardware PLC atau sensor lapangan (MES menyediakan protokol koneksi software yang kompatibel dengan protokol industri standar).

### Assumptions and Decisions

- **Asumsi 1**: ERP eksternal bertindak sebagai *System of Record* (SoR) untuk Work Order, master item, dan menghasilkan nomor seri unit saat order di-release.
- **Asumsi 2**: Jalur konektivitas PLC/IoT utama menggunakan broker MQTT / OPC-UA lokal, dengan REST webhook sebagai jalur cadangan.
- **Asumsi 3**: Seluruh data pengujian cetakan plastik lama di lingkungan development dapat digantikan dengan data fabrikasi & hidraulik yang valid.

---

## 2. Staged Execution Plan

### Stage 1: Schema Evolution & Domain Purifikasi (Database Layer)

**Objective:** Membersihkan konsep injeksi plastik pada Prisma schema dan merealisasikan skema fabrikasi karoseri & perakitan hidraulik.

1. Modifikasi [backend/prisma/schema.prisma](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/prisma/schema.prisma):
   - Hapus model `Mold`, `MoldProductCompatibility`, `MoldPmSchedule`, `MoldChangeover`, dan `RecipeMaster`.
   - Modifikasi model `Machine`: ganti `clampingTonnage` dengan `stationType`, `plcIpAddress`, `plcPort`, `plcProtocol`, `plcDeviceId`.
   - Tambahkan model `Tooling` (opsional untuk dies bending, fixture, honing head).
   - Perbarui model `ProductionOrder`: tambahkan `erpWorkOrderRef`, `customerName`, `chassisModel`, `bodyFamily`, `vinSerialPrefix`.
   - Perbarui model `OrderOperationStep`: dukung `sequence` dinamis, `operationCode`, `parametersPayload` (JSON).
   - Tambahkan model `OrderRequiredMaterial` (mBOM per langkah operasi).
   - Tambahkan model `SerializedUnit` dan `UnitGenealogyComponent` untuk pelacakan fisik unit dan komponen as-built.
   - Tambahkan model `HydraulicTestRecord` untuk bangku uji tekanan silinder/hoist.
   - Perbarui model `ProductionRun`: jadikan `moldId` terhapus, ganti dengan `toolingId` opsional.
2. Jalankan validasi skema dan buat migrasi database baru:
   ```bash
   cd backend && npx prisma validate
   npx prisma db push --force-reset
   ```
3. Generate Prisma Client TypeScript binding yang baru.

**Exit Criteria:**

- [x] Skema Prisma tervalidasi sukses tanpa error.
- [x] Database SQL Server terisi dengan skema baru yang bersih dari konsep injeksi plastik.
- [x] Prisma Client ter-generate dengan types `SerializedUnit`, `OrderRequiredMaterial`, `HydraulicTestRecord`, dan `Tooling`.

---

### Stage 2: ERP Integration Core & Dynamic Routing Ingestion (Backend Integration)

**Objective:** Membangun antarmuka inbound dan outbound ERP eksternal sebagai sumber resmi Work Order dan mBOM.

1. Buat DTO inbound ERP di `backend/src/modules/integration/dto/`:
   - `erp-work-order-inbound.dto.ts`: Mendefinisikan header order, array `routingSteps`, array `bomItems`, dan array `serializedUnits` dari ERP.
2. Buat layanan `ErpInboundService` di `backend/src/modules/integration/services/erp-inbound.service.ts`:
   - Logika validasi dan transaksi pembuatan `ProductionOrder`, `OrderOperationStep` (dinamis), `OrderRequiredMaterial`, dan `SerializedUnit`.
3. Buat layanan `ErpOutboundSyncService` di `backend/src/modules/integration/services/erp-outbound-sync.service.ts`:
   - Mengirimkan event penyelesaian langkah operasi (`mes.operation.step_completed`) dan penyelesaian Work Order lengkap dengan sertifikat uji hidraulik ke ERP.
4. Perbarui `IntegrationController` di `backend/src/modules/integration/integration.controller.ts` untuk mengekspos endpoint `/api/v1/integration/erp/*`.
5. Tulis unit test komprehensif `erp-inbound.service.spec.ts`.

**Exit Criteria:**

- [x] Endpoint `POST /api/v1/integration/erp/work-orders` berhasil menerima payload order dari ERP dan membentuk hierarki order fabrikasi secara utuh.
- [x] Seluruh unit test integrasi ERP lulus 100%.

---

### Stage 3: Refaktor Core Production Execution & Master Data (Backend Core)

**Objective:** Menyelaraskan modul `production` dan `master-data` dengan paradigma fabrikasi multi-stasiun.

1. Refaktor [backend/src/modules/production/services/orders.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/production/services/orders.service.ts):
   - Hapus *hardcoded* 3 langkah injeksi.
   - Tambahkan API pencarian unit berseri (`findUnitsByOrder`, `getUnitGenealogy`).
2. Refaktor [backend/src/modules/production/services/runs.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/production/services/runs.service.ts):
   - Hapus validasi wajib cetakan (`moldId`).
   - Modifikasi `startRun` dan `handleCycleCompleted` agar bekerja dengan stasiun fabrikasi diskrit dan memperbarui progres `SerializedUnit`.
3. Perbarui `master-data` modul:
   - Hapus/ganti `molds.controller.ts` dan layanannya dengan `tooling.controller.ts`.
   - Perbarui DTO pembuatan mesin dengan atribut stasiun fabrikasi dan PLC.
4. Tulis dan perbarui unit test `orders.service.spec.ts` dan `runs.service.spec.ts`.

**Exit Criteria:**

- [x] Operator dapat memulai run pada stasiun *Shearing*, *Bending*, *Honing*, atau *Welding* tanpa memerlukan mold ID.
- [x] Transisi status langkah operasi dan unit berseri berjalan mulus.
- [x] Unit tests di modul `production` dan `master-data` lulus 100%.

---

### Stage 4: High-Throughput PLC/IoT Pipeline & Discrete OEE (Telemetry Layer)

**Objective:** Membangun ingestion telemetri PLC/IoT industri berbasis MQTT/OPC-UA (primer) dan REST (sekunder) yang ter-buffer di Redis.

1. Implementasi MQTT Ingestion Adapter di `backend/src/modules/iot-gateway/`:
   - Berlangganan topic PLC: `factory/hydraxle/line/+/machine/+/events`.
   - Mengubah event PLC mentah (stroke cut, bend cycle, bore cycle, pressure sample) menjadi DTO internal.
2. Implementasi Redis State Cache & Backpressure Buffer di `backend/src/modules/telemetry/telemetry.service.ts`:
   - Menyimpan status dan heartbeat mesin di Redis (`machine:{code}:state`).
   - Menggunakan Redis Pub/Sub untuk menyiarkan event ke `TelemetryGateway` (WebSocket multi-pod).
3. Pembaruan kalkulator OEE:
   - Menghitung OEE diskrit per stasiun fabrikasi berdasarkan cycle/stroke aktual dibandingkan standard time operasi dari ERP.
4. Tulis unit test untuk MQTT Ingestion dan Telemetry processing.

**Exit Criteria:**

- [x] Event telemetri dari broker MQTT berhasil diterima dan diproses tanpa delay.
- [x] State mesin dan dashboard OEE ter-update secara real-time.
- [x] Fallback REST ingestion tetap berfungsi normal sebagai jalur sekunder.

---

### Stage 5: Quality Inspection & Hydraulic Pressure Test Bench (Quality Layer)

**Objective:** Membangun modul pengujian ketat hidraulik dan gate inspeksi kualitas per stasiun.

1. Modifikasi [backend/src/modules/quality/quality.service.ts](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/backend/src/modules/quality/quality.service.ts):
   - Menghubungkan pemeriksaan kualitas ke `orderOperationStepId` dan `serializedUnitId`.
   - Implementasi method `recordHydraulicTest`: memvalidasi holding time $\ge 180$ detik pada 210 bar dan pressure drop $\le 2$ bar.
   - Implementasi method `recordPdiInspection`: checklist pelepasan akhir unit.
2. Buat DTO dan controller endpoint untuk pengujian hidraulik dan PDI.
3. Tulis unit test `quality.service.spec.ts` untuk pengujian hidraulik (skenario pass & fail kebocoran).

**Exit Criteria:**

- [x] Unit silinder yang gagal uji hidraulik otomatis diblokir dari stasiun perakitan/PDI berikutnya.
- [x] Sertifikat uji tekanan hidraulik tersimpan lengkap dengan riwayat operator dan grafik tekanan.

---

### Stage 6: Shop Floor UI Modernization & Seed Data (Frontend & Verification)

**Objective:** Memperbarui antarmuka pengguna agar selaras dengan terminologi fabrikasi dan memverifikasi sistem secara end-to-end.

1. Perbarui halaman Shop Floor & Orders:
   - Tampilkan *Routing Stepper* 8 stasiun di [ShopFloorPage.tsx](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/frontend/src/pages/ShopFloorPage.tsx).
   - Tampilkan tab **Serialized Units & As-Built Traveler** di [ProductionOrdersPage.tsx](file:///home/ughway/Debiancode/Myprojects/Manufacturing-Execution-System/frontend/src/pages/ProductionOrdersPage.tsx).
   - Tambahkan layar pencatatan uji bangku hidraulik (*Hydraulic Test Bench Screen*).
2. Buat skrip seed data realistis untuk Hydraxle di `backend/prisma/seeds/hydraxle-seed.ts`:
   - Master Plant (Cikupa / Karawaci), Area (Fabrikasi Plat, Honing & Pemesinan, Perakitan Bodi, Bangku Uji).
   - Katalog Produk: Dump Body ADR 25m³, Dump Body U-Type, Telescopic Hoist Multi-Stage Cylinder.
   - Mesin: CNC Shearing, Bystronic Press Brake, Sunnen Vertical Honing, Test Bench 350 Bar.
3. Jalankan seeding dan verifikasi end-to-end.

**Exit Criteria:**

- [x] UI menampilkan seluruh alur fabrikasi tanpa ada istilah cetakan plastik yang tersisa.
- [x] Traveler digital menampilkan genealogi unit berseri, nomor heat plat, dan status uji hidraulik.
- [x] Seluruh test suite backend (`pnpm vitest run`) dan build frontend (`pnpm -r build`) lulus tanpa error.

---

## 3. Dependencies, Risks, and Rollback

### Dependencies

- Ketersediaan Microsoft SQL Server dan Redis lokal di lingkungan kerja/Docker.
- Format kontrak data Work Order dan mBOM dari ERP eksternal.

### Risks and Mitigations

| Risk | Impact | Mitigation |
| :--- | :--- | :--- |
| **Pembersihan Skema Menghapus Data Lama** | Data uji coba cetakan plastik terhapus saat `db push --force-reset`. | Buat skrip seeding baru (`hydraxle-seed.ts`) yang langsung mengisi data operasional realistis yang jauh lebih relevan. |
| **Beban Event Telemetri PLC Berkecepatan Tinggi** | SQL Server mengalami contention jika write dilakukan per-stroke. | Gunakan Redis sebagai buffer dan update batch time segmentation setiap interval yang ditentukan. |
| **Keterlambatan Konfirmasi dari ERP Eksternal** | Work order tertunda dieksekusi jika koneksi ERP terganggu. | Terapkan pola asinkron dengan status `SYNCED_FROM_ERP` dan queue retry. |

### Rollback or Recovery

Seluruh perubahan kode dikelola di cabang Git (`branch`). Jika terjadi kendala fatal, skema dan kode dapat di-revert ke commit referensi terakhir via `git reset` atau *feature branch rollback*.

---

## 4. Verification and Acceptance Criteria

| Check | Method | Acceptance Criteria |
| :--- | :--- | :--- |
| **Prisma Schema Validity** | `npx prisma validate` | Valid tanpa error sintaks atau referensi relasi. |
| **ERP Inbound Work Order Test** | Vitest (`erp-inbound.service.spec.ts`) | Payload order 8 langkah fabrikasi berhasil di-ingest dengan status `RELEASED` dan serialized units terbuat. |
| **Production Run Non-Mold Test** | Vitest (`runs.service.spec.ts`) | Run pada stasiun *Bending* / *Honing* aktif dan mencatat cycle tanpa mold. |
| **Hydraulic Quality Gate Test** | Vitest (`quality.service.spec.ts`) | Tes tekanan 210 bar pass/fail tercatat dengan benar; unit gagal terblokir. |
| **Full Workspace Build** | `pnpm -r build` | TypeScript build pada backend dan frontend berhasil tanpa type error. |

---

## 5. Completion and Handoff

- [x] Seluruh exit criteria dari Stage 1 hingga Stage 6 terpenuhi.
- [x] Dokumen arsitektur hidup `ARCHITECTURE.md` dan `DATABASE.md` diperbarui mencerminkan arsitektur fabrikasi Hydraxle.
- [x] Task report nomor urut berikutnya dibuat di `.agent-knowledge/dynamic/reports/tasks/`.
- [x] Demonstrasi alur end-to-end (ERP Ingest $\rightarrow$ Shop Floor Execution $\rightarrow$ Hydraulic Test $\rightarrow$ PDI Pass) diverifikasi.
