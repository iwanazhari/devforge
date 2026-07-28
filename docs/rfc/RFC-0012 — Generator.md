Setuju. Kita lanjut ke **RFC-0012 — Generator System**. RFC ini hanya mendefinisikan bagaimana Task Graph dieksekusi menjadi perubahan source code sesuai workflow yang telah kita sepakati pada RFC sebelumnya.

---

```text
# RFC-0012

Title:
Generator System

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

Generator System bertanggung jawab menerjemahkan Task Graph menjadi perubahan source code.

Generator tidak melakukan planning.

Generator tidak menentukan Capability.

Generator hanya mengeksekusi Task yang telah disusun oleh Planner.

---

# 2. Background

Planner menghasilkan Task Graph.

Task Graph menjelaskan pekerjaan yang harus dilakukan.

Generator bertugas menghasilkan perubahan source code berdasarkan Task Graph tersebut.

---

# 3. Responsibilities

Generator bertanggung jawab untuk:

- Menerima Task Graph.
- Membaca IR.
- Menghasilkan perubahan source code.
- Menghasilkan Unified Diff.
- Melaporkan hasil eksekusi.

Generator tidak bertanggung jawab untuk:

- Menentukan Capability.
- Menentukan urutan Task.
- Mengubah Project Graph secara langsung.
- Menulis perubahan ke filesystem.

---

# 4. Input

Generator menerima.

```text
Task Graph

+

Intermediate Representation (IR)

+

Project Context
```

---

# 5. Output

Generator menghasilkan.

```text
Generated Changes

↓

Unified Diff
```

Perubahan belum diterapkan ke source code.

---

# 6. Generation Workflow

```text
Task Graph

↓

Execute Task

↓

Generate Changes

↓

Validate Result

↓

Generate Unified Diff
```

---

# 7. Task Execution

Generator mengeksekusi Task satu per satu sesuai urutan yang ditentukan Planner.

Task yang independen dapat dieksekusi secara paralel.

---

# 8. File Handling

Generator dapat:

- Membuat file baru.
- Mengubah file yang ada.
- Menghapus file.

Seluruh perubahan dilakukan pada area kerja sementara.

Filesystem project belum berubah.

---

# 9. Existing File Update

Apabila Task membutuhkan perubahan pada file yang sudah ada.

Generator harus:

- Membaca isi file.
- Mengidentifikasi lokasi perubahan.
- Menghasilkan perubahan seminimal mungkin.

Generator tidak boleh menulis ulang seluruh file apabila hanya sebagian kecil yang berubah.

---

# 10. New File Generation

Apabila Task menghasilkan file baru.

Generator membuat isi file sesuai hasil Execution Plan.

Lokasi file mengikuti struktur project yang telah dikenali Parser.

---

# 11. Unified Diff

Hasil akhir Generator adalah Unified Diff.

Contoh.

```diff
+ Phone string
```

Unified Diff digunakan untuk:

- Preview.
- Approval.
- Rollback.
- Apply.

---

# 12. Validation

Setelah seluruh Task selesai.

Generator memastikan:

- Tidak ada file duplikat.
- Tidak ada konflik perubahan.
- Seluruh Task berhasil dijalankan.

Apabila validasi gagal.

Unified Diff tidak dihasilkan.

---

# 13. Failure Handling

Apabila satu Task gagal.

Generator menghentikan proses.

Core Engine menerima status gagal.

Tidak ada perubahan yang diterapkan.

---

# 14. Deterministic Behavior

Generator harus menghasilkan output yang sama apabila:

- Input sama.
- IR sama.
- Task Graph sama.

Generator tidak boleh menghasilkan perubahan berbeda untuk kondisi yang identik.

---

# 15. Logging

Generator mencatat.

- Task yang dijalankan.
- File yang terdampak.
- Jumlah perubahan.
- Durasi eksekusi.
- Status.

---

# 16. Performance

Generator harus:

- Menghindari perubahan yang tidak diperlukan.
- Memproses hanya file yang terdampak.
- Mendukung project berskala besar.

---

# 17. Integration

Generator bekerja setelah Planner.

Pipeline.

```text
Capability

↓

Planner

↓

Execution Plan

↓

Task Graph

↓

Generator

↓

Unified Diff
```

Generator tidak berkomunikasi langsung dengan Parser.

---

# 18. Consequences

Keuntungan.

- Perubahan dapat dipreview sebelum diterapkan.
- Generator mudah diuji menggunakan Task Graph.
- Core Engine tetap memegang kendali proses.

Konsekuensi.

- Generator bergantung pada kualitas Task Graph.
- Seluruh perubahan harus direpresentasikan sebagai Unified Diff.

---

# 19. Alternatives Considered

### Menulis langsung ke filesystem

Ditolak.

Alasan.

Menghilangkan kemampuan preview, approval, dan rollback.

---

### Generator menentukan sendiri perubahan

Ditolak.

Alasan.

Perencanaan merupakan tanggung jawab Planner.

---

# 20. References

- RFC-0005 Platform Architecture
- RFC-0006 Core Execution Model
- RFC-0007 Capability System
- RFC-0008 Intermediate Representation
- RFC-0009 Project Graph
- RFC-0010 Language Parser System
- RFC-0011 Planner System

---

## Review

Sampai RFC-0012, alur utama DevForge sudah lengkap:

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
```

Masih ada dua tahap yang belum didefinisikan secara formal sebelum perubahan diterapkan ke project:

1. **Analyzer System** (memastikan perubahan aman, sesuai arsitektur, dan tidak menimbulkan masalah).
2. **Apply System** (menerapkan Unified Diff ke filesystem setelah mendapatkan persetujuan).

Menurut urutan yang telah kita bangun, RFC berikutnya yang paling tepat adalah **RFC-0013 — Analyzer System**.
