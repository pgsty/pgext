## Usage

Sources:

- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/README.md)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/pg_hqsphere.control)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/pg_hqsphere--0.1.0.sql)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/LICENSE)

`pg_hqsphere` provides Hamming-distance indexing, binary fingerprints and media inspection through a Rust engine with a C gateway. Distribution 0.2.0 retains extension SQL/control version `0.1.0`. It supports PostgreSQL 14–18, uses a native library, and requires superuser installation. No preload or server restart is specified for first installation.

### Hamming Search

```sql
CREATE EXTENSION pg_hqsphere;
CREATE TABLE media_hashes (id bigint PRIMARY KEY, hash bigint NOT NULL);
CREATE INDEX media_hashes_mih ON media_hashes
    USING gin (hq_mih_tokens(hash) hq_mih_gin_ops);
SELECT id, hq_hamming(hash, 1234567890123456789) AS distance
FROM media_hashes
WHERE hq_mih_tokens(hash) &? hq_mih_probes(1234567890123456789, 7)
  AND hq_hamming(hash, 1234567890123456789) <= 7
ORDER BY distance;
```

`hq_mih_tokens` and `hq_mih_probes` generate candidates for the GIN operator class. Keep the exact `hq_hamming` predicate to eliminate candidates outside the requested radius. Probe radii are limited to 0–15, and wider radii increase candidate work. `hq_simhash(text)` creates a 64-bit text hash.

### Fingerprints and Inspection

```sql
SELECT hq_fingerprint(convert_to('example', 'UTF8'));
SELECT * FROM hq_scan(convert_to('example', 'UTF8'));
```

`hq_fingerprint` returns a 56-byte fingerprint; its optional parallel mode uses Rust worker threads. `hq_d_full`, `hq_d_inv`, `hq_delta_theta` and `hq_energies` expose structural comparisons and components. These similarity fingerprints are not cryptographic integrity proofs.

`hq_scan_media` reports format, dimensions, trailing bytes and spatial/PCM LSB indicators for supported PNG, WebP, BMP, WAV and JPEG inputs. Lossy JPEG/VP8 DCT steganography is outside that spatial analysis. Treat indicators as inspection signals rather than a guarantee that content is harmless or malicious; malformed and unsupported input must be handled by the caller.

### Operations

Indexes use ordinary PostgreSQL GIN maintenance, WAL and MVCC. The extension does not run a background service or supply application data. Keep the native library and versioned SQL from the same release together; the distribution tag alone does not establish a new SQL upgrade path. The project offers an AGPL license and a separate commercial license.
