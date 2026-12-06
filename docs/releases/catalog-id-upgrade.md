# Upgrading a v1.8.0 catalog

Five extensions now use their packaged catalog IDs. Fresh databases initialized
with the updated CSVs already use these IDs.

| Extension | v1.8.0 Universe ID | Packaged ID |
| --- | ---: | ---: |
| pgq_node | 101121 | 2655 |
| iban | 100301 | 3685 |
| postcode | 100275 | 3815 |
| pg_promise_guard | 101855 | 5310 |
| pg_plan_guard | 101863 | 6100 |

For a standalone PGEXT or PGWeb replica, verify the target database and take
its usual restorable backup. Before applying the new Universe and document
snapshots, run the following command from the updated source checkout.

```sh
psql -X -v ON_ERROR_STOP=1 -d "$PGURL" -f db/promote-universe-ids.sql
```

The transaction checks every name and both IDs, moves existing documents,
updates ID membership in the optional GitHub cache, and advances the owned
identity sequence when needed. Re-running the script with the promoted IDs
is safe. An occupied ID, an unexpected cache membership, or an ID foreign
key aborts the transaction. Review the reported object on that target before
retrying. External consumers that store numeric IDs also need the mapping above.

The packaged baseline also retires `spat`. Its Universe entry and bilingual
documentation retain ID 9400. A packaged-catalog comparison against v1.8.0
will show five additions and this one removal. Reconcile the retired package
and its derived matrix rows in the standalone installation's package workflow.
A Universe/document-only replica applies the new `packaged` flag in its snapshot.

Continue with the installation's normal guarded catalog import and bilingual
document synchronization. Center uses its native complete snapshot import,
publication receipts and derived search and sitemap workflow. Apply ID changes
there through that workflow.

Existing standalone catalogs can also run `pgext schema` to align the Universe
identity sequence independently. `pgext schema` preserves current catalog IDs.
