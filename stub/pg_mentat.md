## Usage

Sources:

- [pg_mentat--1.22.0--1.23.0.sql](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.23.0/crates/pg/pg_mentat/sql/pg_mentat--1.22.0--1.23.0.sql)
- [pg_gaps.md](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.23.0/docs/src/pg_gaps.md)
- [pg_mentat--1.21.1--1.22.0.sql](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/sql/pg_mentat--1.21.1--1.22.0.sql)

- [v1.22.0 README](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/README.md)
- [v1.22.0 extension control](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/pg_mentat.control)
- [v1.22.0 changelog](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/CHANGELOG.md)
- [v1.9.1 dump repair](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/sql/pg_mentat--1.9.0--1.9.1.sql)
- [v1.22.0 SQL aliases](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/sql/07_function_aliases.sql)
- [v1.22.0 history functions](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/time_travel.rs)
- [v1.22.0 excision function](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/excision.rs)
- [v1.22.0 transaction functions](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/transact.rs)
- [v1.22.0 subscriptions](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/subscriptions.rs)
- [1.18.0 upgrade SQL](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/sql/pg_mentat--1.17.2--1.18.0.sql)
- [1.18.0 named-store guide](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/docs/src/multi-tenancy.md)
- [1.18.0 query functions](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/query.rs)
- [1.18.0 pull functions](https://api.pgxn.org/src/pg_mentat/pg_mentat-1.22.0/crates/pg/pg_mentat/src/functions/pull.rs)

`pg_mentat` 1.23.0 implements a Datomic-compatible data model and Datalog query engine inside PostgreSQL. It stores immutable facts as typed datoms and exposes schema transactions, Datalog queries, pull expressions, time travel, transaction history, and permanent excision through SQL functions. Use it for applications that need this model; it is not a transparent replacement for relational tables or SQL.

### Install and Define a Schema

```sql
CREATE EXTENSION pg_mentat;

SELECT mentat.t('[
  {:db/ident       :person/name
   :db/valueType   :db.type/string
   :db/cardinality :db.cardinality/one}
  {:db/ident       :person/age
   :db/valueType   :db.type/long
   :db/cardinality :db.cardinality/one}
]');
```

The recommended convenience aliases live in schema `mentat`. Schema must be transacted before facts use the new attributes.

### Transact and Query Data

```sql
SELECT mentat.t('[
  {:person/name "Alice" :person/age 30}
  {:person/name "Bob"   :person/age 25}
]');

SELECT mentat.q('
  [:find ?name ?age
   :where [?e :person/name ?name]
          [?e :person/age ?age]
          [(> ?age 28)]]
');
```

`mentat.t(edn)` applies an ACID transaction and returns its transaction report. `mentat.q(query, inputs)` compiles a Datalog query to PostgreSQL execution. Use EDN parameters and input bindings rather than interpolating application strings into a query.

### Pull, History, and What-If Transactions

```sql
SELECT mentat.pull('[*]', 1000001);
SELECT public.log('default', 1000000000001, 1000000000010);
SELECT public.diff(
  'default', 1000000000003, 1000000000007,
  '[:find ?name :where [?e :person/name ?name]]',
  '{}'::jsonb
);

SELECT public.mentat_with('[
  {:person/name "Alice" :person/age 31}
]');
```

`mentat.pull` returns entity-shaped JSON. `public.log` returns history for a transaction interval, while `public.diff` compares the results of a supplied Datalog query at two transaction points and requires all five arguments. `public.mentat_with` evaluates a transaction without persisting it. These secondary functions are exported in the public schema in 1.18.0; they have no mentat-schema aliases. Use entity and transaction IDs from your own store.

Version 1.18.0 also supports historical pull through a three-argument overload:

```sql
SELECT public.edn_pull(
  '[*]', 1000001, '{"asOf": 1000000000003}'::jsonb
);
```

`asOf` reads the state at a transaction; `since` selects current facts asserted after a transaction, not every intervening historical value. Combining them restricts assertions to the requested interval that remain present at its upper bound. The option keys are case-sensitive; misspellings such as `as_of` now fail rather than silently returning current data.

Permanent excision is intentionally separate from normal immutable history:

```sql
SELECT public.mentat_excise(ARRAY[1000042]::bigint[], 'default', NULL);
```

Review the target entities and backups before excision; it permanently removes datoms and is intended for requirements such as privacy erasure. The first argument is an array of entity IDs. The containing partition must allow excision; schema entities are protected, and references from entities outside the same excision batch can block the operation.

### Important Objects

- `mentat.t(edn)`: transact schema or data.
- `mentat.q(query, inputs)`: execute Datalog.
- `mentat.pull(pattern, eid)` and `mentat.pull_many(pattern, eids)`: entity-shaped reads.
- `mentat.entity(eid)` and `mentat.schema()`: inspect an entity or current schema.
- `public.log(...)` and `public.diff(...)`: inspect transaction history and query-result changes.
- `mentat.stats()`, `mentat.storage()`, and `mentat.cache_stats()`: operational inspection.
- `public.subscribe(...)`: reactive query notifications through PostgreSQL `LISTEN`/`NOTIFY`.

The extension stores typed datoms in narrow tables under schema `mentat`, including reference, integer, string, boolean, floating-point, instant, keyword, UUID, and byte values.

### Earlier Security Fixes

Version 1.6.2 fixes deeply nested EDN causing stack exhaustion, non-superuser query failures when setting restricted limits, and incorrect UTC decoding. The optional `script` build feature adds Clojure-style evaluation; it is disabled by default. Upstream reports that all earlier releases, including 1.5.7, are affected by the EDN nesting flaw: a backend crash can disconnect all clients and trigger crash recovery. Verify the installed extension version when upgrading an existing deployment.

### Requirements and Caveats

- Upstream v1.22.0 declares PostgreSQL 13-19 Cargo features and uses pgrx 0.19.4. Pigsty's 1.18.0 packages target PostgreSQL 14-18.
- The extension is not relocatable and does not require `shared_preload_libraries`.
- The optional `mentatd` HTTP/Datomic-wire daemon is an upstream companion program and is not included in the Pigsty `pg_mentat` package. SQL use of the extension does not require it.
- Datalog compilation, pull recursion, full-text attributes, subscriptions, and history can have very different cost profiles. Inspect generated SQL with the documented explain helper and benchmark representative data.
- Excision bypasses the normal immutable-history model. Restrict privileges and audit its use.

### APIs and Indexes

The core names are `edn_t`, `edn_q`, `edn_pull`, and optional scripting entry point `edn_eval`; convenience aliases `mentat.t` and `mentat.q` remain available, while the older `mentat_transact`, `mentat_query`, `mentat_pull` and optional `mentat_eval` are deprecated.

`edn_q_rows` returns one JSONB array per row. In 1.18.0 it fetches batches into a PostgreSQL tuplestore that can spill to temporary files beyond `work_mem`, instead of retaining the whole result in backend memory. It still materializes the result before returning and honors `mentat.max_result_rows`.

```sql
SELECT row_data->>0 AS person_name
FROM public.edn_q_rows(
  '[:find ?name :where [?e :person/name ?name]]',
  '{}'::jsonb
) AS r(row_data);
```

`mentat.auto_index` accepts `off`, `schema` (default), or `adaptive`. Current-value tables receive AVET indexes; adaptive mode manages partial history-attribute indexes recorded in `mentat.managed_indexes`. `mentat_tune_indexes` reports a plan by default and applies it only when dry-run is explicitly disabled. It drops only its managed indexes, with a default idle window of seven days.

Aggregates now follow Datalog set semantics: summing 1, 1, 1, 3 yields 4 instead of 6. Add `:with ?e` when entity multiplicity must be preserved, and review queries that rely on the old result before upgrading.

### Upgrade and Logical Backups

1.9.1 fixes an important backup defect: earlier versions did not register extension-member table data, so logical `pg_dump` backups omitted mentat data and restored empty stores. Take and verify a new logical backup immediately after upgrading; older backups are not repaired retroactively. Physical backups are unaffected by this defect.

After installing the new files, update through the upgrade chain to 1.20.0. The upgrade builds indexes and can block writes; schedule a maintenance window:

```sql
ALTER EXTENSION pg_mentat UPDATE TO '1.20.0';
```

Deployed databases still need the SQL extension update and a verified new logical backup.

### 1.13–1.14 Integration and Transaction Functions

Optional `pg_fts` and `pg_turbovec` integrations add `mentat.create_fts_index`, `mentat.attach_turbovec_attribute` and `mentat.create_turbovec_index`; neither extension is mandatory. Version 1.14.0 fixes the vector helper to use a dimension CHECK constraint, and adds `bm25-match` / `turbovec-near` Datalog joins. TurboVec dimensions must be divisible by 8.

In `script` builds, `:db/fn` defines a transaction function that returns transaction data and sees the database at transaction start. It runs under `mentat.script_max_*` limits and `mentat.txfn_max_depth` (default 16). `:db/retractEntity` now retracts inbound references while retaining the referring entities. EXPLAIN helpers now honor collection, tuple and relation inputs. Upgrading to 1.14.0 adds the function attribute and replaces the vector helper without a data migration.

From 1.17.0, controls use `superuser = true` with `trusted = true`, fixing trusted installation by ordinary users. The installer receives schema usage and grantable table/sequence privileges; public access is not granted automatically. The failure caused by combining `superuser = false` with the trust flag in older releases no longer describes the new release.

### Query and Privilege Boundaries in 1.17.1

Version 1.17.0 fixes predicates over computed values and `get-else` / `missing?` in multi-clause queries. Version 1.17.1 primarily updates the separate DuckDB backend and build dependencies, with no PostgreSQL behavior change. Trusted installation does not open every administrative operation to ordinary roles; enabling row security and applying index tuning still have owner or superuser restrictions.

The named-store write limitation in earlier versions is repaired in 1.18.0; review the migration below. Non-superuser dump/restore workflows still need the correct owner role and verification of data and privileges.

### 1.17.2 Installation Security Fix

1.17.2 fixes a trusted-installation privilege escalation affecting 1.17.0–1.17.1: unqualified calls in the install script could resolve to functions planted by a database owner and execute as superuser. The fix qualifies built-ins and pins the search path. The upgrade step changes no schema, but cannot undo an installation that was already exploited. If a non-superuser installed an affected version where it could create public-schema functions, audit matching functions outside the system schema and superuser roles. This upstream fix does not imply that older packaged releases were updated.

### 1.18.0 Named Stores and Historical Reads

`create_store` now creates writable named stores with the same table layout as the default store. Use the public functions with a store argument; the mentat-schema convenience aliases continue to address the default store.

```sql
SELECT public.create_store('tenant_demo');
SELECT public.t('tenant_demo', '[
  {:db/ident :sensor/value
   :db/valueType :db.type/long
   :db/cardinality :db.cardinality/one}
]');
SELECT public.t('tenant_demo', '[{:sensor/value 42}]');
SELECT public.q(
  'tenant_demo',
  '[:find ?value :where [?e :sensor/value ?value]]',
  '{}'::jsonb
);
```

Historical `pull` and query operations honor `asOf` and `since`; unknown option keys are rejected. In 1.18.0, named stores rejected the documented vector, geometry and user transaction-function paths that could read the default store; 1.19 adds store-aware user transaction functions as described below. New stores inherit the default store's grants; separate schemas alone do not establish tenant access isolation.

Transaction reports now expose `datoms_asserted` and `datoms_retracted`. Reasserting an unchanged value counts as no change; replacing a single-valued attribute reports both a retraction and an assertion. Consumers of transaction reports should account for the corrected changed-datom semantics.

The upgrade retains each old named-store schema as `mentat_<name>_pre118` and creates a new empty replacement, with warnings for skipped stores and dependent subscriptions/materialized views. Inspect these warnings and recreate affected subscriptions/views; do not assume old data was migrated into the replacement. The new `(store_id, tx)` indexes use ordinary CREATE INDEX and can block writes. Large installations may prebuild the exact documented indexes concurrently and verify validity before upgrading.

### 1.20.0 Upgrade and Store Boundaries

The direct 1.18.0-to-1.20.0 upgrade takes every needed lock before changing anything, releases them if a store is busy, and retries for up to 30 seconds. SQLSTATE `55P03` leaves the database unchanged; retry in a quiet window. Do not set `lock_timeout` for this update. Once acquired, locks can block store readers and writers until commit. The SQL update from 1.19.0 to 1.20.0 is empty.

Library behavior changes apply when the new library loads, before the SQL update: `"datomic.tx"` now identifies the transaction itself, not a separate annotation entity. Review consumers of transaction reports. Named-store transaction functions now read their own store and cannot transact from inside a transaction function. Tenant roles also need grants on `mentat.current_<type>` tables for current-state RLS.

`mentat.moved_idents(store)` detects idents moved by older releases. Review `mentat.repair_moved_idents(store, dry_run DEFAULT true)` in dry-run mode before any repair: it can merge entity histories, skips conflicts, and its write mode requires READ COMMITTED and blocks store writers. Upgrading does not automatically repair these older data changes. The historical 1.18.0 named-store replacement and logical-backup requirements above remain relevant when crossing those versions.

### Version 1.21.1

The release packages use the PostgreSQL composite-datum safety check through pgrx 0.19.4. Upgrade PostgreSQL first to at least 15.20, 16.16, 17.12, 18.7 or 19.0 for those packages; loading them on earlier minors can fail with an undefined DatumGetHeapTupleHeader symbol. Source builds for PostgreSQL 14 need fixed 14.25 headers. The 1.21.1 Nix build also enforces fixed headers; package-source compatibility must be checked separately from the unchanged SQL API.

An explicit entity ID asserting another entity's unique value now fails with `:db.error/unique-conflict` instead of silently doing nothing. Releasing the value from its holder in the same transaction allows a move; tempid upsert behavior is unchanged. Review callers that relied on the old no-op. SQL update steps from 1.20.0 through 1.21.1 are empty; earlier migration and backup obligations remain.

### Optional Probabilistic Queries in 1.22.0

Version 1.22.0 adds optional integration with `pg_gaps` on PostgreSQL 17 or later. `mentat.create_gaps_view()` exposes current cardinality-one attributes as text columns, using NULL for missing values; it works without the other extension and requires PostgreSQL 15 or later because the view uses security-invoker semantics. `mentat.gaps_declare()` declares an attribute's domain and stripe for a model. Datalog functions `gaps-marginals` and `gaps-impute` expose missing-value probabilities and the most likely completion. `mentat.has_pg_gaps()` checks availability and `mentat.gaps_column()` resolves an attribute's view column.

After installing matching files, `ALTER EXTENSION pg_mentat UPDATE TO '1.22.0';` adds the helper functions. The PostgreSQL minimum minor releases documented for 1.21.0 still apply. The optional integration does not make pg_gaps a mandatory dependency of ordinary Datalog queries.

### Upgrade to 1.23.0

Check subscription queries and `on_write` views first. An invalid query can block all writes to its store. Install the files and reconnect every session, or restart if preloaded. In a fresh session run `ALTER EXTENSION pg_mentat UPDATE`. If you use subscriptions or write-triggered views, run `SELECT mentat.restore_triggers()` and follow the release notes to refresh statistics.
