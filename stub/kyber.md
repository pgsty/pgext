## Usage

Sources:

- [Kyber 0.2.0 guide](https://github.com/reylosql/kyber/blob/v0.2.0/extension/README.md)
- [Control file](https://github.com/reylosql/kyber/blob/v0.2.0/extension/kyber.control)
- [SQL definitions](https://github.com/reylosql/kyber/blob/v0.2.0/extension/sql/kyber--0.2.0.sql)

`kyber` turns a `SELECT` into a live query. A background worker decodes committed WAL changes, reruns affected queries under the subscriber's role, and sends edits to the client. Use it to keep a result set up to date without repeatedly fetching every row.

### Server setup

Install as a superuser in each database. The installation script creates the `kyber` schema and fails if it already exists. PostgreSQL 14–18 require `wal_level = logical` and a restart if the setting changes. On PostgreSQL 19, the first subscription enables logical decoding at the default `wal_level = replica`. Live queries work without preloading. To preload, add `kyber` to `shared_preload_libraries` and restart.

Allow one background worker and one temporary logical replication slot per active database in `max_worker_processes` and `max_replication_slots`. Set `max_slot_wal_keep_size` to limit WAL retention if a worker falls behind.

### Watch one row

Run this in a fresh database with `psql` in autocommit mode. Use channel `821` for this example alone. The update must commit before the worker can report it.

```sql
CREATE EXTENSION kyber;
CREATE TABLE public.todos (id int PRIMARY KEY, title text);
INSERT INTO public.todos VALUES (1, 'before');

SELECT id, epoch
FROM kyber.subscribe(821, 'SELECT id, title FROM public.todos ORDER BY id')
\gset watch_

SELECT seq, body FROM kyber.next(821, 0, 10000, :watch_epoch)
WHERE sub = :watch_id
\gset first_
\echo :first_body

UPDATE public.todos SET title = 'after' WHERE id = 1;
SELECT seq, body FROM kyber.next(821, :first_seq, 10000, :watch_epoch)
WHERE sub = :watch_id;

SELECT kyber.unsubscribe(:watch_id);
```

The first body contains `rows` with the title `before`. The second contains `edits` that change it to `after`. Pass the last processed `seq` to `kyber.next` to acknowledge those messages and keep the `epoch` returned by `kyber.subscribe`. Each call waits up to 10 seconds here. If a client loses its backlog, subscribe again for a fresh snapshot.

### Operations

Inspect the worker and memory usage with `kyber.server()`. A query against a temporary table can return an `error`. To upgrade from 0.1.1, install the new package, restart PostgreSQL and run `ALTER EXTENSION kyber UPDATE TO '0.2.0'` in each affected database. PostgreSQL uses the packaged scripts through 0.1.2 and preserves function identities and grants. This is a testing release.
