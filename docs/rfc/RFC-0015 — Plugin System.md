# RFC-0015: Plugin System

| Field | Value |
|-------|-------|
| Nomor | RFC-0015 |
| Judul | Plugin System |
| Status | Accepted |
| Author | Principal Software Architect |
| Tanggal | 2026-07-28 |

---

# 1. Purpose

Plugin System adalah mekanisme resmi untuk menambahkan kemampuan baru ke DevForge tanpa mengubah Core Engine.

Plugin dapat menambahkan:

- Language Support
- Capability
- Generator
- Analyzer
- Rule
- Formatter

Plugin tidak boleh mengubah Core Engine. Core hanya mengetahui kontrak Plugin. Core tidak mengetahui implementasi Plugin.

---

# 2. Background

RFC sebelumnya telah mendefinisikan:

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0008: Intermediate Representation
- RFC-0009: Project Graph
- RFC-0010: Language Parser
- RFC-0011: Planner
- RFC-0012: Generator
- RFC-0013: Analyzer
- RFC-0014: Apply System

DevForge bersifat Plugin-First. Core Engine harus tetap kecil. Kemampuan baru ditambahkan melalui Plugin. Plugin tidak boleh mengubah Core Engine. Source Code tetap menjadi Source of Truth.

---

# 3. Responsibilities

## 3.1 Plugin System Bertanggung Jawab

- Menemukan Plugin
- Memuat Plugin
- Memvalidasi Plugin
- Mendaftarkan Plugin
- Mengaktifkan Plugin
- Menonaktifkan Plugin

## 3.2 Plugin System Tidak Bertanggung Jawab

- Planning
- Parsing
- Generation
- AI
- Apply

---

# 4. Plugin Lifecycle

Plugin Lifecycle mendefinisikan seluruh fase yang dilalui Plugin dari penemuan hingga pembongkaran.

## 4.1 Lifecycle Phases

```
Discover
    ↓
Validate
    ↓
Load
    ↓
Register
    ↓
Activate
    ↓
Ready
    ↓
Deactivate
    ↓
Unload
```

## 4.2 Fase Discover

Plugin System memindai lokasi Plugin yang telah dikonfigurasi. Plugin yang ditemukan dimasukkan ke dalam kandidat untuk fase berikutnya.

## 4.3 Fase Validate

Plugin System memverifikasi integritas, manifest, versi, dependency, dan kompatibility Plugin. Plugin yang gagal validasi ditolak dan tidak masuk ke fase berikutnya.

## 4.4 Fase Load

Plugin System memuat Plugin ke dalam memori. Plugin yang gagal dimuat dicatat dalam log dan tidak masuk ke fase berikutnya.

## 4.5 Fase Register

Plugin mendaftarkan seluruh kemampuan yang disediakan kepada Plugin Registry. Kemampuan yang didaftarkan meliputi Capability, Parser, Generator, Analyzer, Formatter, dan Rule.

## 4.6 Fase Activate

Plugin System mengaktifkan Plugin. Plugin mulai menerima request dari Core.

## 4.7 Fase Ready

Plugin berada dalam kondisi siap digunakan. Plugin dapat menerima dan memproses request.

## 4.8 Fase Deactivate

Plugin System menonaktifkan Plugin. Plugin berhenti menerima request dari Core.

## 4.9 Fase Unload

Plugin System membongkar Plugin dari memori. Seluruh resource yang digunakan Plugin dilepaskan.

---

# 5. Plugin Discovery

## 5.1 Lokasi Plugin

DevForge memiliki lokasi Plugin resmi yang didefinisikan dalam konfigurasi platform.

Lokasi Plugin meliputi:

- Lokasi plugin bawaan (built-in)
- Lokasi plugin pengguna (user-installed)
- Lokasi plugin proyek (project-specific)

## 5.2 Mekanisme Discovery

Plugin System memindai seluruh lokasi Plugin yang telah dikonfigurasi. Pemindaian dilakukan secara rekursif pada direktori yang telah ditentukan.

## 5.3 Filtering

Plugin hanya dimuat dari lokasi yang telah dikonfigurasi. Plugin yang ditemukan di luar lokasi resmi tidak dimuat.

## 5.4 Failure

Plugin yang tidak ditemukan tidak dimuat. Plugin System mencatat kejadian ini dalam log dan melanjutkan ke Plugin berikutnya.

---

# 6. Plugin Loading

## 6.1 Mekanisme Loading

Plugin System memuat Plugin ke dalam memori menggunakan mekanisme dynamic loading yang didukung oleh runtime.

## 6.2 Loading Order

Plugin dimuat berdasarkan urutan dependency. Plugin tanpa dependency dimuat terlebih dahulu. Plugin dengan dependency dimuat setelah seluruh dependency-nya berhasil dimuat.

## 6.3 Failure Handling

Jika Plugin gagal dimuat, Plugin tersebut tidak masuk ke fase Register. Plugin System mencatat kegagalan dalam log dan melanjutkan ke Plugin berikutnya.

---

# 7. Plugin Registration

## 7.1 Kewajiban Registration

Setelah Plugin berhasil dimuat, Plugin wajib mendaftarkan seluruh kemampuan yang disediakan kepada Plugin Registry.

## 7.2 Kemampuan yang Dapat Didaftarkan

- Capability
- Parser
- Generator
- Analyzer
- Formatter
- Rule
- Layanan lain yang disediakan oleh Plugin

## 7.3 Mekanisme Registration

Plugin mengimplementasikan fungsi registration yang disediakan oleh Plugin System. Fungsi ini dipanggil oleh Plugin System setelah Plugin berhasil dimuat.

## 7.4 Failure Handling

Jika Plugin gagal mendaftarkan kemampuan, Plugin tidak masuk ke fase Activate. Plugin System mencatat kegagalan dalam log.

---

# 8. Plugin Validation

## 8.1 Pemeriksaan Validasi

Sebelum Plugin diaktifkan, Plugin harus diperiksa pada aspek-aspek berikut:

### 8.1.1 Manifest

Plugin harus memiliki manifest yang lengkap dan valid. Manifest berisi metadata Plugin yang diperlukan oleh Plugin System.

### 8.1.2 Versi

Plugin harus memiliki versi yang valid sesuai dengan format yang ditentukan.

### 8.1.3 Dependency

Seluruh dependency Plugin harus tersedia dan telah dimuat.

### 8.1.4 Compatibility

Plugin harus kompatibel dengan versi DevForge yang sedang berjalan.

### 8.1.5 Integritas

Plugin harus memiliki checksum atau signature yang valid untuk memastikan integritas.

## 8.2 Failure Handling

Plugin yang gagal validasi tidak boleh diaktifkan. Plugin System mencatat kegagalan dalam log dan menolak Plugin.

---

# 9. Plugin Dependency

## 9.1 Mekanisme Dependency

Plugin dapat bergantung pada Plugin lain. Dependency didefinisikan dalam manifest Plugin.

## 9.2 Verifikasi Dependency

Dependency harus diverifikasi sebelum aktivasi. Verifikasi meliputi:

- Ketersediaan Plugin dependency
- Versi Plugin dependency
- Status Plugin dependency

## 9.3 Failure Handling

Jika dependency tidak tersedia, Plugin tidak boleh diaktifkan. Plugin System mencatat kegagalan dalam log.

## 9.4 Circular Dependency

Plugin System mendeteksi circular dependency. Jika ditemukan circular dependency, seluruh Plugin yang terlibat dalam circular dependency ditolak.

---

# 10. Plugin Versioning

## 10.1 Metadata Plugin

Setiap Plugin memiliki metadata berikut:

| Field | Tipe | Keterangan |
|-------|------|------------|
| ID | String | Identifier unik Plugin |
| Name | String | Nama Plugin |
| Version | Semantic Version | Versi Plugin |
| Author | String | Pengembang Plugin |
| Description | String | Deskripsi Plugin |
| Compatibility | Version Range | Range versi DevForge yang kompatibel |
| Dependencies | Array | Daftar dependency Plugin |

## 10.2 Format Versi

Plugin menggunakan Semantic Versioning (semver) untuk penentuan versi.

Format: `MAJOR.MINOR.PATCH`

- MAJOR: perubahan yang tidak kompatibel dengan versi sebelumnya
- MINOR: penambahan fitur yang kompatibel dengan versi sebelumnya
- PATCH: perbaikan bug yang kompatibel dengan versi sebelumnya

---

# 11. Plugin Compatibility

## 11.1 Verifikasi Compatibility

Plugin hanya boleh dijalankan apabila kompatibel dengan versi DevForge yang sedang berjalan.

## 11.2 Range Compatibility

Compatibility didefinisikan dalam bentuk version range. Version range menggunakan format yang ditentukan oleh DevForge.

## 11.3 Failure Handling

Plugin yang tidak kompatibel harus ditolak. Plugin System mencatat penolakan dalam log.

---

# 12. Plugin Isolation

## 12.1 Prinsip Isolation

Plugin tidak boleh mengakses Core secara langsung. Seluruh komunikasi antara Plugin dan Core melalui interface resmi yang didefinisikan oleh Plugin System.

## 12.2 Batasan Akses

Plugin tidak boleh:

- Mengubah state internal Core
- Mengakses memory Core secara langsung
- Memanggil fungsi Core yang tidak diekspos melalui interface resmi
- Mengakses Plugin lain tanpa mekanisme resmi

## 12.3 Mekanisme Komunikasi

Plugin berkomunikasi dengan Core melalui Plugin API yang didefinisikan oleh Plugin System. Plugin API menyediakan abstraksi yang diperlukan oleh Plugin untuk mengakses layanan Core.

---

# 13. Plugin Failure Handling

## 13.1 Failure saat Loading

Jika Plugin gagal dimuat, Plugin tersebut tidak masuk ke fase Register. Core tetap berjalan. Plugin lain tetap dapat digunakan.

## 13.2 Failure saat Registration

Jika Plugin gagal mendaftarkan kemampuan, Plugin tidak masuk ke fase Activate. Core tetap berjalan. Plugin lain tetap dapat digunakan.

## 13.3 Failure saat Activation

Jika Plugin gagal diaktifkan, Plugin tidak masuk ke fase Ready. Core tetap berjalan. Plugin lain tetap dapat digunakan.

## 13.4 Failure saat Runtime

Jika Plugin mengalami kegagalan saat runtime, Plugin dinonaktifkan. Core tetap berjalan. Plugin lain tetap dapat digunakan.

## 13.5 Logging

Seluruh kegagalan dicatat dalam log. Log berisi informasi Plugin yang gagal, fase kegagalan, dan alasan kegagalan.

---

# 14. Plugin Update

## 14.1 Mekanisme Update

Plugin dapat diperbarui ke versi yang lebih baru. Update dilakukan dengan memuat versi baru Plugin dan menonaktifkan versi lama.

## 14.2 Update Process

1. Nonaktifkan versi lama
2. Unload versi lama
3. Load versi baru
4. Register versi baru
5. Activate versi baru

## 14.3 Failure Handling

Jika update gagal, versi lama diaktifkan kembali. Plugin System mencatat kegagalan dalam log.

---

# 15. Plugin Security

## 15.1 Batasan Keamanan

Plugin tidak boleh:

- Mengubah Core Engine
- Mengubah Registry secara langsung
- Mengakses Plugin lain tanpa mekanisme resmi
- Mengakses filesystem di luar scope yang diperbolehkan
- Menjalankan kode yang tidak didefinisikan dalam manifest

## 15.2 Verifikasi Integritas

Plugin System memverifikasi integritas Plugin sebelum memuat Plugin. Verifikasi dilakukan menggunakan checksum atau signature yang tersedia.

## 15.3 Sandboxing

Plugin berjalan dalam sandbox yang didefinisikan oleh Plugin System. Sandbox membatasi akses Plugin terhadap resource sistem.

---

# 16. Plugin Logging

## 16.1 Data yang Dicatat

| Field | Keterangan |
|-------|------------|
| Plugin Name | Nama Plugin |
| Version | Versi Plugin |
| Load Time | Waktu yang diperlukan untuk memuat Plugin |
| Status | Status Plugin (`Loaded`, `Activated`, `Failed`, `Deactivated`) |
| Activation Result | Hasil aktivasi (`Success`, `Failed`) |
| Failure Reason | Alasan kegagalan jika ada |

## 16.2 Mekanisme Logging

Logging dilakukan menggunakan mekanisme logging yang didefinisikan pada RFC-0006 (Core Execution Model).

---

# 17. Performance

## 17.1 Loading Performance

Plugin hanya dimuat satu kali selama lifecycle aplikasi. Plugin tidak boleh dimuat ulang kecuali diminta secara eksplisit oleh pengguna atau sistem.

## 17.2 Memory Usage

Plugin harus menggunakan memory secara efisien. Plugin tidak boleh mengalokasikan memory secara berlebihan.

## 17.3 Startup Time

Loading Plugin tidak boleh menambah startup time secara signifikan. Plugin System harus memuat Plugin secara asynchronous atau lazy-loading jika diperlukan.

---

# 18. Consequences

## 18.1 Keuntungan

- Extensible: kemampuan baru dapat ditambahkan tanpa mengubah Core
- Modular: setiap Plugin merupakan modul yang terpisah dan independen
- Mudah menambah bahasa: bahasa baru ditambahkan melalui Plugin Parser
- Mudah menambah Capability: Capability baru ditambahkan melalui Plugin

## 18.2 Konsekuensi

- Membutuhkan Versioning untuk setiap Plugin
- Membutuhkan Compatibility Check untuk memastikan Plugin kompatibel dengan Core
- Membutuhkan Lifecycle Management untuk mengelola seluruh fase Plugin

---

# 19. Alternatives Considered

## 19.1 Mengompilasi Seluruh Fitur ke Core

Seluruh fitur dikompilasi langsung ke dalam Core Engine.

Ditolak. Pendekatan ini melanggar prinsip Plugin-First. Core Engine menjadi besar dan sulit dipelihara. Penambahan fitur baru memerlukan perubahan Core.

## 19.2 Dynamic Script tanpa Kontrak

Plugin diimplementasikan sebagai script yang dijalankan tanpa kontrak resmi.

Ditolak. Pendekatan ini tidak memiliki jaminan keamanan dan isolasi. Plugin dapat mengakses Core secara langsung tanpa batasan. Tidak ada mekanisme validasi dan compatibility check.

---

# 20. References

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0008: Intermediate Representation
- RFC-0009: Project Graph
- RFC-0010: Language Parser
- RFC-0011: Planner
- RFC-0012: Generator
- RFC-0013: Analyzer
- RFC-0014: Apply System
