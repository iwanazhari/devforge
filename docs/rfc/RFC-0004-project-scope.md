Saya setuju dengan perubahan urutan ini. **RFC-0004 mungkin terlihat membosankan, tetapi menurut saya ini akan menjadi salah satu dokumen yang paling sering dibuka selama pengembangan.**

Proyek seperti Kubernetes, Terraform, dan Docker memiliki istilah-istilah yang sangat jelas. DevForge juga harus begitu.

---

# RFC-0004

```md
# RFC-0004

Title:
Terminology & Ubiquitous Language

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

Dokumen ini mendefinisikan seluruh istilah resmi yang digunakan dalam DevForge.

Seluruh source code, dokumentasi, plugin, AI, RFC, dan API wajib menggunakan terminologi pada dokumen ini.

Tidak boleh ada dua istilah yang memiliki arti sama.

Tidak boleh satu istilah memiliki dua arti berbeda.

---

# 2. Why

Misalnya seseorang berkata

> "Module"

Apakah maksudnya

- Folder?
- Go Module?
- Business Module?
- Plugin?

Harus jelas.

Karena itu DevForge memiliki Ubiquitous Language.

---

# 3. Core Terminology

---

## Project

Definisi

> Sekumpulan source code yang dianalisis oleh DevForge.

Contoh

```text
Inventory Service

Payment API

ERP Backend
```

---

## Workspace

Root directory tempat DevForge bekerja.

Contoh

```text
workspace/

inventory/

payment/

shared/
```

Workspace dapat memiliki beberapa Project.

---

## Module

Unit business terbesar dalam project.

Contoh

```text
User

Order

Product

Inventory

Payment
```

Module bukan folder.

Module adalah konsep domain.

---

## Entity

Representasi data utama.

Contoh

```text
User

Product

Order

Invoice
```

Entity bersifat language-independent.

---

## Value Object

Objek tanpa identitas.

Contoh

```text
Money

Address

Coordinate

Dimension
```

---

## Aggregate

Sekumpulan Entity yang diperlakukan sebagai satu kesatuan.

Contoh

```text
Order

↓

Order Item

↓

Shipment

↓

Payment
```

---

## Service

Tempat business logic.

Bukan HTTP Service.

Bukan Microservice.

---

## Repository

Abstraksi akses data.

Tidak bergantung database tertentu.

---

## DTO

Object untuk transfer data.

Bukan Entity.

---

## Route

Definisi endpoint.

Tidak bergantung framework.

---

## Handler

Adapter yang menerima request.

---

## Middleware

Komponen yang berada di antara request dan handler.

---

## Migration

Perubahan struktur storage.

---

## Validator

Aturan validasi input.

---

## Event

Peristiwa yang terjadi.

Contoh

```text
OrderCreated

PaymentSuccess

InventoryReserved
```

---

## Command

Operasi yang mengubah state.

---

## Query

Operasi yang hanya membaca.

---

# 4. DevForge Specific Terms

---

## Capability ⭐

Capability adalah kemampuan yang dimiliki DevForge.

Contoh

```text
CREATE_MODULE

ADD_FIELD

ENABLE_CACHE

ENABLE_QUEUE

ENABLE_SWAGGER
```

Capability tidak bergantung bahasa.

Capability adalah konsep.

---

## Operation

Satu aksi atomik.

Misalnya.

```text
ADD_FIELD

REMOVE_FIELD

RENAME_FIELD
```

Operation selalu atomic.

---

## Execution Plan ⭐

Rencana perubahan yang dihasilkan AI atau CLI.

Contoh.

```yaml
operations:
  - ADD_FIELD

  - ENABLE_CACHE

  - GENERATE_TEST
```

Execution Plan bukan source code.

Execution Plan bukan file.

---

## Planner ⭐

Komponen yang mengubah Execution Plan menjadi Task Graph.

---

## Task

Satu pekerjaan yang akan dieksekusi.

Misalnya.

```text
Generate DTO

Generate Repository

Generate Migration
```

---

## Pipeline

Urutan Task.

---

## Rule

Aturan engineering.

Contoh.

```text
ADD_FIELD

↓

Update DTO

↓

Migration

↓

Swagger
```

Rule bukan AI Prompt.

---

## Generator

Komponen yang menghasilkan source code.

---

## Parser

Komponen yang membaca source code.

---

## Analyzer

Komponen yang menemukan issue.

---

## Transformer

Komponen yang mengubah AST.

---

## Formatter

Komponen yang merapikan source code.

---

## Project Graph ⭐

Graph yang menggambarkan hubungan seluruh project.

Node

```text
Entity

Route

Repository

Service
```

Edge

```text
Import

Call

Dependency

Reference
```

---

## Dependency Graph

Hubungan antar object.

---

## Symbol

Semua identifier.

Contoh.

```text
Struct

Function

Variable

Constant

Type
```

---

## IR (Intermediate Representation)

Representasi internal DevForge.

Tidak bergantung bahasa.

Contoh.

```text
Entity

↓

Fields

↓

Relation
```

---

## Snapshot

Keadaan project pada waktu tertentu.

---

## Index

Metadata hasil parsing.

---

## Cache

Data sementara.

Boleh dihapus.

---

## Watcher

Komponen yang memonitor perubahan file.

---

## Registry

Tempat seluruh Capability didaftarkan.

---

## Plugin

Komponen yang memperluas kemampuan DevForge.

Plugin dapat berupa.

```text
Parser

Generator

Analyzer

Rule

Formatter
```

---

## Provider

Implementasi dari suatu interface.

Misalnya.

```text
Go Parser

Rust Parser

Nest Generator
```

---

## Adapter

Penghubung sistem eksternal.

---

## Connector

Komunikasi dengan service luar.

---

## Diff

Representasi perubahan source code.

---

## Unified Diff

Format perubahan standar sebelum Apply.

---

## Apply

Menulis perubahan ke filesystem.

---

## Rollback

Mengembalikan perubahan.

---

## Validation

Proses memastikan perubahan aman.

---

## Proposal

Perubahan yang belum diterapkan.

---

## Issue

Masalah yang ditemukan Analyzer.

---

## Finding

Hasil analisis.

---

## Severity

Tingkat prioritas.

```text
Info

Low

Medium

High

Critical
```

---

## Diagnostic

Penjelasan lengkap Issue.

---

## Recommendation

Saran perbaikan.

---

# 5. AI Terminology

---

## Intent

Apa yang diinginkan developer.

Misalnya.

```text
Tambahkan Pagination
```

---

## Context

Informasi project.

---

## Prompt

Instruksi ke AI.

Tidak pernah disimpan sebagai Rule.

---

## Response

Jawaban AI.

---

## Explanation

Penjelasan AI.

---

## Proposal

Rencana AI.

---

## Review

Evaluasi AI.

---

# 6. Reserved Words

Istilah berikut memiliki arti khusus dan tidak boleh digunakan untuk tujuan lain.

```text
Capability

Operation

Planner

Generator

Analyzer

Execution Plan

Project Graph

IR

Snapshot

Registry

Plugin
```

---

# 7. Naming Convention

Semua istilah internal menggunakan PascalCase.

Contoh.

```text
ExecutionPlan

ProjectGraph

CapabilityRegistry

TaskPipeline
```

Nama Capability menggunakan UPPER_SNAKE_CASE.

```text
ADD_FIELD

CREATE_MODULE

ENABLE_CACHE
```

Plugin menggunakan kebab-case.

```text
go-parser

nestjs-generator

swagger-plugin
```

---

# 8. Design Rule

Setiap fitur baru wajib menggunakan istilah resmi pada dokumen ini.

Apabila muncul istilah baru maka RFC ini harus diperbarui.

Tidak boleh membuat sinonim.

Contoh.

❌

Action

Task

Job

Work

Semuanya dipakai bergantian.

Harus satu.

Misalnya.

✔

Task

Selesai.

---
