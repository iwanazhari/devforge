Saya rasa sekarang kita masuk ke bagian yang paling penting dari seluruh DevForge.

Sebelum Parser, Generator, atau AI dibuat, kita harus menjawab satu pertanyaan:

> **"Bagaimana semua komponen saling berbicara?"**

Kalau ini salah, nanti akan banyak coupling dan sulit dikembangkan.

Menurut saya **RFC-0006** adalah jantung teknis DevForge.

---

# RFC-0006

```text
RFC-0006

Title:
Core Execution Model

Status:
Accepted

Version:
1.0

Created:
2026-07-28
```

---

# 1. Purpose

RFC ini mendefinisikan lifecycle seluruh request di DevForge.

Semua operasi, baik berasal dari CLI, TUI, VSCode maupun AI wajib melewati pipeline ini.

Tidak ada shortcut.

---

# 2. Philosophy

DevForge bukan command runner.

DevForge adalah **Execution Engine**.

Artinya setiap request diperlakukan seperti transaction.

```text
Request

↓

Pipeline

↓

Verification

↓

Apply

↓

Complete
```

---

# 3. Execution Lifecycle

Semua request mengikuti lifecycle berikut.

```text
Received

↓

Validated

↓

Resolved

↓

Planned

↓

Expanded

↓

Verified

↓

Executed

↓

Verified Again

↓

Preview

↓

Approved

↓

Applied

↓

Completed
```

Tidak boleh ada step yang dilewati.

---

# 4. Stage 1 — Receive

Request dapat berasal dari.

```text
CLI

TUI

VSCode

Dashboard

API

AI
```

Contoh.

```bash
devforge add field User phone:string
```

atau.

```text
Tambahkan field phone pada User.
```

Pada tahap ini.

DevForge belum tahu apa yang harus dilakukan.

---

# 5. Stage 2 — Validation

Request dicek.

Misalnya.

```text
✓ Sintaks valid

✓ Project terbuka

✓ Workspace tersedia

✓ Permission
```

Jika gagal.

Pipeline berhenti.

---

# 6. Stage 3 — Resolve

Core mencari Capability.

Misalnya.

```text
ADD_FIELD
```

Jika ditemukan.

↓

Planner.

Jika tidak ditemukan.

↓

AI.

---

# 7. Stage 4 — Planning

Planner menghasilkan Execution Plan.

Contoh.

```yaml
operation:
  - ADD_FIELD
```

Planner belum membuat Task.

---

# 8. Stage 5 — Expansion

Operation dipecah menjadi Task.

Misalnya.

```text
ADD_FIELD

↓

Update Entity

↓

Update DTO

↓

Update Validator

↓

Update Repository

↓

Update Migration

↓

Update Swagger
```

Task bersifat atomic.

---

# 9. Stage 6 — Dependency Resolution

Planner membuat DAG.

```text
Entity
   │
DTO
   │
Repository
   │
Swagger
```

Task yang tidak memiliki dependency.

Dapat dijalankan paralel.

---

# 10. Stage 7 — Verification

Sebelum Execute.

Dicek.

```text
Conflict

Lock

Duplicate

Architecture

Capability

Plugin
```

---

# 11. Stage 8 — Execute

Generator mulai bekerja.

```text
Task 1

↓

Task 2

↓

Task 3
```

Belum menulis file.

---

# 12. Stage 9 — Post Verification

Hasil dicek.

```text
Compile

Lint

Analyzer

Formatter
```

Jika gagal.

Rollback.

---

# 13. Stage 10 — Preview

Generator menghasilkan.

```text
Unified Diff
```

Beserta.

```text
Affected Files

Execution Time

Risk

Rollback
```

---

# 14. Stage 11 — Approval

Developer memilih.

```text
Apply

Cancel

Modify
```

Core berhenti menunggu.

---

# 15. Stage 12 — Apply

File ditulis.

Snapshot dibuat.

History disimpan.

---

# 16. Stage 13 — Complete

Pipeline selesai.

Core mengirim Event.

```text
ExecutionCompleted
```

---

# 17. Pipeline State Machine

```text
Idle
 │
 ▼
Receiving
 │
 ▼
Planning
 │
 ▼
Resolving
 │
 ▼
Executing
 │
 ▼
Previewing
 │
 ▼
Waiting Approval
 │
 ▼
Applying
 │
 ▼
Completed
```

Jika Error.

↓

Rollback.

↓

Idle.

---

# 18. Transaction Model

Setiap request adalah Transaction.

```text
Transaction

↓

Task

↓

Task

↓

Task

↓

Commit
```

Jika satu Task gagal.

↓

Rollback seluruh perubahan.

---

# 19. Event Model

Semua perubahan menghasilkan Event.

Contoh.

```text
ExecutionStarted

ExecutionCompleted

ExecutionFailed

GraphUpdated

ParserCompleted

GeneratorCompleted

AnalyzerCompleted

RuleLearned
```

Komponen lain cukup mendengarkan Event.

---

# 20. Retry Strategy

Pipeline boleh Retry.

Contoh.

```text
Formatter

↓

Retry

3x
```

Tetapi.

```text
Apply File

↓

No Retry
```

Karena berisiko.

---

# 21. Error Strategy

Semua Error memiliki Code.

Misalnya.

```text
PLAN-001

Capability Not Found
```

```text
GEN-001

Generator Failed
```

```text
PARSER-003

AST Invalid
```

```text
GRAPH-002

Circular Dependency
```

---

# 22. Recovery

Jika pipeline berhenti.

Core membaca Snapshot terakhir.

↓

Rollback.

↓

Idle.

Tidak boleh meninggalkan project dalam kondisi setengah berubah.

---

# 23. Observability

Semua stage mencatat.

```text
Start Time

Finish Time

Duration

Memory

CPU

Plugin

Capability

Status
```

---

# 24. Design Rule

Semua fitur baru.

Harus berupa.

```text
Capability

↓

Execution Plan

↓

Task

↓

Pipeline

↓

Event
```

Tidak boleh langsung.

```text
CLI

↓

Generator
```

---

# 25. Architecture Rule

Core tidak pernah memanggil.

```text
Go Generator
```

Secara langsung.

Core hanya berkata.

```text
Execute Capability
```

Registry mencari plugin.

Plugin menjalankan.

---

# 26. Future Compatibility

Model ini harus tetap berlaku walaupun nanti DevForge mendukung.

```text
Distributed Execution

Cloud

Remote Worker

AI Cluster

Plugin Marketplace
```

Karena semua menggunakan Pipeline yang sama.

---
