## Usage

Sources:

- [Groonga 16.2.0](https://github.com/groonga/groonga/releases/tag/v16.2.0)
- [PGroonga 4.1.1 release](https://github.com/pgroonga/pgroonga/releases/tag/4.1.1)
- [Extension control](https://github.com/pgroonga/pgroonga/blob/4.1.1/pgroonga.control)
- [SQL operators and functions](https://github.com/pgroonga/pgroonga/blob/4.1.1/data/pgroonga.sql)
- [Search tutorial](https://pgroonga.github.io/tutorial/)
- [Upgrade guide](https://pgroonga.github.io/upgrade/)
- [4.1.0 maintenance fixes](https://github.com/pgroonga/pgroonga/releases/tag/4.1.0)
- [Bookworm runtime](https://repo.pigsty.io/apt/pgsql/bookworm/pool/main/g/groonga/libgroonga0_16.0.5-1_amd64.deb)

`pgroonga` 4.1.1 provides Groonga-backed indexes for multilingual full-text search. It installs the `pgroonga` access method and SQL operators; ordinary use does not require shared preload.

### Core Workflow

For PostgreSQL, install PGroonga for the server’s major version and its Groonga runtime. For IvorySQL 5.7, install `ivorysql-18-contrib`. For IvorySQL 6.0, install `ivorysql-19-contrib`. Both packages include PGroonga 4.1.1. Connect to the target database as an administrator and run the following example.

```sql
CREATE EXTENSION pgroonga;
CREATE TABLE search_notes (id bigint PRIMARY KEY, body text);
CREATE INDEX search_notes_body_idx ON search_notes USING pgroonga (body);
INSERT INTO search_notes VALUES (1, 'PostgreSQL supports full text search');
SELECT id, body FROM search_notes WHERE body &@ 'PostgreSQL';
SELECT id, body, pgroonga_score(tableoid, ctid) AS score
FROM search_notes WHERE body &@~ 'PostgreSQL OR Groonga'
ORDER BY score DESC;
```

### Important Objects

- `&@` matches a keyword; `&@~` accepts Groonga query syntax. Supported LIKE/ILIKE searches can also use the index, with rechecks where required.
- `pgroonga_score(tableoid, ctid)` retrieves search scores. Confirm the intended index plan when using score-based ordering.
- `pgroonga_highlight_html()` and `pgroonga_query_extract_keywords()` produce highlighted search results; `pgroonga_snippet_html()` provides surrounding text.
- New in 4.0.9, `pgroonga_physical_table_names(partitioned_index, prefix)` returns a text array of Groonga command arguments identifying the physical tables behind partition indexes. This release also increments `pg_stat_user_indexes.idx_scan` for PGroonga scans.

### Maintenance and Privileges

The 4.1.1 control file declares neither trusted installation nor relocatability; do not assume ordinary users can install it or move it between schemas. Index creation and queries follow the relevant table privileges. Match the extension and Groonga libraries to the target PostgreSQL build and follow upstream upgrade guidance before replacing binaries.

PGroonga manages derived index files in addition to table data. Plan disk capacity and backup/recovery procedures accordingly. Use REINDEX for index repair where appropriate. The separate `pgroonga_database` module is a recovery tool for damaged internal Groonga databases and is not needed for normal searches. Do not disable sequential scans globally merely to force an index in production.

### Groonga and PostGIS Raster

On EL9 and EL10, PGroonga 4.1.1-3 RPMs require Groonga 16.2.0 or later. The 4.1.1-2 DEBs for Debian 13 and Ubuntu 22.04, 24.04 and 26.04 have the same minimum. Debian 12 keeps 4.1.1-1 with Groonga 16.0.5. These builds use Arrow 26, except on Debian 12 where they use Arrow 24. When combining PGroonga and PostGIS Raster in a backend, check the libraries used by both Groonga and GDAL. Older EL 8/9 combinations with mismatched Arrow libraries could crash on backend exit. Validate the installed builds together, including closing the session.

MeCab tokenization additionally needs the matching Groonga tokenizer plugin and dictionary. Installing the PostgreSQL extension alone does not supply every optional tokenizer; verify the requested tokenizer before building an index that names it.

### Version 4.1.0

Version 4.1.0 fixes another session running VACUUM/ANALYZE before CREATE INDEX commits, which could remove index data. An index already affected may need REINDEX. Direct Groonga calls can use `pgroonga_tuple_is_alive` in `post_filter` with Groonga 16.1.5 or later.

### 4.1.1 Administration

PostgreSQL 19 is supported. The superuser-only `pgroonga.enable_plugins` setting defaults to on; disabling it rejects new or altered index options that name Groonga plugins. Existing plugin indexes and REINDEX still work. This setting does not restrict `pgroonga_command`, whose execution privilege must be controlled separately. The release also supports `pg_rewind` with the WAL resource manager and allows the crash safer on standbys with that resource manager.
