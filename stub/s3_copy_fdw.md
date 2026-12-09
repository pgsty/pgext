## Usage

Sources:

- [README.md](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/README.md)
- [s3_copy_fdw.control](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/s3_copy_fdw.control)
- [s3_copy_fdw--0.0.1.sql](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/s3_copy_fdw--0.0.1.sql)
- [LICENSE](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/LICENSE)

Streams CSV objects from S3 through PostgreSQL's COPY parser.

### Enable and Use

```sql
CREATE EXTENSION s3_copy_fdw;
CREATE SERVER s3_data FOREIGN DATA WRAPPER s3_copy_fdw OPTIONS (region 'us-east-1');
```

This read-only prototype targets PostgreSQL 15–18 and needs libcurl with AWS SigV4 support. Supply scoped `access_key` and `secret_key` in a user mapping, with `session_token` for temporary credentials. Match the CSV columns in the foreign table and set `bucket` and `key`. Use HTTPS for the object endpoint.
