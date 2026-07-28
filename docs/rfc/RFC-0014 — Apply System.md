# RFC-0014: Apply System

| Field | Value |
|-------|-------|
| Nomor | RFC-0014 |
| Judul | Apply System |
| Status | Accepted |
| Author | Principal Software Architect |
| Tanggal | 2026-07-28 |

---

# 1. Purpose

Apply System adalah komponen pipeline DevForge yang bertanggung jawab menerapkan Unified Diff ke filesystem secara aman setelah memperoleh approval dari pengguna.

Apply System bukan generator. Apply System bukan planner. Apply System tidak melakukan analisis. Apply System hanya mengubah filesystem berdasarkan instruksi yang telah diverifikasi dan disetujui.

---

# 2. Background

DevForge menggunakan pipeline berurutan untuk setiap operasi modifikasi source code. Pipeline terdiri dari:

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0008: Intermediate Representation
- RFC-0009: Project Graph
- RFC-0010: Language Parser
- RFC-0011: Planner
- RFC-0012: Generator
- RFC-0013: Analyzer

Setelah Analyzer selesai dijalankan dan hasil analisis dinyatakan layak, pipeline memasuki tahap Apply.

RFC ini hanya mendefinisikan tahap Apply. RFC ini tidak membahas Parser, Planner, Generator, maupun Analyzer.

---

# 3. Responsibilities

## 3.1 Apply Bertanggung Jawab

- Menerima Unified Diff dari Generator
- Memverifikasi status approval sebelum eksekusi
- Menerapkan perubahan ke filesystem
- Membuat snapshot kondisi filesystem sebelum perubahan
- Mencatat history eksekusi

## 3.2 Apply Tidak Bertanggung Jawab

- Generate code
- Planning
- Analysis
- Parsing
- Verifikasi sintaksis source code
- Menentukan urutan perubahan

---

# 4. Input

## 4.1 Unified Diff

Unified Diff yang diterima Apply merupakan output dari Generator dan telah diverifikasi oleh Analyzer. Diff ini berisi instruksi perubahan file dalam format unified diff standar.

## 4.2 Approval Result

Approval Result berisi status approval dari pengguna. Apply hanya menerima status `Approved`. Status lainnya akan menghentikan pipeline.

## 4.3 Project Context

Project Context berisi metadata proyek yang diperlukan untuk operasi Apply, termasuk path root proyek dan struktur direktori.

---

# 5. Output

## 5.1 Updated Source Code

Filesystem yang telah diperbarui sesuai dengan instruksi Unified Diff.

## 5.2 Snapshot

Snapshot kondisi filesystem sebelum perubahan diterapkan. Snapshot disimpan untuk keperluan rollback dan audit.

## 5.3 History Record

Record yang mencatat detail eksekusi Apply, termasuk timestamp, capability, affected files, execution ID, dan status.

---

# 6. Workflow

## 6.1 Pipeline

```
Unified Diff
    ↓
Verify Approval
    ↓
Apply Changes
    ↓
Verify Files
    ↓
Create Snapshot
    ↓
Write History
    ↓
Completed
```

## 6.2 Verifikasi Approval

Apply memverifikasi bahwa status approval bernilai `Approved`. Jika status bukan `Approved`, pipeline dihentikan dan tidak ada perubahan yang diterapkan ke filesystem.

## 6.3 Apply Changes

Apply menerapkan seluruh perubahan dari Unified Diff ke filesystem secara atomic. Seluruh perubahan diterapkan dalam satu operasi.

## 6.4 Verifikasi Files

Apply memverifikasi bahwa seluruh file yang dimodifikasi telah diperbarui sesuai dengan instruksi Unified Diff. Verifikasi dilakukan dengan membaca ulang file yang telah ditulis.

## 6.5 Create Snapshot

Apply membuat snapshot kondisi filesystem sebelum perubahan diterapkan. Snapshot disimpan di lokasi yang ditentukan oleh platform.

## 6.6 Write History

Apply mencatat history eksekusi ke storage yang ditentukan. History berisi metadata lengkap mengenai operasi yang telah dilakukan.

---

# 7. Approval

Apply hanya berjalan apabila status approval adalah `Approved`.

Jika approval ditolak, Apply tidak dijalankan. Pipeline dihentikan. Tidak ada perubahan yang diterapkan ke filesystem.

Tidak ada pengecualian untuk aturan ini.

---

# 8. Filesystem Update

Perubahan ke filesystem dilakukan secara atomic. Tidak boleh ada kondisi sebagian file berubah.

Atomic apply berarti:

- Seluruh file yang terdapat dalam Unified Diff diperbarui dalam satu operasi
- Jika satu file gagal diperbarui, seluruh perubahan dibatalkan
- Tidak ada kondisi di mana beberapa file telah berubah sementara yang lain belum

---

# 9. Atomic Apply

Atomic Apply memastikan bahwa seluruh perubahan diterapkan secara konsisten.

Proses atomic apply:

1. Buat temporary directory
2. Salin seluruh file yang akan dimodifikasi ke temporary directory
3. Terapkan perubahan ke temporary directory
4. Verifikasi hasil perubahan di temporary directory
5. Pindahkan file dari temporary directory ke filesystem utama

Jika langkah 4 gagal, temporary directory dihapus dan tidak ada perubahan yang diterapkan.

---

# 10. Rollback

Jika terjadi kegagalan selama proses Apply, seluruh perubahan dibatalkan.

Rollback mengembalikan filesystem ke kondisi sebelum Apply dijalankan.

Rollback dilakukan dengan memulihkan file dari snapshot yang telah dibuat sebelum Apply dimulai.

Rollback dicatat dalam history dengan status `RolledBack`.

---

# 11. Snapshot

Snapshot dibuat sebelum Apply memulai perubahan ke filesystem.

Snapshot berisi:

- Salinan seluruh file yang akan dimodifikasi
- Metadata file (permission, timestamp, ownership)
- Checksum file

Snapshot disimpan di lokasi yang ditentukan oleh platform.

Snapshot digunakan untuk keperluan rollback maupun audit.

---

# 12. History

History minimal menyimpan:

| Field | Tipe | Keterangan |
|-------|------|------------|
| Timestamp | ISO 8601 | Waktu eksekusi |
| Capability | String | Capability yang dieksekusi |
| Affected Files | Array | Daftar file yang dimodifikasi |
| Execution ID | UUID | Identifier unik eksekusi |
| Status | Enum | `Success`, `Failed`, `RolledBack` |

History disimpan secara persisten dan tidak boleh dihapus.

---

# 13. Failure Handling

Jika Apply gagal:

1. Pipeline dihentikan
2. Rollback dijalankan
3. History dicatat dengan status `Failed`
4. Error dikembalikan ke caller

Error yang terjadi selama Apply harus mencakup:

- File yang gagal dimodifikasi
- Alasan kegagalan
- Status rollback

---

# 14. Consistency

Filesystem harus tetap konsisten setelah Apply selesai.

Tidak boleh ada:

- File setengah ditulis
- File dengan checksum tidak sesuai
- File dengan permission tidak sesuai
- Direktori kosong yang tidak diperlukan

Konsistency dicek setelah Apply dengan membandingkan checksum file dengan checksum yang diharapkan dari Unified Diff.

---

# 15. Logging

Apply mencatat:

| Field | Keterangan |
|-------|------------|
| Execution Time | Waktu mulai dan selesai eksekusi |
| Affected Files | Daftar file yang dimodifikasi |
| Status | Hasil eksekusi (`Success`, `Failed`, `RolledBack`) |
| Rollback | Apakah rollback dilakukan |
| Duration | Durasi total eksekusi dalam milidetik |

Logging dilakukan menggunakan mekanisme logging yang didefinisikan pada RFC-0006 (Core Execution Model).

---

# 16. Performance

Apply hanya menulis file yang berubah. Apply tidak boleh menulis ulang seluruh project.

Performance constraints:

- Apply harus selesai dalam waktu yang wajar berdasarkan jumlah file yang dimodifikasi
- Apply tidak boleh melakukan operasi I/O yang tidak diperlukan
- Apply harus menggunakan buffering yang sesuai untuk mengurangi jumlah disk write

---

# 17. Consequences

## 17.1 Keuntungan

- Filesystem selalu konsisten setelah Apply selesai
- Rollback tersedia untuk setiap operasi Apply
- History lengkap untuk keperluan audit
- Perubahan hanya dilakukan pada file yang benar-benar berubah

## 17.2 Konsekuensi

- Setiap Apply memerlukan pembuatan snapshot, yang memerlukan storage tambahan
- Atomic apply memerlukan temporary directory, yang memerlukan storage tambahan
- Verifikasi checksum menambah durasi eksekusi

---

# 18. Alternatives Considered

## 18.1 Menulis Langsung dari Generator

Generator langsung menulis perubahan ke filesystem tanpa melalui Apply.

Ditolak. Generator tidak memiliki mekanisme rollback dan tidak membuat snapshot. Jika Generator gagal, filesystem berada dalam kondisi tidak konsisten.

## 18.2 Menyalin Seluruh Project

Menyalin seluruh project ke direktori baru, menerapkan perubahan, lalu mengganti direktori lama dengan direktori baru.

Ditolak. Operasi ini memerlukan storage dua kali lipat dari ukuran project. Untuk project berukuran besar, operasi ini memerlukan waktu dan storage yang berlebihan.

---

# 19. References

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0008: Intermediate Representation
- RFC-0009: Project Graph
- RFC-0010: Language Parser
- RFC-0011: Planner
- RFC-0012: Generator
- RFC-0013: Analyzer
