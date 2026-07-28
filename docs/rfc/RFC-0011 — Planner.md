Setuju. Kita lanjut ke **RFC-0011 — Planner System**. RFC ini hanya mendefinisikan bagaimana **Capability diterjemahkan menjadi Execution Plan dan Task Graph**, sesuai RFC-0006 dan RFC-0007. Planner **tidak menghasilkan kode**.

---

```text
# RFC-0011

Title:
Planner System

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

Planner System bertanggung jawab menerjemahkan Capability menjadi Execution Plan dan Task Graph yang siap dieksekusi oleh Core Engine.

Planner tidak mengubah source code.

Planner tidak menghasilkan file.

Planner hanya menentukan **apa yang harus dilakukan**, bukan **bagaimana melakukannya**.

---

# 2. Background

Capability hanya mendeskripsikan tujuan perubahan.

Contoh.

```text
ADD_FIELD
```

Planner bertugas mengubah Capability tersebut menjadi daftar pekerjaan yang dapat dieksekusi secara terstruktur.

---

# 3. Responsibilities

Planner bertanggung jawab untuk:

- Menerima Capability.
- Membaca Project Graph.
- Menentukan object yang terdampak.
- Menyusun Execution Plan.
- Menyusun Task Graph.
- Memastikan dependency antar Task.

Planner tidak bertanggung jawab untuk:

- Generate source code.
- Menulis file.
- Formatting.
- Analisis kualitas kode.
- Berinteraksi dengan AI.

---

# 4. Input

Planner menerima:

```text
Capability

+

Project Graph

+

Current IR
```

---

# 5. Output

Planner menghasilkan.

```text
Execution Plan

↓

Task Graph
```

Output ini diteruskan ke tahap eksekusi.

---

# 6. Planning Workflow

```text
Capability

↓

Validate

↓

Read Graph

↓

Impact Analysis

↓

Build Execution Plan

↓

Expand Tasks

↓

Resolve Dependencies

↓

Task Graph
```

---

# 7. Execution Plan

Execution Plan mendeskripsikan perubahan pada level tinggi.

Contoh.

```yaml
capability: ADD_FIELD

target: User

field:
  name: phone
  type: string
```

Execution Plan belum berisi langkah implementasi.

---

# 8. Impact Analysis

Planner menggunakan Project Graph untuk menentukan dampak perubahan.

Contoh.

```text
User

↓

Repository

↓

Service

↓

Handler

↓

Route
```

Object yang terdampak dimasukkan ke dalam Execution Plan.

---

# 9. Task Expansion

Execution Plan dipecah menjadi Task yang lebih kecil.

Contoh.

```text
Update Entity

↓

Update DTO

↓

Update Validator

↓

Update Repository

↓

Update Documentation
```

Task harus bersifat atomic.

---

# 10. Task Dependency

Planner menentukan urutan Task.

Contoh.

```text
Update Entity
      │
      ▼
Update Repository
      │
      ▼
Update Service
```

Task yang tidak saling bergantung dapat dijalankan secara paralel.

---

# 11. Validation

Sebelum Execution Plan dinyatakan valid.

Planner harus memastikan:

- Target object tersedia.
- Capability dapat diterapkan.
- Dependency terpenuhi.
- Tidak ada konflik yang diketahui.

Apabila validasi gagal.

Planning dihentikan.

---

# 12. Conflict Detection

Planner harus mendeteksi konflik.

Contoh.

```text
ADD_FIELD

↓

Field sudah ada
```

atau

```text
REMOVE_ENTITY

↓

Masih digunakan object lain
```

Planner melaporkan konflik kepada Core Engine.

---

# 13. Idempotency

Planning terhadap project yang sama dan input yang sama harus menghasilkan Execution Plan yang sama.

Planner tidak boleh menghasilkan hasil berbeda untuk kondisi yang identik.

---

# 14. Deterministic Behavior

Planner tidak boleh bergantung pada:

- Waktu.
- Random number.
- Urutan file.
- Faktor eksternal.

Output harus selalu konsisten.

---

# 15. Error Handling

Jika Planner gagal.

- Tidak ada Execution Plan yang dibuat.
- Tidak ada Task Graph yang dibuat.
- Core Engine menghentikan pipeline.

Source code tidak boleh berubah.

---

# 16. Logging

Planner mencatat:

- Capability.
- Target.
- Jumlah object terdampak.
- Jumlah Task.
- Waktu planning.
- Status planning.

---

# 17. Extensibility

Capability baru dapat menambahkan aturan planning tanpa mengubah Core Engine.

Planner menggunakan Capability Registry untuk memperoleh aturan tersebut.

---

# 18. Consequences

Keuntungan.

- Planning terpisah dari proses generate kode.
- Dampak perubahan dapat diketahui sebelum eksekusi.
- Task dapat dioptimalkan dan diparalelkan.

Konsekuensi.

- Planner bergantung pada Project Graph yang valid.
- Kualitas Execution Plan bergantung pada kualitas Capability.

---

# 19. Alternatives Considered

### Generator menentukan sendiri langkah perubahan

Ditolak.

Alasan.

Generator seharusnya hanya menjalankan Task yang telah direncanakan.

---

### Langsung mengubah source code setelah Capability diterima

Ditolak.

Alasan.

Tidak ada kesempatan untuk melakukan validasi, preview, atau approval.

---

# 20. References

- RFC-0005 Platform Architecture
- RFC-0006 Core Execution Model
- RFC-0007 Capability System
- RFC-0008 Intermediate Representation
- RFC-0009 Project Graph
- RFC-0010 Language Parser System

````

---

## Status saat ini

Fondasi DevForge yang sudah kita definisikan:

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
````

Pada **RFC-0012** kita akan mulai mendefinisikan **Generator System**, yaitu komponen yang menerima **Task Graph** dari Planner dan menghasilkan perubahan source code dalam bentuk **Unified Diff**, sesuai dengan workflow yang telah kita sepakati.
