# RFC-0016: Configuration System

| Field | Value |
|-------|-------|
| Nomor | RFC-0016 |
| Judul | Configuration System |
| Status | Accepted |
| Author | Principal Software Architect |
| Tanggal | 2026-07-28 |

---

# 1. Purpose

RFC ini mendefinisikan mekanisme konfigurasi untuk seluruh komponen DevForge. Configuration System bertanggung jawab mengelola, memvalidasi, dan menyediakan konfigurasi kepada seluruh komponen platform.

Configuration System bukan plugin. Configuration System bukan execution engine. Configuration System tidak melakukan transformasi source code. Configuration System hanya menyediakan konfigurasi yang dibutuhkan oleh komponen lain.

---

# 2. Background

RFC sebelumnya telah mendefinisikan:

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0008: Intermediate Representation
- RFC-0009: Project Graph
- RFC-0010: Language Parser
- RFC-0011: Planner
- RFC-0012: Generator
- RFC-0013: Analyzer
- RFC-0014: Apply System
- RFC-0015: Plugin System

DevForge memerlukan mekanisme konfigurasi yang terstandarisasi untuk:

- Mengelola konfigurasi platform
- Mengelola konfigurasi project
- Mengelola konfigurasi plugin
- Mengelola preferensi pengguna
- Menyediakan default values

---

# 3. Responsibilities

## 3.1 Configuration System Bertanggung Jawab

- Menyimpan konfigurasi dalam format yang terstandarisasi
- Memvalidasi konfigurasi sebelum digunakan
- Menyediakan default values untuk konfigurasi yang tidak didefinisikan
- Menyatukan konfigurasi dari berbagai sumber
- Memberikan akses konfigurasi kepada komponen lain

## 3.2 Configuration System Tidak Bertanggung Jawab

- Menjalankan pipeline
- Melakukan parsing source code
- Melakukan planning
- Melakukan generation
- Melakukan analysis
- Mengubah source code

---

# 4. Configuration Levels

DevForge memiliki empat level konfigurasi yang berlaku secara hierarkis.

```
Global Configuration
    ↓
User Configuration
    ↓
Project Configuration
    ↓
Local Override
```

Konfigurasi pada level yang lebih rendah meng-override konfigurasi pada level yang lebih tinggi.

---

# 5. Global Configuration

Global Configuration berlaku untuk seluruh instalasi DevForge pada mesin pengguna.

## 5.1 Lokasi

Global Configuration disimpan pada lokasi standar yang ditentukan oleh sistem operasi:

- Linux: `~/.config/devforge/config.yaml`
- macOS: `~/Library/Application Support/devforge/config.yaml`
- Windows: `%APPDATA%\devforge\config.yaml`

## 5.2 Konten

Global Configuration berisi:

| Field | Tipe | Keterangan |
|-------|------|------------|
| version | String | Versi format konfigurasi |
| plugin_directories | Array | Lokasi plugin global |
| default_language | String | Bahasa default project |
| log_level | Enum | Level logging (`debug`, `info`, `warn`, `error`) |
| telemetry | Boolean | Aktifkan telemetry |
| update_channel | Enum | Channel update (`stable`, `beta`, `nightly`) |

---

# 6. User Configuration

User Configuration berlaku untuk satu pengguna pada satu mesin.

## 6.1 Lokasi

User Configuration disimpan pada lokasi yang sama dengan Global Configuration, pada file terpisah:

- `~/.config/devforge/user.yaml`

## 6.2 Konten

User Configuration berisi:

| Field | Tipe | Keterangan |
|-------|------|------------|
| name | String | Nama pengguna |
| email | String | Email pengguna |
| editor | String | Editor favorit |
| theme | String | Theme TUI |
| aliases | Map | Alias command |
| capabilities | Array | Capability favorit |

---

# 7. Project Configuration

Project Configuration berlaku untuk satu project.

## 7.1 Lokasi

Project Configuration disimpan di root project:

- `devforge.yaml`

## 7.2 Konten

Project Configuration berisi:

| Field | Tipe | Keterangan |
|-------|------|------------|
| name | String | Nama project |
| version | String | Versi project |
| language | String | Bahasa utama |
| framework | String | Framework yang digunakan |
| plugins | Array | Plugin yang dibutuhkan project |
| capabilities | Array | Capability yang diaktifkan |
| generator | Object | Konfigurasi generator |
| analyzer | Object | Konfigurasi analyzer |
| ignore | Array | File/direktori yang diabaikan |

## 7.3 Contoh

```yaml
name: my-api
version: 1.0.0
language: go
framework: gin
plugins:
  - name: devforge-go
    version: ">=1.0.0"
  - name: devforge-swagger
    version: ">=1.0.0"
capabilities:
  - ADD_FIELD
  - CREATE_ENDPOINT
  - GENERATE_SWAGGER
generator:
  indent: 4
  line_ending: lf
analyzer:
  strict: true
  rules:
    - no-unused-imports
    - no-error-ignored
ignore:
  - vendor/
  - node_modules/
  - .git/
```

---

# 8. Local Override

Local Override memungkinkan pengembang menimpa konfigurasi project tanpa mengubah file `devforge.yaml`.

## 8.1 Lokasi

Local Override disimpan di:

- `devforge.local.yaml`

## 8.2 Penggunaan

Local Override digunakan untuk:

- Konfigurasi personal yang tidak boleh dikomit
- Override setting untuk mesin development tertentu
- Test configuration

## 8.3 Git Ignore

File `devforge.local.yaml` harus dimasukkan ke dalam `.gitignore`.

---

# 9. Configuration Merge

Configuration System melakukan merge konfigurasi dari seluruh level.

## 9.1 Urutan Merge

```
Global Configuration
    ↓
User Configuration
    ↓
Project Configuration
    ↓
Local Override
```

## 9.2 Aturan Merge

- Konfigurasi pada level yang lebih rendah meng-override level yang lebih tinggi
- Array digabungkan (concatenated)
- Object di-merge secara recursive
- Nilai `null` tidak meng-override nilai sebelumnya

---

# 10. Configuration Schema

Configuration System menggunakan schema untuk memvalidasi konfigurasi.

## 10.1 Schema Definition

Schema didefinisikan menggunakan format JSON Schema.

## 10.2 Validation

Configuration System memvalidasi konfigurasi terhadap schema sebelum konfigurasi digunakan.

## 10.3 Error Handling

Jika konfigurasi tidak valid:

1. Configuration System mencatat error dalam log
2. Configuration System mengembalikan error ke caller
3. Komponen yang meminta konfigurasi menggunakan default values

---

# 11. Default Values

Configuration System menyediakan default values untuk seluruh konfigurasi.

## 11.1 Default Values Definition

Default values didefinisikan dalam schema konfigurasi.

## 11.2 Penggunaan

Jika konfigurasi tidak didefinisikan, Configuration System menggunakan default values.

## 11.3 Contoh Default Values

```yaml
version: "1.0"
log_level: info
telemetry: false
update_channel: stable
generator:
  indent: 2
  line_ending: lf
analyzer:
  strict: false
```

---

# 12. Configuration Access

Configuration System menyediakan interface untuk mengakses konfigurasi.

## 12.1 Interface

```go
type Configuration interface {
    Get(key string) (interface{}, error)
    GetOrDefault(key string, defaultValue interface{}) interface{}
    Set(key string, value interface{}) error
    Has(key string) bool
    Keys() []string
    Sub(key string) (Configuration, error)
}
```

## 12.2 Key Format

Key menggunakan dot notation untuk akses nested value.

Contoh:

- `generator.indent`
- `analyzer.strict`
- `plugins`

---

# 13. Configuration Watch

Configuration System mendukung pemantauan perubahan konfigurasi.

## 13.1 Mekanisme

Configuration System memantau perubahan pada file konfigurasi.

## 13.2 Event

Ketika konfigurasi berubah, Configuration System mengemit event:

```text
ConfigurationChanged
```

## 13.3 Consumer

Komponen yang membutuhkan konfigurasi terbaru dapat mendengarkan event ini.

---

# 14. Plugin Configuration

Plugin memiliki konfigurasi tersendiri yang dikelola oleh Configuration System.

## 14.1 Lokasi

Konfigurasi plugin disimpan dalam Project Configuration:

```yaml
plugins:
  - name: devforge-go
    version: ">=1.0.0"
    config:
      module_path: github.com/example/myapp
      generate_docs: true
```

## 14.2 Akses

Plugin mengakses konfigurasinya melalui Configuration System dengan prefix nama plugin.

---

# 15. Configuration Migration

Configuration System mendukung migrasi konfigurasi antar versi.

## 15.1 Mekanisme

Configuration System memiliki migrator yang mentransformasi konfigurasi lama ke format baru.

## 15.2 Versioning

Konfigurasi memiliki versi yang meningkat setiap kali format berubah.

## 15.3 Backward Compatibility

Configuration System mendukung backward compatibility selama minimal dua versi.

---

# 16. Configuration Export

Configuration System mendukung export konfigurasi.

## 16.1 Export Format

Konfigurasi dapat diekspor dalam format:

- YAML
- JSON
- TOML

## 16.2 Penggunaan

Export digunakan untuk:

- Backup konfigurasi
- Sharing konfigurasi
- Debugging

---

# 17. Configuration Import

Configuration System mendukung import konfigurasi.

## 17.1 Import Format

Konfigurasi dapat diimpor dari format:

- YAML
- JSON
- TOML

## 17.2 Validation

Konfigurasi yang diimpor harus valid terhadap schema sebelum digunakan.

---

# 18. Error Handling

## 18.1 Error Codes

| Code | Keterangan |
|------|------------|
| CONFIG-001 | File konfigurasi tidak ditemukan |
| CONFIG-002 | File konfigurasi tidak valid |
| CONFIG-003 | Schema validation gagal |
| CONFIG-004 | Tipe data tidak sesuai |
| CONFIG-005 | Required field tidak ada |
| CONFIG-006 | Migrasi gagal |

## 18.2 Recovery

Jika konfigurasi gagal dimuat:

1. Configuration System menggunakan default values
2. Configuration System mencatat error dalam log
3. Configuration System melanjutkan operasi

---

# 19. Logging

Configuration System mencatat:

| Field | Keterangan |
|-------|------------|
| Config Load | Waktu muat konfigurasi |
| Config Source | Sumber konfigurasi yang dimuat |
| Validation Status | Status validasi |
| Override | Konfigurasi yang di-override |
| Default Used | Default values yang digunakan |

---

# 20. Performance

## 20.1 Caching

Configuration System melakukan caching konfigurasi setelah dimuat pertama kali.

## 20.2 Lazy Loading

Configuration System melakukan lazy loading untuk konfigurasi yang belum dibutuhkan.

## 20.3 Memory Usage

Configuration System harus menggunakan memory secara efisien. Konfigurasi tidak boleh menghabiskan memory secara berlebihan.

---

# 21. Security

## 21.1 Sensitive Data

Configuration System tidak boleh menyimpan sensitive data dalam konfigurasi.

## 21.2 Environment Variables

Sensitive data harus menggunakan environment variables.

## 21.3 Encryption

Configuration System mendukung enkripsi untuk konfigurasi yang sensitif.

---

# 22. Consequences

## 22.1 Keuntungan

- Standarisasi konfigurasi untuk seluruh komponen
- Hierarki konfigurasi yang jelas
- Validasi konfigurasi sebelum digunakan
- Default values untuk konfigurasi yang tidak didefinisikan
- Mendukung multiple format (YAML, JSON, TOML)

## 22.2 Konsekuensi

- Membutuhkan schema definition untuk validasi
- Membutuhkan migrator untuk perubahan format
- Membutuhkan caching untuk performa

---

# 23. Alternatives Considered

## 23.1 Menggunakan Environment Variables Saja

Seluruh konfigurasi menggunakan environment variables tanpa file konfigurasi.

Ditolak. Environment variables tidak mendukung konfigurasi kompleks seperti nested object. Environment variables sulit dikelola untuk konfigurasi project yang kompleks.

## 23.2 Menggunakan Database

Konfigurasi disimpan dalam database.

Ditolak. Database membutuhkan service tambahan. Konfigurasi harus dapat diakses tanpa service tambahan. File-based configuration lebih portabel dan mudah di-version control.

---

# 24. References

- RFC-0005: Platform Architecture
- RFC-0006: Core Execution Model
- RFC-0007: Capability System
- RFC-0015: Plugin System

---

# 25. Future Discussion

Diskusi lebih lanjut mengenai:

- Configuration encryption
- Remote configuration
- Configuration synchronization
- Configuration marketplace
