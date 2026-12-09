## Usage

Sources:

- [README.md](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/README.md)
- [molecular_formulas.control](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/molecular_formulas.control)
- [Cargo.toml](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/Cargo.toml)
- [lib.rs](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/src/lib.rs)
- [LICENSE](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/LICENSE)
- [Earlier EMI artifact](https://github.com/earth-metabolome-initiative/emi-monorepo/blob/9167c187f6a6f91f629187e3c3768c54f4eb0703/web/web_common/molecular_formulas/README.md)

`molecular_formulas` 0.4.0 exposes formula validation and element/isotope search keys on PostgreSQL 15–19.

### Validate Formula Text

```sql
CREATE EXTENSION molecular_formulas;
CREATE TABLE samples (formula text NOT NULL CHECK (must_be_molecular_formula(formula)));
SELECT mf_presence('H2O');
```

Install the matching library and create the extension as a superuser. `must_be_molecular_formula` rejects malformed text. `mf_presence` returns integer search keys suitable for a GIN expression index. The older monorepo artifact has no documented upgrade path to the standalone build.
