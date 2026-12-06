## Usage

Sources:


- [README.md](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/README.md)
- [xxhash.control](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash.control)
- [xxhash--0.1.0.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.1.0.sql)
- [xxhash--0.0.1--0.0.2.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.0.1--0.0.2.sql)
- [xxhash--0.0.2--0.1.0.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.0.2--0.1.0.sql)
- [CHANGELOG.md](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/CHANGELOG.md)
- [LICENSE](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/LICENSE)

This documents upstream source version 0.1.0; a published 0.1.0 release was not found in this review, and the catalog's available packages remain at 0.0.1. The extension supports PostgreSQL 14–19, is relocatable, requires a superuser to enable, and needs no preload or restart.

```sql
CREATE EXTENSION xxhash;
SELECT xxh32('https://example.com'::text);
SELECT xxh3_64('foo'::text, 42);
SELECT encode(xxh3_64b(decode('00ff10', 'hex')), 'hex');
SELECT xxh3_128_secret('foo'::text, repeat('s', 136)::bytea);
```

### Functions and representation

The four variants are `xxh32`, `xxh64`, `xxh3_64`, and `xxh3_128`; `xxh128` aliases the last. Each accepts text or `bytea`, with an optional bigint seed. Text is hashed as bytes in the server encoding; `bytea` preserves arbitrary binary input including NUL bytes. Unseeded calls use seed 0.

Names without a `b` suffix return lowercase hexadecimal text of 8, 16, 16, or 32 characters respectively. `xxh32b`, `xxh64b`, `xxh3_64b`, `xxh3_128b`, and alias `xxh128b` return canonical big-endian `bytea` values. Every function is immutable, strict and parallel safe.

XXH32 seeds must be 0–4294967295. Other variants accept any bigint; negative values represent a two's-complement 64-bit seed. `xxh3_64_secret`, `xxh3_64b_secret`, `xxh3_128_secret`, and `xxh3_128b_secret` accept a caller-supplied secret of at least 136 bytes, independently of seed-based hashing. Shorter secrets and out-of-range XXH32 seeds raise errors.

### Upgrade and limits

After the 0.1.0 library and SQL files are installed, the supplied chain upgrades 0.0.1 through 0.0.2 to 0.1.0. This source version fixes a per-call memory leak and noncanonical 128-bit binary output on big-endian systems. Review stored hash values and dependent indexes when moving from an affected build. It also removes the bundled GPL helper header; the extension code remains MIT and the bundled xxHash library BSD-2-Clause.

```sql
ALTER EXTENSION xxhash UPDATE TO '0.1.0';
```

xxHash is noncryptographic. Seeds and secrets do not make it suitable for password storage, signatures, or adversarial integrity checks.
