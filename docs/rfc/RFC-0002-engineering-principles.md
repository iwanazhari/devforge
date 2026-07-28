# RFC-0002

Title:
Core Engineering Principles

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

Dokumen ini mendefinisikan prinsip engineering yang wajib diikuti oleh seluruh komponen DevForge.

Seluruh implementasi baru harus mengikuti prinsip dalam dokumen ini.

Apabila terdapat fitur yang bertentangan dengan dokumen ini maka RFC baru harus dibuat sebelum implementasi dilakukan.

---

# 2. Engineering Principles

---

## Principle 1

# Source Code Is Truth

Source code merupakan satu-satunya sumber kebenaran.

Semua metadata DevForge hanyalah cache.

Misalnya

```

graph.db
issues.db
history.db

```

boleh dihapus kapan saja.

DevForge harus mampu membangun ulang seluruh informasi dari source code.

---

### Rationale

Metadata dapat rusak.

Database dapat hilang.

Project dapat dipindahkan.

Source code selalu tersedia.

---

### Consequences

✔ Tidak ada vendor lock.

✔ Aman terhadap corruption.

✔ Selalu reproducible.

---

---

## Principle 2

# Deterministic Core

Core Engine harus deterministic.

Input yang sama.

Harus menghasilkan output yang sama.

Tidak boleh bergantung pada AI.

Tidak boleh bergantung pada internet.

---

Contoh.

```

ADD_FIELD

↓

Generate DTO

↓

Generate Migration

```

Harus selalu identik.

---

### Allowed

AST

Parser

Template

Rule Engine

Planner

---

### Forbidden

LLM

Prompt

Randomness

---

---

## Principle 3

# AI Is Optional

Seluruh fitur utama DevForge harus tetap bekerja walaupun AI dimatikan.

```

AI Disabled

↓

CRUD

↓

Parser

↓

Analyzer

↓

Generator

↓

Semua tetap berjalan

```

---

### Rationale

Developer mungkin:

- offline
- memakai air-gap network
- tidak memiliki API Key
- tidak ingin menggunakan AI

---

---

## Principle 4

# Human Owns The Repository

AI tidak pernah memiliki hak penuh terhadap repository.

Semua perubahan harus melalui Core Engine.

```

Developer

↓

AI

↓

Execution Plan

↓

Core Engine

↓

Unified Diff

↓

Developer Approval

↓

Apply

```

AI tidak boleh menulis file secara langsung.

---

---

## Principle 5

# Unified Diff First

Semua perubahan wajib menghasilkan Unified Diff sebelum diterapkan.

Developer selalu mengetahui:

- file yang berubah
- alasan
- dampak
- rollback

---

Contoh.

```

Affected

✓ user.go

✓ dto.go

✓ migration.sql

```

---

---

## Principle 6

# Explain Every Decision

DevForge tidak boleh berkata.

```

Ini salah.

```

Tetapi.

```

Architecture Rule

Repository

↓

Import Handler

↓

Dependency Direction Violation

```

Setiap issue harus memiliki:

- Evidence
- Rule
- Severity
- Recommendation

---

---

## Principle 7

# Explicit Better Than Implicit

DevForge tidak boleh melakukan perubahan tersembunyi.

Semua perubahan harus terlihat.

Misalnya.

```

Execution Plan

↓

Preview

↓

Apply

```

Tidak ada hidden update.

---

---

## Principle 8

# Small Reusable Capability

Capability harus kecil.

Misalnya.

```

ADD_FIELD

ENABLE_CACHE

ENABLE_SOFT_DELETE

ENABLE_QUEUE

```

Bukan.

```

BUILD_ECOMMERCE

```

Semakin kecil capability.

Semakin mudah digunakan ulang.

---

---

## Principle 9

# Composition Over Duplication

Capability besar harus dibentuk dari capability kecil.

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

CREATE_DTO

↓

CREATE_TEST

```

---

---

## Principle 10

# Incremental Understanding

DevForge tidak melakukan scan ulang seluruh project.

Hanya file yang berubah.

```

File Watcher

↓

Parser

↓

Update Graph

↓

Done

```

---

---

## Principle 11

# Architecture Independent

Core Engine tidak mengenal Go.

Tidak mengenal Java.

Tidak mengenal NestJS.

Core hanya mengenal.

```

Entity

Repository

Route

Service

DTO

Migration

Validator

```

Bahasa menerjemahkan konsep tersebut.

---

---

## Principle 12

# Plugin First

Semua fitur besar harus dapat dijadikan plugin.

Contohnya.

```

Go Parser

Nest Parser

Rust Parser

Flutter Generator

Swagger Generator

```

Semuanya plugin.

---

---

## Principle 13

# Learn Through Validation

Capability baru tidak otomatis menjadi Rule.

Pipeline.

```

AI

↓

Implementation

↓

Compile

↓

Test

↓

Lint

↓

Analyzer

↓

Validation

↓

Capability

```

---

---

## Principle 14

# Evidence Over Opinion

Analyzer tidak boleh berdasarkan opini.

Misalnya.

```

Bad Code

```

Tidak boleh.

Harus.

```

Function

385 Lines

Cyclomatic Complexity

57

Rule

PERF-013

```

---

---

## Principle 15

# Fail Safe

Jika DevForge tidak yakin.

Maka.

```

Don't Modify.

```

Lebih baik bertanya daripada salah.

---

---

## Principle 16

# Reversible Operation

Semua perubahan harus dapat dibatalkan.

```

Execution Plan

↓

Diff

↓

Rollback

```

---

---

## Principle 17

# Versioned Capability

Capability harus mempunyai versi.

```

Soft Delete

v1

↓

v2

```

Project lama tetap dapat berjalan.

---

---

## Principle 18

# Stable API Contract

Plugin tidak boleh mengakses internal package.

Semua komunikasi melalui interface resmi.

```

Plugin

↓

Capability API

↓

Core

```

---

---

## Principle 19

# Observability First

Semua pipeline menghasilkan log.

```

Parser

Planner

Generator

Analyzer

Execution Time

Memory

Error

```

Semua dapat ditelusuri.

---

---

## Principle 20

# Security By Default

Generator harus menghasilkan kode yang aman.

Misalnya.

✔ Parameterized Query

✔ Context

✔ Timeout

✔ Prepared Statement

✔ Secure Header

Bukan hanya kode yang berjalan.

---

# Engineering Decision Matrix

| Decision        | Default        |
| --------------- | -------------- |
| Parser          | AST            |
| Generator       | Template + AST |
| Analyzer        | Rule Engine    |
| AI              | Optional       |
| Storage         | SQLite         |
| Diff            | Unified Diff   |
| Source of Truth | Source Code    |
| Language        | Plugin         |
| Rule            | Capability     |
| Planner         | DAG            |
| Output          | Deterministic  |

---

# Consequences

Keuntungan:

- Mudah diuji.
- Hasil konsisten.
- Tidak bergantung AI.
- Dapat berjalan offline.
- Mudah diperluas.

Konsekuensi:

- Core Engine lebih kompleks.
- Membutuhkan desain interface yang baik.
- Rule Engine memerlukan investasi awal yang besar.
- Menambah bahasa baru memerlukan implementasi parser dan generator.

---

# Future Considerations

Prinsip-prinsip ini diharapkan tetap berlaku meskipun:

- bahasa pemrograman baru ditambahkan,
- model AI berubah,
- framework baru muncul,
- plugin bertambah,
- ukuran project mencapai jutaan baris kode.

Apabila ada perubahan yang melanggar salah satu prinsip di atas, maka perubahan tersebut harus melalui RFC baru dan mendapatkan persetujuan arsitektur.

```
