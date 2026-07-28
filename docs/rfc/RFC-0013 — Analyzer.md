Setuju. Kita lanjut ke **RFC-0013 — Analyzer System**. RFC ini hanya mendefinisikan komponen Analyzer sesuai arsitektur yang sudah kita sepakati. Analyzer **tidak memperbaiki kode**, melainkan **mengevaluasi** hasil perubahan sebelum masuk tahap approval.

---

```text
# RFC-0013

Title:
Analyzer System

Status:
Accepted

Version:
1.0

Author:
DevForge Team

Created:
2026-07-28
```

---

# 1. Purpose

Analyzer System bertanggung jawab menganalisis hasil perubahan source code untuk memastikan perubahan tersebut memenuhi aturan engineering yang berlaku.

Analyzer tidak menghasilkan source code.

Analyzer tidak mengubah source code.

Analyzer hanya menghasilkan hasil analisis.

---

# 2. Background

Setelah Generator menghasilkan Unified Diff, diperlukan proses evaluasi sebelum perubahan diterapkan.

Analyzer memastikan bahwa perubahan yang dihasilkan tetap konsisten terhadap arsitektur, dependency, dan aturan yang berlaku.

---

# 3. Responsibilities

Analyzer bertanggung jawab untuk:

- Menganalisis Unified Diff.
- Menganalisis IR.
- Menganalisis Project Graph.
- Menemukan potensi masalah.
- Menghasilkan daftar Issue dan Diagnostic.

Analyzer tidak bertanggung jawab untuk:

- Mengubah source code.
- Melakukan planning.
- Menjalankan Capability.
- Menulis file.

---

# 4. Input

Analyzer menerima:

```text
Unified Diff

+

Intermediate Representation (IR)

+

Project Graph
```

---

# 5. Output

Analyzer menghasilkan:

```text
Analysis Result

↓

Issues

↓

Diagnostics
```

Output ini digunakan oleh Core Engine sebelum tahap Approval.

---

# 6. Analysis Workflow

```text
Unified Diff

↓

Load IR

↓

Load Project Graph

↓

Run Analysis

↓

Collect Issues

↓

Generate Diagnostics
```

---

# 7. Analysis Scope

Analyzer dapat memeriksa:

- Konsistensi dependency.
- Konsistensi referensi.
- Pelanggaran arsitektur.
- Konflik perubahan.
- Dampak perubahan terhadap object lain.

---

# 8. Issue Severity

Setiap Issue memiliki tingkat keparahan.

```text
Info

Low

Medium

High

Critical
```

Definisi detail setiap tingkat akan ditetapkan pada RFC Quality Rules.

---

# 9. Diagnostic

Setiap Issue harus memiliki Diagnostic yang menjelaskan:

- Lokasi.
- Penyebab.
- Dampak.
- Rekomendasi.

Diagnostic harus cukup jelas agar developer dapat memahami alasan Issue tersebut.

---

# 10. Validation Result

Analyzer menghasilkan salah satu status berikut.

```text
Passed

Passed With Warning

Failed
```

Status ini menjadi masukan bagi Core Engine.

---

# 11. Architecture Validation

Analyzer memeriksa apakah perubahan melanggar aturan arsitektur yang telah ditetapkan.

Contoh:

- Dependency tidak sesuai.
- Referensi tidak valid.
- Hubungan antar object menjadi tidak konsisten.

---

# 12. Dependency Validation

Analyzer memverifikasi bahwa dependency setelah perubahan tetap valid.

Contoh.

```text
Handler

↓

Service

↓

Repository
```

Tidak boleh terdapat dependency yang rusak akibat perubahan.

---

# 13. Consistency Validation

Analyzer memastikan:

- Tidak ada symbol yang hilang.
- Tidak ada referensi yang rusak.
- IR tetap konsisten.
- Project Graph tetap valid.

---

# 14. Reporting

Analyzer menghasilkan laporan yang berisi:

- Jumlah Issue.
- Severity setiap Issue.
- Ringkasan hasil analisis.
- Diagnostic untuk setiap Issue.

---

# 15. Failure Handling

Apabila Analyzer gagal dijalankan.

Pipeline dihentikan.

Perubahan tidak dapat dilanjutkan ke tahap Approval.

---

# 16. Deterministic Behavior

Untuk input yang sama.

Analyzer harus menghasilkan hasil analisis yang sama.

Analyzer tidak boleh menghasilkan hasil berbeda untuk kondisi yang identik.

---

# 17. Logging

Analyzer mencatat:

- Waktu analisis.
- Jumlah object yang dianalisis.
- Jumlah Issue.
- Durasi.
- Status.

---

# 18. Integration

Analyzer dijalankan setelah Generator selesai menghasilkan Unified Diff.

Pipeline.

```text
Planner

↓

Generator

↓

Unified Diff

↓

Analyzer

↓

Analysis Result
```

---

# 19. Consequences

Keuntungan.

- Kesalahan dapat diketahui sebelum perubahan diterapkan.
- Developer memperoleh informasi mengenai dampak perubahan.
- Core Engine memiliki dasar untuk menentukan apakah pipeline dapat dilanjutkan.

Konsekuensi.

- Menambah waktu pada pipeline.
- Membutuhkan Project Graph dan IR yang konsisten.

---

# 20. Alternatives Considered

### Analisis dilakukan setelah Apply

Ditolak.

Alasan.

Kesalahan sebaiknya ditemukan sebelum perubahan diterapkan.

---

### Generator melakukan analisis sendiri

Ditolak.

Alasan.

Generator dan Analyzer memiliki tanggung jawab yang berbeda.

---

# 21. References

- RFC-0005 Platform Architecture
- RFC-0006 Core Execution Model
- RFC-0008 Intermediate Representation
- RFC-0009 Project Graph
- RFC-0011 Planner System
- RFC-0012 Generator System

````

---

## Review

Dengan RFC-0013, pipeline utama DevForge kini menjadi:

```text
Source Code
      │
      ▼
Language Parser
      │
      ▼
IR
      │
      ▼
Project Graph
      │
      ▼
Capability
      │
      ▼
Planner
      │
      ▼
Execution Plan
      │
      ▼
Task Graph
      │
      ▼
Generator
      │
      ▼
Unified Diff
      │
      ▼
Analyzer
      │
      ▼
Analysis Result
````

Pipeline ini masih menyisakan tahap terakhir yang telah kita sepakati di RFC-0006, yaitu **Approval & Apply**. Oleh karena itu, RFC berikutnya yang logis adalah **RFC-0014 — Apply System**, yang akan mendefinisikan bagaimana Unified Diff yang telah lolos analisis diterapkan secara aman ke filesystem, termasuk mekanisme approval, commit perubahan, dan rollback apabila proses Apply gagal.
