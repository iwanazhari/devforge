Setuju. Kita lanjut dengan **RFC-0010** tanpa menambahkan konsep baru. RFC ini hanya mendefinisikan **Language Parser System** berdasarkan RFC-0005 (Platform Architecture), RFC-0006 (Execution Model), RFC-0008 (IR), dan RFC-0009 (Project Graph).

---

```text
# RFC-0010

Title:
Language Parser System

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

Language Parser System bertanggung jawab membaca source code suatu bahasa pemrograman dan mengubahnya menjadi Intermediate Representation (IR).

Parser tidak menghasilkan source code.

Parser tidak menjalankan Capability.

Parser tidak melakukan planning.

Parser hanya bertanggung jawab membangun representasi project.

---

# 2. Background

Core Engine bekerja menggunakan IR.

Agar Core Engine dapat memahami project dari berbagai bahasa, diperlukan implementasi parser untuk setiap bahasa yang didukung.

Setiap parser menghasilkan IR yang mengikuti RFC-0008.

---

# 3. Responsibilities

Parser bertanggung jawab untuk:

- Membaca source code.
- Melakukan parsing.
- Mengidentifikasi symbol.
- Mengidentifikasi dependency.
- Menghasilkan IR.
- Memperbarui Project Graph.
- Mendukung incremental parsing.

Parser tidak bertanggung jawab untuk:

- Generate code.
- Refactoring.
- Formatting.
- Planning.
- AI.
- Analyzer.

---

# 4. Input

Input parser berupa source code project.

Contoh.

```text
Project

↓

Source Code

↓

Language Parser
```

---

# 5. Output

Output parser adalah IR.

```text
Source Code

↓

Parser

↓

IR

↓

Project Graph
```

---

# 6. Supported Languages

Setiap bahasa diimplementasikan sebagai parser tersendiri.

Contoh.

```text
Go

TypeScript

Java

Python

Rust
```

Penambahan bahasa baru tidak memerlukan perubahan pada Core Engine.

---

# 7. Parsing Workflow

```text
Scan Project

↓

Read File

↓

Parse

↓

Extract Symbols

↓

Extract Relationships

↓

Build IR

↓

Update Graph
```

---

# 8. File Discovery

Parser hanya memproses file yang didukung.

Contoh.

Go.

```text
*.go
```

TypeScript.

```text
*.ts

*.tsx
```

Java.

```text
*.java
```

---

# 9. Symbol Extraction

Parser harus mengidentifikasi seluruh symbol yang diperlukan.

Contoh.

```text
Package

Entity

Function

Interface

Method

Constant

Variable
```

---

# 10. Dependency Extraction

Parser harus mengetahui hubungan antar object.

Contoh.

```text
Import

Reference

Call

Inheritance

Implementation

Composition
```

---

# 11. IR Mapping

Parser bertanggung jawab menerjemahkan hasil parsing ke IR.

Contoh.

```text
Go Struct

↓

Entity
```

```text
Go Method

↓

Service Method
```

Mapping mengikuti definisi RFC-0008.

---

# 12. Incremental Parsing

Apabila terjadi perubahan file.

Pipeline.

```text
File Changed

↓

Reparse File

↓

Update IR

↓

Update Graph
```

Parser tidak melakukan parsing ulang seluruh project.

---

# 13. Error Handling

Apabila ditemukan kesalahan parsing.

Parser harus:

- Mengidentifikasi file.
- Mengidentifikasi posisi.
- Menjelaskan penyebab.
- Menghentikan pembentukan IR untuk file tersebut.

Parser tidak boleh menghasilkan IR yang tidak valid.

---

# 14. Performance Requirements

Parser harus:

- Mendukung project besar.
- Mendukung incremental parsing.
- Menghindari parsing ulang yang tidak diperlukan.
- Menggunakan cache bila memungkinkan tanpa melanggar prinsip "Source Code is Truth".

---

# 15. Compatibility

Parser harus kompatibel dengan:

- RFC-0008 (IR)
- RFC-0009 (Project Graph)

Parser tidak boleh membuat struktur IR di luar spesifikasi yang telah ditentukan.

---

# 16. Interface Requirements

Setiap parser harus menyediakan kemampuan untuk:

- Menginisialisasi parser.
- Memproses project.
- Memproses satu file.
- Memperbarui hasil parsing.
- Menghasilkan IR.

Nama method dan interface akan ditentukan pada RFC API setelah desain seluruh komponen selesai.

---

# 17. Failure Recovery

Apabila parsing gagal.

- IR lama tetap dipertahankan.
- Project Graph tidak diperbarui.
- Error dilaporkan kepada Core Engine.
- Perubahan dianggap belum valid.

---

# 18. Consequences

Keuntungan.

- Penambahan bahasa baru lebih mudah.
- Core Engine tetap sederhana.
- Planner tidak bergantung pada bahasa tertentu.
- Analyzer menggunakan model data yang konsisten.

Konsekuensi.

- Setiap bahasa memerlukan implementasi parser sendiri.
- Parser harus mengikuti spesifikasi IR secara ketat.

---

# 19. Alternatives Considered

### Menggunakan parser universal

Ditolak.

Alasan:

Setiap bahasa memiliki grammar dan semantic yang berbeda.

---

### Langsung menggunakan AST

Ditolak.

Alasan:

AST bersifat language-specific.

DevForge menggunakan IR sebagai model internal.

---

# 20. References

- RFC-0005 Platform Architecture
- RFC-0006 Core Execution Model
- RFC-0008 Intermediate Representation
- RFC-0009 Project Graph

---

## Review

Sampai RFC-0010 kita baru selesai mendefinisikan **bagaimana DevForge memahami project**.

Urutannya sekarang adalah:

```text
Source Code
      │
      ▼
Language Parser
      │
      ▼
Intermediate Representation (IR)
      │
      ▼
Project Graph
```

Belum ada satu baris pun yang berbicara tentang **mengubah** project.

Itu baru dimulai pada **RFC-0011 — Planner System**, yang akan menjelaskan bagaimana sebuah Capability diterjemahkan menjadi **Execution Plan** dan **Task Graph** tanpa menyentuh source code terlebih dahulu.

Menurut saya urutan ini sudah konsisten dengan keputusan yang telah kita sepakati di RFC sebelumnya dan tidak menambahkan konsep baru.
