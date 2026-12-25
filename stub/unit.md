## Usage

Sources:

- [unit--7--8.sql.in](https://github.com/df7cb/postgresql-unit/blob/8.0/unit--7--8.sql.in)
- [Official source](https://github.com/df7cb/postgresql-unit/blob/8.0/README.md)
- [Official source](https://github.com/df7cb/postgresql-unit/blob/8.0/unit.control)
- [Official source](https://github.com/df7cb/postgresql-unit/blob/8.0/Makefile)
- [Official source](https://github.com/df7cb/postgresql-unit/releases/tag/8.0)

`unit` 8.0 provides physical quantities with dimensional arithmetic and conversion. The package release uses SQL/control version 8 and depends on `plpgsql`. It uses compiled code and installs unit-definition tables; install with administrative privileges. Shared preload is not required.

### Quantities and Conversion

```sql
CREATE EXTENSION unit;
SELECT '9.81 m/s^2'::unit;
SELECT '120 km/h'::unit @ 'm/s';
SELECT '1 km'::unit @@ 'm';
SELECT '5 kg'::unit * '9.81 m/s^2'::unit;
```

`@` returns text expressing the quantity in the requested unit; `@@` returns a double-precision magnitude. Addition and subtraction require compatible dimensions. Multiplication, division and integer powers combine dimensions. The eight base dimensions include the seven SI quantities plus bytes. Quantities use floating-point storage, not arbitrary-precision decimal arithmetic.

### Parsing and Output

Input supports fractions, time notation, prefixes and Unicode exponents. Version 7.11 additionally accepts underscores in numeric literals and updates the bundled GNU unit definitions to 3.26. Validate conversions where exact constants or temperature offsets matter.

`unit.byte_output_iec` selects binary byte prefixes. `unit.output_base_units`, `unit.time_output_custom` and `unit.output_superscript` control display. The extension supplies mathematical functions, aggregates and `unitrange`; use dimensionally compatible values.

### Maintenance

Back up local definitions in `unit_prefixes` and `unit_units`. Version 8.0 fixes temporary table handling in `unit_load`. Install matching library and data files, reconnect sessions and run `ALTER EXTENSION unit UPDATE TO '8'` when upgrading from SQL version 7. The extension cannot be relocated after installation.
