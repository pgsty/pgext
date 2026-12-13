## Usage

Sources:

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/README.md)
- [tidrangescan.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan.control)
- [tidrangescan--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan--1.0.sql)
- [tidrangescan.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan.cpp)

`tidrangescan` 1.0 adds an openGauss custom scan provider for inequality conditions on a table's `ctid` system column. It depends on the openGauss extensible-operator interface; this catalog entry does not assert upstream PostgreSQL compatibility.

### Enable and Inspect a Plan

Install matching kernel/module files and create the extension as a privileged operator. Add `tidrangescan` to the existing `shared_preload_libraries` list, preserving other entries, and restart the database server.

```sql
CREATE EXTENSION tidrangescan;
CREATE TABLE tid_demo(id integer);
INSERT INTO tid_demo SELECT generate_series(1,10000);
EXPLAIN (COSTS OFF)
SELECT * FROM tid_demo WHERE ctid >= '(10,0)'::tid;
```

The upstream example uses this condition to select tuples on page 10 and later. Inspect EXPLAIN for a Tid Range Scan and its TID condition; eligibility and planner costs still determine the chosen path. The installation SQL exposes `pg_catalog.tidrangescan_invoke()` as the module entry point.

### Boundaries

A physical tuple address is not a stable application identifier. Updates and table rewrites can change it; do not use saved TID ranges as durable pagination or migration checkpoints. Test plans and result sets against an ordinary scan on the actual openGauss version and table layout.

Keep matching library and SQL files across upgrades, restart sessions using the preloaded module, and check plans afterward. The implementation retains a PostgreSQL license notice.
