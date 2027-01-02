## Usage

Sources:

- [README.md](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/README.md)
- [pg_mailwoman.control](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/pg_mailwoman.control)
- [LICENSE](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/LICENSE)
- [Cargo.toml](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/Cargo.toml)
- [META.json](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/META.json)
- [src/lib.rs](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/src/lib.rs)

`pg_mailwoman` normalizes address casing and parses postal addresses offline on PostgreSQL 14–18. Install the pgrx package and create the extension as a superuser. Shared preload is unnecessary. Only the separate geocoding companion needs PostGIS.

### Normalize and parse

The normalization step works without a model. Before running the remaining statements, replace the sample directory with one containing `model.mwn1` and `model-card.json` readable by the PostgreSQL server account.

```sql
CREATE EXTENSION pg_mailwoman;
SELECT mw_normalize_address('350 5TH AVE, NEW YORK, NY 10118');
SET mailwoman.model_dir = '/var/lib/mailwoman/weights/en-us';
SELECT mw_model_version();
SELECT mw_parse_address('350 5th Ave, New York, NY 10118', 'en-US');
```

### Model changes

`mw_parse_address` returns `jsonb` with components, spans and token tags. The optional locale defaults to `en-US`. The function is `STABLE` because replacing the model can change results. Record the model version when saving parsed values. Reconnect sessions holding cached models and recompute stored results when upgrading weights.

`mw_normalize_address` is `IMMUTABLE` and suitable for an expression index on normalized text.
