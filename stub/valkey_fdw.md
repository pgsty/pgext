## Usage

Sources:

- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/README.md)
- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw.control)
- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw--1.0.sql)
- [valkey_fdw.c](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw.c)
- [Official source](https://github.com/hyperspike/valkey_fdw/releases/tag/v1.0.0)

`valkey_fdw` reads and modifies a Valkey server through foreign tables. Release 1.0.0 retains SQL version `1.0`, supports PostgreSQL 17–19 from one source, and requires libvalkey 0.3 or later built with TLS plus OpenSSL. Installation requires a superuser; no preload setting is required.

### Connect and Query

```sql
CREATE EXTENSION valkey_fdw;
CREATE SERVER valkey_server FOREIGN DATA WRAPPER valkey_fdw
    OPTIONS (address '127.0.0.1', port '6379');
CREATE USER MAPPING FOR CURRENT_USER SERVER valkey_server;
CREATE FOREIGN TABLE valkey_kv (key text, val text)
    SERVER valkey_server OPTIONS (database '0');
SELECT * FROM valkey_kv WHERE key = 'session:42';
```

The example assumes a local Valkey server that allows connections without a password. The querying role still needs a user mapping. User mappings accept `password` and an optional ACL `username`; the latter requires a password. Grant server access and create mappings only for the intended roles. Table options include `tabletype`, `tablekeyprefix`, `tablekeyset` and `singleton_key`. The two key-filter options are mutually exclusive, and neither can be combined with `singleton_key`.

### Clusters and TLS

Server option `cluster 'true'` enables cluster routing; `address` can list seed nodes. Every primary's advertised address must be reachable. Nonzero databases in a cluster require Valkey 9 with `cluster-databases` enabled.

Use `tls 'true'` for TLS. `tls_verify` defaults to `full`, which verifies both CA and host name. Certificate and key file options are restricted to superusers and use paths readable by the PostgreSQL service account. Check certificates against each node's advertised name, or configure an appropriate `tls_server_name` shared by those certificates.

### Consistency and Upgrade

Scans are not MVCC snapshots and can return duplicate keys. Only one equality condition on `key` is pushed down. A failed cluster node fails the query. Renaming a key across hash slots copies then deletes it; an interruption can leave both keys. Foreign writes therefore do not provide PostgreSQL transaction semantics for the remote data.

Before replacing a pre-release main-branch build, review server definitions: `address`, `port`, `password` and `database` now take effect where earlier code ignored them. Read-permission errors now fail instead of silently omitting rows. Correct conflicting singleton/filter options before restoring dumps. SQL is unchanged: install the new library and reconnect; no `ALTER EXTENSION` is required for this release.
