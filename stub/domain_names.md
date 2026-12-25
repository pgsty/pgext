## Usage

Sources:

- [README.md](https://github.com/arabyhost/pg-domain-names/blob/d963c6589be31b98402053d7d6fe09f0e2747059/README.md)
- [domain_names.control](https://github.com/arabyhost/pg-domain-names/blob/d963c6589be31b98402053d7d6fe09f0e2747059/domain_names.control)
- [domain_names.md](https://github.com/arabyhost/pg-domain-names/blob/d963c6589be31b98402053d7d6fe09f0e2747059/doc/domain_names.md)
- [domain_names--1.0.0.sql](https://github.com/arabyhost/pg-domain-names/blob/d963c6589be31b98402053d7d6fe09f0e2747059/sql/domain_names--1.0.0.sql)

Use `domain_names` to group URLs and email addresses by host even when one source uses Unicode and another uses Punycode. Version 1.0.0 requires a UTF-8 database on PostgreSQL 14–19. Once the SQL files are installed, a role with database `CREATE` and permission to create functions in the target schema can enable it without a restart or preload.

```sql
CREATE EXTENSION domain_names;
SELECT domain_ascii(domain_from('https://www.مثال.com/news')) AS host;
SELECT domain_unicode('xn--mgbh0fb.com'), domain_problem('my shop.com');
```

The host key is `xn--mgbh0fb.com`. `domain_from` strips a leading `www.` but keeps other subdomains. It does not use a public suffix list. `domain_problem` returns a diagnostic for a malformed name and `NULL` when the checks pass. These functions perform no DNS queries. Rebuild expression indexes when an upgrade changes the normalization rules.
