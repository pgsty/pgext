## Usage

Sources:

- [README.md](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/README.md)
- [pg_sina_csd.control](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/pg_sina_csd.control)
- [pg_sina_csd--0.2.sql](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/sql/pg_sina_csd--0.2.sql)
- [pg_sina_csd--0.2--0.3.sql](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/sql/pg_sina_csd--0.2--0.3.sql)
- [CMakeLists.txt](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/CMakeLists.txt)

`pg_sina_csd` 0.3 is the SQLerate research extension for read-only PostgreSQL 12 query execution on SNIA/FEMU computational storage. It needs the project's device programs, SNIA library, NVMe permissions and prepared frozen heap images. It is not a general-purpose accelerator for a writable database; the reviewed extension directory has no separate verified license grant.

### Prepare an Experimental Relation

Install the matching extension/device stack first. A superuser creates the extension and prepares an already frozen, immutable experimental table. The schema is fixed as `sina_csd`. The 0.3 installation is reached through the supplied 0.2 base and 0.2-to-0.3 update script, which uses PL/pgSQL.

```sql
CREATE EXTENSION pg_sina_csd;
SELECT sina_csd.version();
SELECT sina_csd.prepare('public.lineitem'::regclass);
LOAD 'pg_sina_csd';
SET pg_sina_csd.exe_path = 'SQLerate';
EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF)
SELECT count(*) FROM public.lineitem;
```

The table must already satisfy the visible/frozen-image requirements. `sina_csd.prepare` validates heap/index files, relation identity and FIEMAP extents and stores mappings in `sina_csd.relations`, `sina_csd.columns`, `sina_csd.indexes` and `sina_csd.extents`. Reprepare after restarting FEMU, reloading database files, reindexing or changing file layouts. Never keep using a stale mapping.

### Execution Modes

`pg_sina_csd.exe_path` selects `host-only`, `filter-only`, `csd-without-hpcp`, `csd-with-hpcp` or `SQLerate`. The first retains native execution; the others progressively offload supported work. Unsupported plans fall back to PostgreSQL. The special `ibex` mode uses prepared integer-leading B-tree mappings for a constrained aggregate workload; `sina_csd.prepare_ibex` creates its group boundaries. The advertised `auto` mode is not implemented.

`pg_sina_csd.hpcp` controls host file-page-cache population and defaults on; `pg_sina_csd.dcp` controls PostgreSQL buffer population and defaults off. HPCP needs the project's guest kernel module and device permissions. Both paths are specific to the frozen read-only image. `pg_sina_csd.profile` exposes timing/counter details; cache population is best-effort and need not accelerate the current query.

### Session and Safety Boundary

`LOAD` initializes connection-local SNIA resources. For automatic loading, preserve existing `session_preload_libraries` entries and reconnect after adding this library. Do not put it in `shared_preload_libraries`: the upstream design avoids inheriting device connections and threads across fork. Prepare and benchmark in the documented isolated environment, keep the mapped data immutable, and compare results with the native `host-only` mode before interpreting performance measurements.
