## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/README.md)
- [pg_config_risk.control](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk.control)
- [INSTALL.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/CHANGELOG.md)
- [pg_config_risk--0.2.0.sql](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk--0.2.0.sql)
- [pg_config_risk--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk--0.1.0--0.2.0.sql)

`pg_config_risk` checks settings that affect durability and recovery and reports how to apply a correction. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_config_risk;
SELECT * FROM config_risk_text();
```

The fixed checklist reads `pg_settings`. An empty result covers only those checks. Review the source of each value and the reload or restart requirement shown by `config_risk_command()`. The function does not apply changes. Grant `EXECUTE` on the reporting functions including their helpers. Schedule `config_risk_sample()` separately with permission to write history if you need a timeline.

### Upgrade to 0.2.0

After installing the new files, upgrade from 0.1.0 with `ALTER EXTENSION pg_config_risk UPDATE TO '0.2.0'`. The update fixes function lookup and recreates `config_risk()` with a new return type. Save dependent view definitions before upgrading, recreate the views and reapply the `GRANT` statements printed by the upgrade. With `pg_limit_runway` 0.7.0 or later, the report can also estimate the date of transaction ID wraparound.
