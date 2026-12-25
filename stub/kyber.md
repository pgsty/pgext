## Usage

Sources:

- [README.md](https://github.com/reylosql/kyber/blob/482f4135f621a20712481359f67d24609e255f71/extension/README.md)
- [kyber.control](https://github.com/reylosql/kyber/blob/482f4135f621a20712481359f67d24609e255f71/extension/kyber.control)
- [kyber--0.2.0--0.3.0.sql](https://github.com/reylosql/kyber/blob/482f4135f621a20712481359f67d24609e255f71/extension/sql/kyber--0.2.0--0.3.0.sql)
- [kyber--0.3.0.sql](https://github.com/reylosql/kyber/blob/482f4135f621a20712481359f67d24609e255f71/extension/sql/kyber--0.3.0.sql)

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

### Deadlines and upgrades

Inspect the worker with `kyber.server()`. Set `kyber.expires_at` before subscribing to bound a subscription by the server clock. Use a timestamp with time zone or Unix seconds. Milliseconds are rejected. An empty setting leaves the subscription without a deadline.

Before upgrading from 0.2.0, check foreign keys referencing `kyber.connections` or `kyber.proxies`. Referencing columns must be `uuid` or a domain over it. Check that table owners have `REFERENCES (id)` for new keys. Install the new files, restart PostgreSQL and run `ALTER EXTENSION kyber UPDATE TO '0.3.0'` in each database.
