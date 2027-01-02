## Usage

Sources:

- [pgck--0.6.4--0.6.5.sql](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/sql/pgck--0.6.4--0.6.5.sql)
- [README.md](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/README.md)
- [src/pgck.control](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/pgck.control)
- [src/Cargo.toml](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/Cargo.toml)
- [CHANGELOG.md](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/CHANGELOG.md)
- [src/sql/pgck--0.6.1--0.6.2.sql](https://github.com/styk-tv/pgCK/blob/9c2bbf09a579135b52c8aabecb792bd545cb546c/src/sql/pgck--0.6.1--0.6.2.sql)

`pgck` processes RDF data and SHACL validation on PostgreSQL 18 and can receive requests over NATS. The `ckp.dispatch` interface takes an operation name and a JSON payload.

### Enable and inspect

Install the extension files for `pgrdf` and `pgcrypto` on the server. Append `pgck` to the existing `shared_preload_libraries` list and restart for the shared runtime. A superuser can install the extension in the target database and check its SQL version.

```sql
CREATE EXTENSION pgck CASCADE;
SELECT extversion FROM pg_extension WHERE extname = 'pgck';
```

The PostgreSQL 18 release ships plain and `-nats` builds. Applications use the latter through NATS-WSS with a configured identity. Direct SQL calls as `ck_participant` are intended for debugging. In 0.6.0, `surface.check` skips per-kernel storage totals by default. Pass `{"perKernel": true}` to include them.

### Module approval in 0.6.2

When a kernel requires agreement, submit `adopt_module` or `drop_module` through `kernel.propose_change`. A direct change can return `needs_agreement`. If the module changed after the proposal, `module_changed` indicates that the proposed revision was not adopted.

### Scope of a claim in 0.6.5

Pass a list of `places` to `decision.record` to associate a claim with a function, file or command. A client can check for a claim on `function:ckp.dispatch` before proposing a change to that function.
