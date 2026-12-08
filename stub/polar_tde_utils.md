## Usage

Sources:

- [polar_tde_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_tde_utils/polar_tde_utils.control)
- [polar_tde_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_tde_utils/polar_tde_utils--1.0.sql)

`polar_tde_utils` is included in `polardb-17`. It inspects and verifies PolarDB transparent-encryption key-manager files.

### Usage on PolarDB 17

Use the query on a TDE-configured instance to inspect key-manager metadata. The administrative function `polar_tde_update_kmgr_file` changes the key-manager file.

```sql
CREATE EXTENSION IF NOT EXISTS polar_tde_utils;
SELECT kmgr_version_no FROM polar_tde_kmgr_info_view();
```
