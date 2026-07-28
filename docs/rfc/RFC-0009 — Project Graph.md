Mantap. Sekarang kita lanjut ke **RFC-0009 — Project Graph**.

RFC ini **tidak menambahkan konsep baru**, tetapi hanya menjelaskan implementasi dari konsep yang sudah ada di RFC-0008 (IR). IR adalah representasi objek, sedangkan Project Graph adalah hubungan antar objek tersebut.

---

```text
# RFC-0009

Title:
Project Graph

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

Project Graph merupakan representasi hubungan antar seluruh object yang telah diterjemahkan ke dalam Intermediate Representation (IR).

Project Graph menjadi sumber informasi utama untuk:

- Planner
- Analyzer
- Capability Resolver
- AI Context Builder
- Dependency Analysis

Project Graph bukan source of truth.

Source code tetap menjadi source of truth sebagaimana didefinisikan pada RFC-0002.

---

# 2. Background

Source code hanyalah kumpulan file.

DevForge membutuhkan cara untuk memahami hubungan antar object tanpa harus melakukan parsing ulang setiap kali ada permintaan.

Karena itu hasil parsing diubah menjadi IR, kemudian seluruh IR dihubungkan menjadi sebuah graph.

---

# 3. Objectives

Project Graph harus mampu:

- Mengetahui hubungan antar object.
- Mengetahui dependency.
- Mengetahui lokasi symbol.
- Mengetahui dampak suatu perubahan.
- Mendukung incremental update.
- Tidak bergantung pada bahasa pemrograman tertentu.

---

# 4. Graph Model

Project Graph terdiri dari:

```
Node
```

dan

```
Edge
```

Setiap Node merepresentasikan object engineering.

Setiap Edge merepresentasikan hubungan antar object.

---

# 5. Node Types

Node minimal yang harus didukung.

```
Workspace

Project

Module

Package

Entity

Field

Repository

Service

Handler

Route

DTO

Migration

Validator

Event

Configuration

Test
```

Node lain dapat ditambahkan oleh plugin tanpa mengubah Core.

---

# 6. Edge Types

Hubungan antar Node.

```
Contains

DependsOn

References

Calls

Imports

Implements

Owns

Uses

Produces

Consumes
```

Jenis hubungan lain dapat ditambahkan oleh plugin.

---

# 7. Graph Hierarchy

```
Workspace
    │
    ▼
Project
    │
    ▼
Module
    │
    ▼
Package
    │
    ▼
Entity
    │
    ▼
Field
```

Hubungan ini dibangun saat proses indexing.

---

# 8. Dependency Graph

Selain hubungan hierarki, Graph juga menyimpan dependency.

Contoh.

```
Handler
      │
      ▼
Service
      │
      ▼
Repository
      │
      ▼
Entity
```

Dependency ini digunakan oleh Planner dan Analyzer.

---

# 9. Symbol Resolution

Setiap symbol harus memiliki referensi yang unik.

Contoh.

```
User
```

dapat direferensikan ke:

```
Project
Module
Package
File
Position
```

Dengan demikian DevForge dapat mengetahui lokasi pasti dari sebuah symbol.

---

# 10. Cross Reference

Graph harus mampu mengetahui.

```
Who Uses Me?

Who Calls Me?

Who Depends On Me?

What Will Break If I Change?
```

Pertanyaan-pertanyaan tersebut dijawab menggunakan Graph, bukan dengan parsing ulang.

---

# 11. Incremental Update

Ketika file berubah.

Pipeline.

```
File Changed

↓

Language Parser

↓

IR Update

↓

Graph Update

↓

Affected Nodes

↓

Affected Edges
```

Hanya bagian yang berubah yang diperbarui.

Tidak dilakukan rebuild seluruh Graph.

---

# 12. Graph Consistency

Setelah setiap perubahan.

Graph harus memenuhi syarat berikut.

- Tidak memiliki Node yatim (orphan) yang tidak valid.
- Seluruh Edge menunjuk ke Node yang valid.
- Tidak memiliki referensi yang rusak.
- Tidak memiliki dependency yang tidak diketahui.

Jika syarat tersebut gagal dipenuhi maka perubahan dibatalkan.

---

# 13. Query Model

Seluruh komponen mengakses Graph menggunakan Query.

Contoh.

```
FindEntity("User")

FindRepository("User")

FindDependents("User")

FindRoutes("User")
```

Komponen lain tidak boleh mengakses struktur internal Graph secara langsung.

---

# 14. Usage

Planner.

```
Capability

↓

Project Graph

↓

Affected Objects

↓

Execution Plan
```

Analyzer.

```
Project Graph

↓

Architecture Rules

↓

Issue
```

AI.

```
Project Graph

↓

Context Builder

↓

Prompt Context
```

---

# 15. Performance Requirements

Graph harus mampu.

- Melakukan lookup symbol secara cepat.
- Mendukung incremental update.
- Mendukung project berskala besar.
- Tidak melakukan parsing ulang tanpa kebutuhan.

Target performa detail akan didefinisikan pada RFC Performance.

---

# 16. Error Handling

Apabila Graph tidak konsisten.

Pipeline dihentikan.

Core akan meminta proses indexing ulang terhadap bagian yang bermasalah.

Source code tidak boleh diubah apabila Graph belum valid.

---

# 17. Consequences

Keuntungan.

- Planner tidak perlu membaca source code.
- Analyzer bekerja lebih cepat.
- AI memperoleh context yang konsisten.
- Dampak perubahan dapat dihitung dengan akurat.
- Mendukung incremental analysis.

Konsekuensi.

- Membutuhkan proses indexing.
- Membutuhkan sinkronisasi Graph setelah perubahan.

---

# 18. Alternatives Considered

### Langsung membaca source code setiap request

Ditolak.

Alasan:

- Lambat.
- Tidak skalabel.
- Sulit mengetahui dependency secara efisien.

### Menyimpan metadata tanpa Graph

Ditolak.

Alasan:

- Sulit melakukan dependency analysis.
- Sulit melakukan impact analysis.

---

# 19. References

- RFC-0002 Engineering Principles
- RFC-0005 Platform Architecture
- RFC-0006 Core Execution Model
- RFC-0008 Intermediate Representation

````

---

## Review sebelum lanjut

Sampai titik ini, kita sudah memiliki fondasi yang saling berhubungan:

```text
RFC-0001  Vision
        │
RFC-0002  Engineering Principles
        │
RFC-0003  Goals
        │
RFC-0004  Terminology
        │
RFC-0005  Platform Architecture
        │
RFC-0006  Core Execution Model
        │
RFC-0007  Capability System
        │
RFC-0008  Intermediate Representation (IR)
        │
RFC-0009  Project Graph
````

Mulai **RFC-0010**, kita tidak lagi mendefinisikan konsep inti, tetapi mulai mendefinisikan **komponen implementasi** pertama, yaitu **Language Parser System**, yang bertanggung jawab mengubah source code menjadi IR sesuai kontrak RFC-0008.
