## Usage

Sources:

- [README.md](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/README.md)
- [exponential_fdw.control](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/exponential_fdw.control)
- [lib.rs](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/src/lib.rs)
- [LICENSING.md](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/LICENSING.md)
- [META.json](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/META.json)
- [Cargo.toml](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/Cargo.toml)

`exponential_fdw` exposes the Exponential CMS content REST API on PostgreSQL 13–18. Install the library for the server major and create the extension as a superuser. It needs no preload or restart. The following example sends a read request to the upstream demo site. For a private deployment replace the endpoint with the approved site URL.

```sql
CREATE EXTENSION exponential_fdw;
CREATE SERVER demo FOREIGN DATA WRAPPER exponential_fdw
  OPTIONS (base_url 'https://demo.exponential.earth/api/content/v1');
CREATE USER MAPPING FOR CURRENT_USER SERVER demo;
CREATE SCHEMA exp;
IMPORT FOREIGN SCHEMA generic FROM SERVER demo INTO exp;
SELECT id, name FROM exp.exp_search WHERE q = 'healthy' LIMIT 5;
```

Anonymous access depends on site policy. For authenticated access, provision `token` on each user mapping. A server-level token would be shared. Use `page_size` and `timeout` to bound individual requests. The generic import creates `exp_locations`, `exp_content` and `exp_search`. Importing the typed classes requires permission to read the remote schema.
