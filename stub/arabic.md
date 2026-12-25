## Usage

Sources:

- [README.md](https://github.com/arabybot/pg-arabic/blob/7a451ab85e5b882ae28c3b2db4964247eebbc772/README.md)
- [arabic.control](https://github.com/arabybot/pg-arabic/blob/7a451ab85e5b882ae28c3b2db4964247eebbc772/arabic.control)
- [arabic.md](https://github.com/arabybot/pg-arabic/blob/7a451ab85e5b882ae28c3b2db4964247eebbc772/doc/arabic.md)
- [arabic--1.0.0.sql](https://github.com/arabybot/pg-arabic/blob/7a451ab85e5b882ae28c3b2db4964247eebbc772/sql/arabic--1.0.0.sql)

Use `arabic` to compare names across spelling variants and group local phone numbers by their international form. Version 1.0.0 runs in UTF-8 databases on PostgreSQL 14–19. Install the SQL files on the server first. The installing role needs `CREATE` on the database and permission to create functions in the target schema. No preload or restart is required.

```sql
CREATE EXTENSION arabic;
SELECT arabic_normalize('أحْمَد  علىّ') = arabic_normalize('احمد علي') AS same_key;
SELECT arabic_phone('٠١٠٠ ١٢٣ ٤٥٦٧', 'EG') AS phone;
```

The first query returns true. The second returns `+201001234567`. Supply a country such as `EG` for a local number. An invalid or unsupported number yields `NULL`. The rules cover 22 Arab countries and cannot tell whether a number is in service.

Keep the original name for display. Normalization folds letters and removes vowel marks, so two people can share a key. Rebuild affected expression indexes if a later release changes the rules.
