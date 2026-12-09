## Usage

Sources:

- [README.md](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/README.md)
- [pg_argon_matrix.control](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/pg_argon_matrix.control)
- [Cargo.toml](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/Cargo.toml)
- [lib.rs](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/src/lib.rs)
- [LICENSE-MIT](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/LICENSE-MIT)

Runs Argon Matrix detection rules over JSON documents in PostgreSQL.

### Enable and Use

```sql
CREATE EXTENSION pg_argon_matrix;
SELECT am_version();
```

Install using the source recipe for PostgreSQL 16. Cargo also declares build features for 13–18. `am_match` tests whether a ruleset matches a JSON document, and `am_scan` returns the detections. Each backend caches rule compilation. Restrict access to the rule and document inputs according to their sensitivity.
