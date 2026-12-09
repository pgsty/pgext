## Usage

Sources:

- [README.md](https://github.com/arminkhayyer/pg_maxsim/blob/a3a170612ef27fc9ad2c5985d88467fd855b110c/README.md)
- [pg_maxsim.control](https://github.com/arminkhayyer/pg_maxsim/blob/a3a170612ef27fc9ad2c5985d88467fd855b110c/pg_maxsim.control)
- [pg_maxsim--0.2.0.sql](https://github.com/arminkhayyer/pg_maxsim/blob/a3a170612ef27fc9ad2c5985d88467fd855b110c/sql/pg_maxsim--0.2.0.sql)
- [pg_maxsim--0.1.0--0.2.0.sql](https://github.com/arminkhayyer/pg_maxsim/blob/a3a170612ef27fc9ad2c5985d88467fd855b110c/sql/pg_maxsim--0.1.0--0.2.0.sql)
- [LICENSE](https://github.com/arminkhayyer/pg_maxsim/blob/a3a170612ef27fc9ad2c5985d88467fd855b110c/LICENSE)

Quantized multi-vector late-interaction scoring and MUVERA encoding.

### Enable and Use

```sql
CREATE EXTENSION pg_maxsim;
SELECT maxsim_score('[[1,0],[0,1]]'::multivec, ARRAY[1.0,0.0]::real[]);
```

On PostgreSQL 15–19, use `multivec` to store document vectors and `maxsim_score` to rerank candidates. `vector` is optional for coarse retrieval. `maxsim_localize` identifies token matches, and `muvera_encode_doc` and `muvera_encode_query` produce asymmetric encodings. Reconnect after replacing the library. Handle views and expression indexes that use changed function signatures before running `ALTER EXTENSION pg_maxsim UPDATE` from 0.1.0. Version 0.2.0 retains the storage format and makes text exports lossless.
