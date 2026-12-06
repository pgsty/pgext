## Usage

Sources:

- [CHANGELOG 0.5.0](https://github.com/Manuelreyesbravo/pg_grammar_guard/blob/v0.5.0/CHANGELOG.md)
- [pg_grammar_guard--0.4.10--0.5.0.sql](https://github.com/Manuelreyesbravo/pg_grammar_guard/blob/v0.5.0/pg_grammar_guard--0.4.10--0.5.0.sql)
- [README.md](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/README.md)
- [pg_grammar_guard.control](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/pg_grammar_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/CHANGELOG.md)
- [pg_grammar_guard--0.4.9--0.4.10.sql](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/pg_grammar_guard--0.4.9--0.4.10.sql)

`pg_grammar_guard` 0.4.10 creates GBNF or JSON Schema from catalog identifiers and watches approved grammars for drift. It is pure SQL and requires `pg_living_assertions` 0.5.6 or later (0.5.10 or later recommended).

### Core Workflow

```sql
CREATE EXTENSION pg_grammar_guard CASCADE;
CREATE TABLE public.grammar_demo (id integer, label text);
SELECT grammar_guard.grammar_for_json(ARRAY[
  ROW('column', 'enum',
      grammar_guard.catalog_columns('public.grammar_demo'), true)
]::grammar_guard.grammar_field[]);
```

### Operational Boundaries

`grammar_guard.catalog_tables()` and `grammar_guard.catalog_columns()` expose catalog names; `grammar_guard.grammar_for_json()` assembles typed fields, nested structures and bounded arrays. `grammar_guard.watch()` records the SQL that regenerates a grammar, and `grammar_guard.check_grammar()` compares it with the approved state in `living_assertions.status`. The generating query resolves with its author search path and executes as that author. Input NULLs, empty/duplicate field names, empty pivots and invalid bounds are rejected; `max_items` is capped at 1000. Version 0.4.8 changes canonical fingerprints, and the ordered catalog list can make an existing watch fail once: inspect and re-approve it. A grammar controls allowed tokens, not semantic correctness or authorization. Register trusted SQL only. No preload is required. Current Apache-2.0 licensing begins at 0.4.4; earlier releases retain their original license.

### Current Compatibility

Version 0.4.10 updates documentation and tested compatibility without changing SQL objects. Upstream records PostgreSQL 11–19 coverage. The supplied 0.4.9-to-0.4.10 SQL update advances the extension version only; keep the earlier role and dependency requirements above.

### Upgrading to 0.5.0

Upstream 0.5.0 limits whitespace between generated grammar tokens and grants schema usage on `grammar_guard` to all roles. Existing watch fingerprints remain valid.

```sql
ALTER EXTENSION pg_grammar_guard UPDATE TO '0.5.0';
```
