## Usage

Sources:

- [README.md](https://github.com/pmunaga/pg_mind/blob/6df0fcd639f00be9126a8c44f6f4158fc5f20688/README.md)
- [pg_mind.control](https://github.com/pmunaga/pg_mind/blob/6df0fcd639f00be9126a8c44f6f4158fc5f20688/pg_mind.control)
- [sql/pg_mind--1.1.0--1.1.1.sql](https://github.com/pmunaga/pg_mind/blob/6df0fcd639f00be9126a8c44f6f4158fc5f20688/sql/pg_mind--1.1.0--1.1.1.sql)

`pg_mind` 1.1.1 calls local or hosted language models from SQL. It supports PostgreSQL 14–18 and requires libcurl. Install as a superuser. This example assumes Ollama is reachable from the database server and has the selected model installed.

```sql
CREATE EXTENSION pg_mind;
SET mi.provider = 'ollama';
SET mi.ollama_base_url = 'http://localhost:11434';
SET mi.model = 'llama3.2';
SELECT mi_complete('', 'Summarize: the shipment arrived two days late.');
```

An empty first argument selects the configured model. Initially only the extension owner can make calls. Review data access and request costs before using `mi_grant_usage`. Filter rows before invoking a model. Hosted calls may transmit row contents outside the database. Keep API keys out of SQL history and logs.
