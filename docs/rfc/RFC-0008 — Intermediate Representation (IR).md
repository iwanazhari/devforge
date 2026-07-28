Pertanyaan bagus. Dan saya setuju, istilah **frontend** memang membingungkan karena identik dengan React, Vue, atau UI.

Yang saya maksud sebenarnya adalah **compiler frontend**, bukan frontend aplikasi.

Dalam dunia compiler:

```text
Compiler

Frontend
    ↓
Intermediate Representation (IR)
    ↓
Backend
```

Misalnya LLVM:

```text
C
C++
Rust
Swift
      │
      ▼
LLVM Frontend
      │
      ▼
LLVM IR
      │
      ▼
LLVM Backend
```

Tetapi setelah saya pikir lagi, **untuk DevForge istilah itu tidak tepat**.

Karena target kita bukan membuat compiler, melainkan **Engineering Platform**.

Saya lebih memilih mengganti istilahnya.

---

# Yang lebih cocok

Daripada

```text
frontend/
```

Saya lebih suka

```text
languages/
```

atau

```text
language/
```

Contoh:

```text
packages/

language/
    go/
    typescript/
    java/
    python/
```

Karena isinya memang implementasi bahasa.

---

Atau lebih eksplisit.

```text
packages/

language/

    go/

        parser/

        semantic/

        ir/

    typescript/

    java/
```

Jauh lebih mudah dipahami.

---

## Bahkan saya punya ide yang lebih bagus lagi.

Menurut saya DevForge sebaiknya dibagi berdasarkan **domain**, bukan berdasarkan jenis teknologi.

Misalnya.

```text
packages/

core/

graph/

planner/

capability/

generator/

analyzer/

language/

plugin/

sdk/

storage/

event/

shared/
```

Lalu.

```text
language/

go/

typescript/

java/

rust/
```

---

## Go sendiri isinya

```text
language/

go/

    parser/

    semantic/

    ir/

    formatter/

    resolver/

    analyzer/
```

Karena Go memiliki kebutuhan sendiri.

Misalnya.

- go/ast
- go/parser
- go/types
- go/packages

Semua berada di language/go.

---

# Kenapa tidak parser/go?

Karena nanti parser saja tidak cukup.

Misalnya Go.

```text
Go Source

↓

Parser

↓

AST

↓

Type Checker

↓

Import Resolver

↓

Symbol Resolver

↓

Generic Resolver

↓

Semantic Analyzer

↓

IR Builder
```

Kalau foldernya hanya:

```text
parser/go
```

Nanti akhirnya menjadi:

```text
parser/go/

ast.go

semantic.go

resolver.go

types.go

imports.go

ir.go
```

Isinya akan membengkak.

---

# Saya malah ingin sedikit mengubah arsitektur lagi

Setelah melihat semua RFC yang kita buat, saya merasa ada pemisahan yang lebih bersih.

```text
devforge/

apps/
    cli/
    tui/
    daemon/

packages/
    core/
    planner/
    capability/
    graph/
    analyzer/
    generator/
    language/
    ai/
    plugin/
    storage/
    event/
    sdk/
    shared/

docs/

examples/

plugins/
```

Lalu.

```text
packages/

language/

    go/

        parser/

        semantic/

        resolver/

        ir/

        analyzer/

    typescript/

    java/

    rust/
```

Menurut saya ini jauh lebih scalable.

---

# Bahkan saya ingin mengubah satu konsep besar lagi

Awalnya saya berpikir:

```text
Parser

↓

IR
```

Sekarang saya rasa itu masih kurang.

Saya ingin menjadi:

```text
Language Runtime

        │

        ├── Parser

        ├── Symbol Resolver

        ├── Type Checker

        ├── Semantic Model

        ├── IR Builder

        ├── Language Rules

        └── Formatter
```

Jadi setiap bahasa memiliki **runtime** sendiri.

Core hanya tahu:

```go
type Language interface {
    Parse(...)
    BuildIR(...)
    Analyze(...)
    Generate(...)
}
```
