## Usage

Sources:

- [README.md](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/README.md)
- [extensions/postgres/pg_ucumber.control](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/pg_ucumber.control)
- [LICENSE](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/LICENSE)
- [extensions/postgres/src/lib.rs](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/src/lib.rs)
- [extensions/postgres/Cargo.toml](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/Cargo.toml)
- [extensions/postgres/tests/diesel.rs](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/tests/diesel.rs)
- [ucum/LICENSE.md](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/ucum/LICENSE.md)

`pg_ucumber` 0.1.0 exposes UCUM unit operations as immutable, strict, parallel-safe SQL functions. The extension declares PostgreSQL 15–19 features and requires superuser installation; it is not relocatable.

### Validate and Convert

```sql
CREATE EXTENSION pg_ucumber;
SELECT ucum_is_valid('kg/(m.s2)');
SELECT ucum_is_strict('m+2');
SELECT ucum_is_commensurable('Cel', 'K');
SELECT ucum_convert(100.0, 'Cel', '[degF]');
SELECT ucum_is_same_unit('km', '1000.m');
SELECT ucum_is_ratio_scale('Cel');
SELECT ucum_coherent_unit('mmol/L');
```

`ucum_is_valid` and `ucum_is_strict` return false for invalid text. The other unit operations reject invalid units with SQLSTATE `22P02`. Conversion returns `float8`; incompatible units, nonfinite inputs or domain errors raise `22023`, and results outside its range raise `22003`. NULL inputs yield NULL.

Commensurability does not mean identical units: offsets and nonlinear units need the conversion function. The extension code is MIT licensed; bundled UCUM definitions retain their separate upstream terms. No preload or custom GUC is documented.
