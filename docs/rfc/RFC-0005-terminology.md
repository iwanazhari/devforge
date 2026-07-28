Saya justru **sangat setuju** dengan arah ini. Tetapi sebelum saya menulis RFC-0005, saya ingin mengubah sedikit pendekatan.

Sampai RFC-0004 kita masih berpikir seperti membuat **tool**.

Mulai RFC-0005 kita harus mulai berpikir seperti membuat **Operating System**.

Karena menurut saya DevForge sudah terlalu besar jika hanya disebut CLI.

---

# RFC-0005

```text
RFC-0005

Title:
Platform Architecture

Status:
Accepted

Version:
1.0

Created:
2026-07-28
```

---

# 1. Purpose

RFC ini mendefinisikan arsitektur keseluruhan Platform DevForge.

Dokumen ini menjadi acuan seluruh implementasi.

Seluruh package, plugin, AI, parser, analyzer, generator, CLI, TUI, VSCode Extension dan Dashboard wajib mengikuti arsitektur ini.

---

# 2. Architecture Philosophy

DevForge menggunakan arsitektur **Layered + Modular + Event-Driven**.

Setiap komponen hanya memiliki satu tanggung jawab.

Tidak ada komponen yang boleh mengetahui implementasi internal komponen lain.

---

# 3. Platform Overview

```text
                   Developer
                        │
        ┌───────────────┼────────────────┐
        │               │                │
      CLI             TUI          VSCode Extension
        │               │                │
        └───────────────┼────────────────┘
                        │
                DevForge Gateway API
                        │
        ┌───────────────┼────────────────┐
        │               │                │
    Core Engine      AI Runtime      Plugin Runtime
        │               │                │
        └───────────────┼────────────────┘
                        │
        Parser │ Planner │ Generator │ Analyzer
                        │
                Project Graph Engine
                        │
                    File System
```

Perhatikan.

**Semua UI menggunakan Core yang sama.**

---

# 4. Platform Layers

Saya membagi DevForge menjadi **7 layer**.

```text
Layer 1

Presentation
```

Berisi

- CLI
- TUI
- VSCode
- Dashboard

---

```text
Layer 2

Gateway
```

Berisi.

- Session
- Permission
- Request Dispatcher
- Progress
- Notification

Gateway hanya menerima request.

Tidak ada business logic.

---

```text
Layer 3

Core Engine
```

Ini adalah jantung DevForge.

Core Engine mengatur seluruh pipeline.

Core tidak tahu Go.

Core tidak tahu AI.

Core hanya menjalankan workflow.

---

```text
Layer 4

Execution Engine
```

Berisi.

```text
Planner

Scheduler

Task Runner

Conflict Resolver

Rollback

Execution Pipeline
```

Semua perubahan dijalankan di sini.

---

```text
Layer 5

Capability Runtime
```

Berisi.

```text
Rule Registry

Capability Registry

Plugin Registry

Generator Registry

Parser Registry

Analyzer Registry
```

Semua kemampuan DevForge berasal dari sini.

---

```text
Layer 6

Knowledge Layer
```

Berisi.

```text
Project Graph

Dependency Graph

IR

Index

Snapshot

History
```

Layer ini menyimpan "pemahaman" DevForge terhadap project.

---

```text
Layer 7

Infrastructure
```

Berisi.

```text
Filesystem

SQLite

Git

Network

Watcher

Cache
```

---

# 5. Core Engine

Core Engine tidak memiliki logika engineering.

Core hanya menjalankan lifecycle.

```text
Request

↓

Planning

↓

Validation

↓

Execution

↓

Verification

↓

Diff

↓

Approval

↓

Apply
```

Semua pipeline melalui Core.

---

# 6. AI Runtime

AI bukan bagian dari Core.

AI hanyalah Plugin.

```text
Developer

↓

AI Runtime

↓

Execution Plan

↓

Core Engine
```

Jika AI dimatikan.

Core tetap berjalan.

---

# 7. Plugin Runtime

Semua plugin berada di luar Core.

```text
Go Parser

NestJS Parser

Java Parser

↓

Plugin Runtime

↓

Core
```

Core tidak tahu implementasinya.

---

# 8. Project Graph Engine

Menurut saya ini adalah aset terbesar DevForge.

```text
Source Code

↓

Parser

↓

AST

↓

Graph Builder

↓

Project Graph
```

Semua analyzer.

Semua AI.

Semua planner.

Menggunakan Graph ini.

---

# 9. Execution Pipeline

Saya membayangkan pipeline seperti compiler modern.

```text
Request

↓

Intent

↓

Capability Resolver

↓

Execution Plan

↓

Planner

↓

Task Graph

↓

Validator

↓

Generator

↓

Formatter

↓

Analyzer

↓

Unified Diff

↓

Approval

↓

Apply
```

Perhatikan.

Tidak ada AI.

AI berada sebelum pipeline.

---

# 10. AI Pipeline

AI hanya membantu.

```text
Developer

↓

Prompt

↓

Intent Detection

↓

Capability Selection

↓

Execution Plan

↓

Core
```

Jika capability tidak ditemukan.

```text
Developer

↓

AI

↓

Implementation Proposal

↓

Developer

↓

Approval

↓

Experimental Capability
```

---

# 11. Internal Communication

Saya tidak ingin package saling memanggil.

Saya ingin semuanya melalui Event Bus.

Misalnya.

```text
Parser

↓

Event

↓

Graph Updated
```

Analyzer mendengar.

```text
Graph Updated

↓

Run Analysis
```

Generator mendengar.

```text
Execution Completed

↓

Generate Docs
```

Ini membuat coupling rendah.

---

# 12. Package Dependency

Yang saya inginkan.

```text
Presentation

↓

Gateway

↓

Core

↓

Execution

↓

Registry

↓

Infrastructure
```

Tidak boleh.

```text
Generator

↓

CLI
```

atau.

```text
Analyzer

↓

VSCode
```

Tidak boleh.

---

# 13. Core Contract

Semua komponen hanya mengenal interface.

Misalnya.

```go
type Parser interface{}

type Generator interface{}

type Analyzer interface{}

type Capability interface{}

type Planner interface{}
```

Tidak ada package yang mengakses implementasi langsung.

---

# 14. Scalability

Platform harus mampu.

```text
1 File

↓

100 File

↓

100.000 File

↓

1.000.000 File
```

Tanpa mengubah arsitektur.

---

# 15. Future Extension

Platform harus memungkinkan.

```text
Mobile UI

↓

Web Dashboard

↓

Remote Daemon

↓

Cloud Execution

↓

Team Collaboration
```

Tanpa mengubah Core.

---

# 16. Architecture Rules

Tidak boleh.

❌ Parser memanggil AI

❌ Generator memanggil Parser

❌ Plugin memanggil SQLite

❌ AI mengubah File

❌ Analyzer mengubah Source Code

Yang boleh.

✔ Core mengatur semuanya.

---

# 17. Final Architecture

```text
                     Developer
                          │
     ┌────────────────────┼────────────────────┐
     │                    │                    │
    CLI                  TUI               VSCode
     │                    │                    │
     └────────────────────┼────────────────────┘
                          │
                   Gateway / Session
                          │
                     Core Engine
                          │
               Execution Pipeline
                          │
       ┌──────────┬────────┼──────────┬─────────┐
       │          │        │          │         │
    Parser     Planner  Generator  Analyzer   AI
       │          │        │          │         │
       └──────────┴────────┼──────────┴─────────┘
                          │
                  Project Graph Engine
                          │
                   Plugin Runtime
                          │
                     Infrastructure
                          │
                    File System / Git
```

---

# Saya ingin mengubah satu keputusan besar

Dari semua diskusi kita, saya melihat **Core Engine mulai terlalu gemuk**. Ini akan menjadi masalah dalam 1–2 tahun.

Saya mengusulkan perubahan besar sebelum kita menulis kode.

## Core Engine jangan melakukan pekerjaan.

Core Engine hanya menjadi **Orchestrator**.

Artinya:

```text
Core Engine
      │
      ├── Request Router
      ├── Lifecycle Manager
      ├── Event Bus
      ├── Pipeline Scheduler
      ├── Transaction Manager
      └── Service Registry
```

Sedangkan pekerjaan sebenarnya dilakukan oleh layanan-layanan terpisah:

```text
Parser Service

Planner Service

Generator Service

Analyzer Service

Capability Service

Project Graph Service

AI Service
```

Ini memberi beberapa keuntungan besar:

- Core Engine tetap kecil dan stabil.
- Menambah parser atau generator baru tidak mengubah Core.
- Mudah melakukan pengujian tiap layanan secara terpisah.
- Di masa depan, layanan tertentu bahkan bisa dipindahkan menjadi proses terpisah (misalnya Graph Service atau AI Service) tanpa mengubah kontrak internal.

#
