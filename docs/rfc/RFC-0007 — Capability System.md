Saya sangat setuju kita menempatkan **Capability** sebagai pusat desain. Bahkan setelah memikirkan semua RFC sebelumnya, saya ingin mengubah satu konsep besar.

> **Capability bukan sekadar "fitur". Capability adalah Instruction Set Architecture (ISA) DevForge.**

Seperti CPU memiliki:

```
MOV
ADD
SUB
JMP
```

DevForge memiliki:

```
CREATE_MODULE
ADD_FIELD
CREATE_ENTITY
ENABLE_CACHE
GENERATE_TEST
```

Semua hal lain—AI, CLI, Parser, Generator—hanya menghasilkan atau menjalankan instruction tersebut.

Menurut saya, **inilah pembeda DevForge dengan AI coding agent lainnya**.

---

# RFC-0007

```text
RFC-0007

Title:
Capability System

Status:
Accepted

Version:
1.0

Created:
2026-07-28
```

---

# 1. Purpose

Dokumen ini mendefinisikan Capability sebagai unit kemampuan terkecil yang dapat dipahami dan dieksekusi oleh DevForge.

Capability merupakan kontrak utama antara:

- CLI
- TUI
- AI
- Planner
- Generator
- Analyzer
- Plugin

Tidak ada komponen yang boleh membuat perubahan source code di luar mekanisme Capability.

---

# 2. Philosophy

Capability bukan implementasi.

Capability adalah **niat (engineering intent)** yang dapat diterjemahkan menjadi implementasi berbeda tergantung bahasa, framework, dan arsitektur.

Misalnya:

```
ADD_FIELD
```

Di Go:

- update struct
- update DTO
- update migration
- update validator

Di Java:

- update entity
- update getter/setter
- update repository

Di NestJS:

- update entity
- update DTO
- update Swagger

Capability tetap sama.

Implementasinya berbeda.

---

# 3. Capability Lifecycle

```
Intent
    │
    ▼
Capability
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

Capability tidak pernah menghasilkan file.

---

# 4. Capability Anatomy

Setiap Capability memiliki metadata.

Contoh.

```yaml
id: ADD_FIELD

version: 1.0

category: Entity

description: Add new field

supported:
  - Go

  - Java

  - TypeScript

risk: Low

reversible: true
```

---

# 5. Capability Categories

## Structural

```
CREATE_MODULE

CREATE_ENTITY

DELETE_ENTITY

RENAME_ENTITY
```

---

## Data

```
ADD_FIELD

REMOVE_FIELD

CHANGE_TYPE

ADD_RELATION
```

---

## API

```
CREATE_ENDPOINT

DELETE_ENDPOINT

GENERATE_SWAGGER

GENERATE_OPENAPI
```

---

## Database

```
CREATE_MIGRATION

ENABLE_SOFT_DELETE

ADD_INDEX
```

---

## Infrastructure

```
ENABLE_CACHE

ENABLE_QUEUE

ENABLE_REDIS

ENABLE_GRPC
```

---

## Documentation

```
GENERATE_DOC

GENERATE_README

GENERATE_CHANGELOG
```

---

## Testing

```
GENERATE_UNIT_TEST

GENERATE_INTEGRATION_TEST

GENERATE_BENCHMARK
```

---

## Refactoring

```
RENAME_SYMBOL

MOVE_PACKAGE

EXTRACT_INTERFACE

INLINE_FUNCTION
```

---

## Security

```
ENABLE_CSRF

ENABLE_RBAC

ENABLE_RATE_LIMIT

GENERATE_POLICY
```

---

# 6. Capability Contract

Semua Capability wajib memiliki.

```
Metadata

Validation

Planner

Task Builder

Rollback

Verification
```

Tidak boleh hanya Generator.

---

# 7. Capability Composition

Capability dapat dibangun dari Capability lain.

Misalnya.

```
CREATE_MODULE

↓

CREATE_ENTITY

↓

CREATE_REPOSITORY

↓

CREATE_SERVICE

↓

CREATE_HANDLER

↓

GENERATE_TEST

↓

GENERATE_DOC
```

Jadi Capability besar hanyalah komposisi.

---

# 8. Atomic Capability

Capability terkecil.

Misalnya.

```
ADD_FIELD

REMOVE_FIELD

RENAME_FIELD

CHANGE_TYPE
```

Tidak dapat dipecah lagi.

---

# 9. Composite Capability

Capability gabungan.

```
CREATE_AUTH_MODULE
```

Sebenarnya.

```
CREATE_ENTITY

+

GENERATE_JWT

+

CREATE_ROUTE

+

CREATE_MIDDLEWARE

+

GENERATE_TEST
```

---

# 10. Capability Dependency

Contoh.

```
CREATE_REPOSITORY

↓

Needs

↓

CREATE_ENTITY
```

Planner mengetahui dependency.

---

# 11. Capability Registry

Semua Capability berada pada Registry.

```
Capability Registry

↓

Lookup

↓

Resolve

↓

Execute
```

---

# 12. Versioning

Capability memiliki versi.

```
ADD_FIELD

v1

↓

v2

↓

v3
```

Project lama tetap dapat menggunakan versi lama.

---

# 13. Stability Level

Capability memiliki status.

```
Experimental

↓

Beta

↓

Stable

↓

Deprecated

↓

Removed
```

---

# 14. Capability Discovery

Developer dapat mencari Capability.

```
devforge capability search cache
```

↓

```
ENABLE_CACHE

CACHE_REDIS

CACHE_MEMORY

CACHE_RESPONSE
```

---

# 15. Capability Documentation

Semua Capability memiliki.

- tujuan
- contoh
- dependency
- rollback
- contoh diff
- compatibility
- risk

---

# 16. Capability Plugin

Plugin dapat menambahkan Capability.

Misalnya.

```
Laravel Plugin

↓

CREATE_RESOURCE_CONTROLLER
```

Go tidak memilikinya.

Tidak masalah.

---

# 17. Capability Validation

Sebelum Execute.

Capability wajib memeriksa.

```
Requirement

Dependency

Conflict

Framework

Architecture
```

---

# 18. Capability Learning

Capability baru **tidak langsung masuk Core**.

Pipeline.

```
AI

↓

Experimental Capability

↓

Developer Approval

↓

Validation

↓

Benchmark

↓

Community Usage

↓

Candidate

↓

Stable Capability
```

Ini menghindari "rule explosion".

---

# 19. Capability Marketplace

Di masa depan.

```
Official

Community

Private Organization
```

Semuanya dapat mendistribusikan Capability.

---

# 20. Capability Manifest

Setiap Capability mempunyai manifest.

Contoh.

```yaml
id: ADD_FIELD

name: Add Field

category: Data

version: 1.2

language:
  - Go

  - TypeScript

dependencies:
  - CREATE_ENTITY

rollback: true

risk: low

status: stable
```

---

# 21. Capability Interface

Daripada langsung memikirkan implementasi, kita definisikan kontraknya.

```go
type Capability interface {
    Metadata() Metadata

    Validate(ctx Context) error

    Plan(ctx Context) (*ExecutionPlan, error)

    Verify(ctx Context) error

    Rollback(ctx Context) error
}
```

Generator **bukan bagian dari Capability**. Generator adalah executor yang menerima Task dari Planner.

---

# 22. Capability Graph

Capability juga membentuk graph.

```
CREATE_MODULE
      │
      ├── CREATE_ENTITY
      ├── CREATE_SERVICE
      ├── CREATE_HANDLER
      ├── CREATE_REPOSITORY
      └── GENERATE_TEST
```

Planner memakai graph ini untuk mengetahui urutan eksekusi.

---

# 23. Compatibility Matrix

Capability dapat menentukan kompatibilitas.

Contoh:

| Capability          | Go  | NestJS | Spring | Laravel |
| ------------------- | :-: | :----: | :----: | :-----: |
| ADD_FIELD           | ✅  |   ✅   |   ✅   |   ✅    |
| ENABLE_GRPC         | ✅  |   ✅   |   ✅   |   ⚠️    |
| GENERATE_SWAGGER    | ✅  |   ✅   |   ✅   |   ✅    |
| GENERATE_GORM_MODEL | ✅  |   ❌   |   ❌   |   ❌    |

Ini mencegah planner memilih Capability yang tidak didukung.

---

# 24. Capability Quality Score

Setiap Capability memiliki skor kualitas.

Contohnya:

```
Reliability : 99.8%

Compile Success : 99.9%

Test Pass : 98.6%

Community Adoption : 4.9/5

Performance : A

Security : A+
```

Planner akan lebih memilih Capability dengan skor lebih tinggi jika ada beberapa alternatif.

---

# 25. Consequences

## Keuntungan

- AI tidak perlu mengetahui cara generate setiap bahasa.
- Multi-language menjadi lebih mudah.
- Plugin lebih mudah dibuat.
- Planner menjadi lebih cerdas.
- Capability dapat diuji secara terpisah.
- Core Engine tetap kecil.

## Konsekuensi

- Registry menjadi komponen yang sangat penting.
- Perlu sistem versioning yang baik.
- Capability harus memiliki dokumentasi yang lengkap.
- Dibutuhkan tooling untuk membuat dan menguji Capability.

---

# 26. Future Direction

Di masa depan, Capability dapat berkembang menjadi ekosistem tersendiri:

- Official Capability Registry.
- Community Capability Registry.
- Enterprise Private Registry.
- Capability Marketplace.
- Capability Certification.
- Automated Capability Testing.

Dengan begitu, DevForge tidak hanya berkembang melalui kode inti, tetapi juga melalui kemampuan-kemampuan baru yang dapat dibagikan dan digunakan ulang oleh komunitas maupun organisasi.

---
