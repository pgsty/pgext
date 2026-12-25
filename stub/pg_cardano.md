## Usage

Sources:

- [pg_cardano--1.3.0--1.3.1.sql](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/sql/pg_cardano--1.3.0--1.3.1.sql)
- [1.3.1 release](https://github.com/cardano-community/pg_cardano/releases/tag/v1.3.1)
- [1.3.1 decoder reference](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/README.md)
- [1.3.1 control](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/pg_cardano.control)
- [1.2.3 to 1.3.0 upgrade SQL](https://github.com/cardano-community/pg_cardano/blob/v1.3.0/sql/pg_cardano--1.2.3--1.3.0.sql)
- [1.2.3 release](https://github.com/cardano-community/pg_cardano/releases/tag/v1.2.3)
- [1.2.2 release](https://github.com/cardano-community/pg_cardano/releases/tag/V1.2.2)

`pg_cardano` 1.3.1 provides Cardano-oriented binary and cryptographic functions from the cardano-community repository. This release documents PostgreSQL 15–19 and pgrx 0.20.1.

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


### 1.2.2 Verification Fixes

The release tightens CIP-88 pool-key authorization, pool identifiers, nonce validation, COSE witnesses and signed-payload checks, while processing CBOR natively in this path. Recheck application expectations for previously accepted malformed registrations. Install matching binaries; the supplied 1.2.1-to-1.2.2 SQL transition has no object changes.

```sql
ALTER EXTENSION pg_cardano UPDATE TO '1.2.2';
```

### 1.2.3 Registration Validation

CIP-88 pool registration and signed payload maps now require integer keys. Unknown integer keys remain accepted. Install matching files and apply `ALTER EXTENSION pg_cardano UPDATE TO '1.2.3'` from 1.2.2.

### Transaction Decoder in 1.3.0

`cardano.tx_decode(bytea [, boolean])` decodes transaction CBOR from every supported era, from Byron through Dijkstra; `cardano.tx_output(bytea,integer [, boolean])` decodes one output. The `_text` variants return JSON text, `cardano.tx_hash(bytea)` computes its transaction ID, and `cardano.tx_decode_error(bytea)` returns a decoding diagnosis. Inputs match the bytes stored in `tx_cbor.bytes` by cardano-db-sync; no era argument is needed. Existing functions are unchanged.

In an existing 1.2.3 database, install the 1.3.0 files and apply the supplied upgrade SQL to register the decoder functions. An out-of-range output index returns NULL. To check transaction bytes without raising a decoding error, use `cardano.tx_decode_error`, which returns NULL on valid input.

```sql
ALTER EXTENSION pg_cardano UPDATE TO '1.3.0';
```

### Upgrade to 1.3.1

The release fixes loading of upstream prebuilt Linux binaries. After installing the matching files, run `ALTER EXTENSION pg_cardano UPDATE TO '1.3.1'` from 1.3.0. The supplied SQL script is empty and advances the recorded version without changing objects.
