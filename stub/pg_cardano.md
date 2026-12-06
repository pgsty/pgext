## Usage

Sources:

- [README.md](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/README.md)
- [Cargo.toml](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/Cargo.toml)
- [pg_cardano.control](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/pg_cardano.control)
- [LICENSE](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/LICENSE)

`pg_cardano` provides Cardano-oriented binary and cryptographic functions. The reviewed original repository still declares version 1.2.0 and now documents PostgreSQL 15–19 with pgrx 0.20.1. The community fork's 1.2.1 release is a separate source and does not change this revision's version.

### Core Workflow

Installation requires a superuser; the extension is non-relocatable and does not need preload. Its functions are exposed in the `cardano` schema.

```sql
CREATE EXTENSION pg_cardano;
SELECT cardano.base58_encode('Cardano'::bytea);
SELECT cardano.base58_decode('3Z6ioYHE3x');
SELECT cardano.bech32_encode('ada', 'is amazing'::bytea);
SELECT cardano.blake2b_hash('Cardano is amazing!'::bytea, 32);
SELECT cardano.cbor_decode_jsonb('\xa1616101'::bytea);
SELECT cardano.cbor_encode_jsonb('{"a": 1}'::jsonb);
```

### Functions and Boundaries

The API covers Base58 and Bech32 encoding/decoding, CBOR and JSONB conversion, Blake2b hashing, Ed25519 signing/verification, CIP-105/CIP-129 dRep helpers, Shelley address construction/parsing, asset-name conversion and CIP-88 validation.

The simple CBOR conversion is intentionally lossy for some constructs. Use `cardano.cbor_decode_jsonb_ext` and `cardano.cbor_encode_jsonb_ext` with their documented typed JSON representation when structural preservation matters. Cryptographic functions do not provide key storage or access control; restrict sensitive inputs and application privileges separately.

Select binaries matching the PostgreSQL major and CPU architecture. Check the actual installed SQL update paths before updating an existing database; the same source version on two forks is not evidence that their installation files are interchangeable.
