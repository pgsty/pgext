## Usage

Sources:

- [README.md](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/README.md)
- [dist/pg_rsa.control](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/dist/pg_rsa.control)
- [LICENSE](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/LICENSE)
- [dist/sql/pg_rsa--1.0.sql](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/dist/sql/pg_rsa--1.0.sql)

`pg_rsa` 1.0 signs messages and verifies RSA signatures with OpenSSL. Upstream requires PostgreSQL 15 or later. Installation needs administrator privileges, and the extension is not relocatable.

### Enable and Check

```sql
CREATE EXTENSION pg_rsa;
SELECT pg_rsa_test();
```

`pg_rsa_sign(message,private_key,algorithm)` returns `bytea`; `pg_rsa_sign_b64` returns base64 text. `pg_rsa_verify(message,public_key,algorithm,signature)` and `pg_rsa_verify_b64` return a boolean. The `pg_rsa_algorithms` enum accepts `SHA256`, `SHA384` and `SHA512`; signing defaults to `SHA256`. Pass PEM private keys for signing and PEM public keys for verification.

The self-test uses a public fixture key and is not a key-generation interface. The extension provides signatures, not encryption or protected key storage. Supply real keys through controlled application inputs; avoid exposing private keys in SQL logs or shared query histories. No preload or custom configuration is documented.
