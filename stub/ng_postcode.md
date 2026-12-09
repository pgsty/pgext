## Usage

Sources:

- [README.md](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/README.md)
- [ng_postcode.control](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/ng_postcode.control)
- [Cargo.toml](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/Cargo.toml)
- [lib.rs](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/src/lib.rs)
- [LICENSE](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/LICENSE)

Native types for Nigerian digital postcodes and their prefixes.

### Enable and Use

```sql
CREATE EXTENSION ng_postcode;
SELECT ng_postcode_format('EK01A03FK01'::ng_postcode);
```

Install the build for your PostgreSQL 14–18 major and create the extension as a superuser. `ng_postcode_parse` returns NULL for malformed text. Use `ng_postcode_truncate` to group codes by segment and `<@` to test prefix membership. NIPOST's service verifies assignments to actual places.
