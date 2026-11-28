# 041 — Penyesuaian Lanjutan Quality Control ISO 10100, Master Data Tooling, dan Adaptive Digital Traveler Hydraxle

Date: 2026-11-29

## Checklist

- [x] Ekspos REST API Master Data Tooling (`GET /toolings`, `GET /toolings/:id`) untuk manajemen pisau press brake, mata potong plasma, kepala honing silinder, dan jig subframe.
- [x] Tambahkan kartu visualisasi keausan siklus tooling fabrikasi (*Fabrication Tooling Wear & Life Cycles*) pada modul Pemeliharaan (`MaintenanceView.tsx`).
- [x] Bangun antarmuka kendali mutu terpadu 3 sub-domain pada modul Quality (`QualityView.tsx`): In-Process Dimensional QA, ISO 10100 Hydraulic Proof Testing, dan Karoseri PDI Homologation Audit.
- [x] Sediakan modal input interaktif pengujian tahan tekanan hidraulik 210 bar dengan validasi ambang batas otomatis ISO 10100 ($\ge 200\,\text{bar}$, hold $\ge 180\,\text{s}$, $\Delta P \le 2.0\,\text{bar}$).
- [x] Sediakan modal checklist audit Pre-Delivery Inspection (PDI) untuk kelaikan jalan dan homologasi karoseri dump body (PP No. 55 / 2012 / SRUT).
- [x] Kembangkan logika adaptif Certificate of Conformance (COC) pada `TravelerService` yang secara otomatis mengeluarkan standar uji hidraulik ISO 10100 untuk silinder (`HYD-CYL-*`) dan standar pengelasan AWS D1.1 / SRUT untuk bodi dump truck (`DUMP-BODY-*`).
- [x] Sesuaikan tampilan cetak etiket thermal AIAG B-10 / ODETTE dan kop surat Digital Traveler (`TravelerView.tsx`) ke identitas resmi PT Hydraxle Perkasa Cikupa Plant.
- [x] Harmonisasikan modal pembuatan order (`CreateOrderModal.tsx`) untuk kuantitas pesanan diskrit skala alat berat/truk (`min=1`, `step=1`, `default=10`).
- [x] Bebaskan modul penjadwalan dispatch Gantt (`SchedulingView.tsx`) dari keharusan cetakan plastik (`moldId` opsional) dan bypass tonase injeksi untuk stasiun kerja diskrit.
- [x] Jalankan verifikasi build monorepo (`pnpm -r build`) dan eksekusi test suite Vitest backend (36 test files, 211/211 passed).

## Change Description

Melaksanakan penyesuaian tahap lanjutan arsitektur MES PT Hydraxle Perkasa untuk melengkapi seluruh celah operasional pada modul Quality Control, Tooling Master Data, Maintenance, Dispatch Scheduling, dan Electronic Batch Record / Digital Traveler:

1. **Master Data Tooling Fabrikasi (`toolings.service.ts` & `toolings.controller.ts`)**:
   - Menyediakan API endpoint `/api/v1/toolings` untuk menginventarisasi dan memantau status perkakas diskrit (`BENDING_DIE`, `BENDING_PUNCH`, `HONING_HEAD`, `WELDING_FIXTURE`, `TEST_FIXTURE`).
   - Mengintegrasikan pemantauan keausan perkakas pada `MaintenanceView.tsx` dengan progress bar pemakaian siklus (`currentCycles / maxCycles`).

2. **Quality Control Suite ISO 10100 & PDI (`QualityView.tsx`, `quality.service.ts`, `quality.controller.ts`)**:
   - Membagi tata letak modul Quality menjadi 3 sub-domain navigasi Atlassian tabs:
     - *In-Process & Dimensional QA*: Pengukuran toleransi first-piece dan kalkulasi kapabilitas proses $C_p / C_{pk}$.
     - *Hydraulic Proof Testing (ISO 10100)*: Papan ringkasan KPI, riwayat sertifikat uji tekanan, dan modal pengujian hidraulik 210 bar langsung dari test bench `TB-350BAR-01`.
     - *Karoseri & Hoist PDI Inspections*: Checklist kelaikan jalan (diagonal squareness, penetrasi las AWS D1.1, ketebalan cat DFT $\ge 120\,\mu\text{m}$, clearance hidraulik) dengan hard gate interlock (wajib lulus uji hidraulik).
   - Menambahkan endpoint `GET /quality/hydraulic-tests` untuk penarikan riwayat sertifikat uji tekanan.

3. **Adaptive Digital Traveler & Certificate of Conformance (`traveler.service.ts`, `TravelerView.tsx`)**:
   - Logika cerdas pendeteksi kategori produk pada `getCertificateOfConformance`:
     - Silinder Hidraulik: Menghasilkan sertifikat ISO 10100, ketertelusuran nomor heat pipa seamless St52 (EN 10305-1), tebal hard chrome $\ge 25\,\mu\text{m}$, dan kekasaran permukaan honing $R_a \le 0.2\,\mu\text{m}$.
     - Karoseri Dump Body: Menghasilkan sertifikat kelaikan bangun rancang SK Rancang Bangun Karoseri Kemenhub RI (PP No. 55 Tahun 2012 / SRUT), nomor heat pelat SSAB Hardox 450, dan inspeksi pengelasan struktural AWS D1.1.
   - Mengubah identitas cetak surat dan thermal label menjadi `PT HYDRAXLE PERKASA` dengan kode fasilitas `HYDRAXLE-CIKUPA-01`.

4. **Penjadwalan Gantt & Batch Diskrit (`SchedulingView.tsx`, `CreateOrderModal.tsx`)**:
   - Memungkinkan pemilihan perkakas diskrit atau tanpa cetakan (`None / Discrete Station Tooling`) saat penjadwalan order.
   - Menyesuaikan batas kuantitas pesanan pada `CreateOrderModal` agar mendukung pemesanan unit tunggal atau batch kecil (1 hingga 50 unit) khas manufaktur karoseri.

## Modified Files

- `backend/src/modules/master-data/services/toolings.service.ts` — add: layanan master data tooling fabrikasi.
- `backend/src/modules/master-data/toolings.controller.ts` — add: REST controller endpoint `/toolings`.
- `backend/src/modules/master-data/master-data.module.ts` — edit: registrasi ToolingsController dan ToolingsService.
- `backend/src/modules/quality/quality.service.ts` — edit: penambahan method findAllHydraulicTests.
- `backend/src/modules/quality/quality.controller.ts` — edit: penambahan endpoint `GET /quality/hydraulic-tests`.
- `backend/src/modules/traveler/traveler.service.ts` — edit: adaptive Certificate of Conformance (COC) ISO 10100 & SRUT Kemenhub.
- `frontend/src/types/quality.ts` — edit: penambahan interface HydraulicTestRecordDto, RecordHydraulicTestInput, RecordPdiInspectionInput.
- `frontend/src/types/production.ts` — edit: penambahan atribut opsional `moldId`, `toolingId`, dan relasi `tooling` pada `ProductionRun`.
- `frontend/src/services/api.ts` — edit: implementasi client methods getHydraulicTests, recordHydraulicTest, recordPdiInspection, getToolings, dan penjadwalan opsional moldId.
- `frontend/src/components/quality/QualityView.tsx` — edit: UI 3 sub-domain kualitas, tabel riwayat ISO 10100, modal uji tekanan hidraulik, dan modal audit PDI.
- `frontend/src/components/traveler/TravelerView.tsx` — edit: rebranding dinamis PT Hydraxle Perkasa, nomor heat baja EN 10204 3.1, dan Plant ID HYDRAXLE-CIKUPA-01.
- `frontend/src/components/maintenance/MaintenanceView.tsx` — edit: kartu scorecard keausan siklus tooling fabrikasi diskrit.
- `frontend/src/components/production/CreateOrderModal.tsx` — edit: penyesuaian kuantitas batch pesanan diskrit (min=1, default=10).
- `frontend/src/components/scheduling/SchedulingView.tsx` — edit: dukungan penjadwalan mesin non-mold dan bypass validasi tonase injeksi.
- `.agent-knowledge/dynamic/docs/dev/sdd/ARCHITECTURE.md` — edit: penambahan sub-bagian 1.3 arsitektur fabrikasi diskrit Hydraxle.
- `.agent-knowledge/dynamic/docs/dev/sdd/DATABASE.md` — edit: dokumentasi migrasi 012 dan HydraxleTopologySeeder.
- `.agent-knowledge/dynamic/reports/LESSON.md` — edit: kaidah penanganan SQL Server nullable unique constraint.

## Review

- Result: Seluruh penyesuaian lanjutan dari hulu ke hilir berhasil diselesaikan, mengeliminasi sisa asumsi injeksi plastik pada modul Quality, Maintenance, Scheduling, Traveler, dan Order Creation.
- Verification: Monorepo build `pnpm -r build` bersih tanpa error (150 file backend dan 2050 modul frontend terkompilasi sempurna); seluruh 36 test suite Vitest backend lulus 100% (211/211 passed).
- Follow-up: Sistem siap untuk pengujian operasional lapangan atau demonstrasi alur kerja terintegrasi.

## UAT (User Acceptance Test) Verification

| # | Test | Result |
| --- | --- | --- |
| 1 | Pengambilan master data tooling via `GET /api/v1/toolings` | Pass |
| 2 | Visualisasi keausan siklus tooling (punch & die, honing head, jig) pada UI Maintenance | Pass |
| 3 | Pengalihan sub-domain tab Quality View (In-Process, Hydraulic Test Bench, PDI Audit) | Pass |
| 4 | Pencatatan uji tekanan hidraulik 210 bar via modal ISO 10100 dan validasi otomatis | Pass |
| 5 | Pencatatan audit PDI karoseri dengan perlindungan interlock status uji hidraulik | Pass |
| 6 | Penarikan log sertifikat uji hidraulik via `GET /api/v1/quality/hydraulic-tests` | Pass |
| 7 | Penerbitan Certificate of Conformance (COC) ISO 10100 untuk silinder hidraulik | Pass |
| 8 | Penerbitan Certificate of Conformance (COC) SRUT / AWS D1.1 untuk karoseri dump body | Pass |
| 9 | Tampilan kop surat dan thermal label Digital Traveler beridentitas PT Hydraxle Perkasa Cikupa | Pass |
| 10 | Penjadwalan order pada mesin fabrikasi non-mold tanpa benturan tonase injeksi | Pass |
| 11 | Pembuatan production order dengan kuantitas batch diskrit kecil (e.g. 5 atau 10 unit) | Pass |
| 12 | Monorepo compilation check (`pnpm -r build`) dan full Vitest suite (`pnpm test`) | Pass |
