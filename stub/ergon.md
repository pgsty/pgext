## Usage

Sources:

- [ergon-v0.1.0](https://github.com/matroidbe/pg_extensions-releases/releases/tag/ergon-v0.1.0)
- [ergon-0.1.0-pg18-darwin-arm64.tar.gz](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/ergon-0.1.0-pg18-darwin-arm64.tar.gz)
- [SHA256SUMS](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/SHA256SUMS)
- [LICENSE-ergon](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/LICENSE-ergon)

`ergon` stores WebAssembly components as data and exposes them through PostgreSQL functions. Release 0.1.0 supplies PostgreSQL 18 bottles for macOS arm64 and Linux amd64. The source is not published with this release; the reviewed interfaces come from the release checksum list, bottle manifest and installation SQL.

### Enablement

Install a bottle for the actual platform, verify its checksum, and create the extension as a superuser. It uses the fixed `ergon` schema and needs no shared preload.

```sql
CREATE EXTENSION ergon;
SELECT * FROM ergon.verify();
SELECT name, sandbox_role, fuel, mem_mb FROM ergon.function;
```

### Module Workflow

An administrator supplies a compiled component to `ergon.register_module(bytes, world, signature)`, receiving its content hash. The allowed worlds are `compute`, `reader` and `writer`. Bind that hash and a restricted execution role in `ergon.function`, then use `ergon.register(schema, name, args, returns, volatility)` to create a typed wrapper and grant execution only to intended callers. `ergon.run(name, input)` is the administrative JSON interface. Module registration and pointer changes are code deployment; review the component and its requested SQL access first.

`ergon.trust_key` manages Ed25519 keys. `ergon.describe` inspects SQL under a selected role, and binding changes invoke `ergon.verify_binding`. The installation SQL defaults each binding to one billion fuel units and 256 MB. These are per-binding limits, not a promise that arbitrary components are safe. The procedural language is untrusted, and administrative functions are revoked from PUBLIC.

### Restore and Operations

The module, binding, key, type-mapping and call-log tables participate in extension configuration dumps. Restore roles and grants deliberately and run `ergon.verify()` after restore. Compiled native cache files live under `$PGDATA/ergon/cwasm`; they are separate from stored module bytes. `ergon.cache_cleanup()` is an administrative maintenance interface. Monitor the call log and retain a reviewed previous module hash before moving a binding.

The published license is Matroid-SAL-1.0, with an internal-use grant and separate commercial terms for other uses; consult the original grant for the deployment.
