## Usage

Sources:

- [README.md](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/README.md)
- [image_metadata.control](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/image_metadata.control)
- [Cargo.toml](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/Cargo.toml)
- [sql/type.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/sql/type.sql)
- [src/lib.rs](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/src/lib.rs)
- [sql/image_metadata--0.1.0--0.1.1.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/sql/image_metadata--0.1.0--0.1.1.sql)
- [Reader source](https://github.com/alexadams6ix/duckdb-image-metadata/blob/1b11051f1f09decdf3da730af31cecff6b3f37fe/crates/reader/src/source.rs)

`image_metadata` extracts EXIF, XMP and other metadata from images stored as `bytea` on PostgreSQL 15–19. It reads JPEG, PNG, WebP, HEIC, AVIF and TIFF files and reports dimensions for GIF. Install the server files first. A role with `CREATE` on the database can enable this trusted extension without preloading it.

```sql
CREATE EXTENSION image_metadata;
CREATE TEMP TABLE photos (id bigint, content bytea);
SELECT p.id, m.width, m.height, m.camera_model, m.taken_at,
       image_ai_origin(p.content) AS ai_mark
FROM photos AS p
CROSS JOIN LATERAL image_metadata(p.content) AS m;
```

Load image bytes into the sample table or use an existing photo table. `image_metadata(content)` exposes camera settings and may reveal GPS coordinates. Limit access to those fields when sharing results.

`image_ai_origin(content)` reads a file's own `generated` or `edited` mark. The extension does not verify Content Credentials signatures. A `NULL` result may mean that a site removed the metadata.

### Metadata size in 0.1.1

The reader shares a 16 MiB budget across metadata blocks in one image, including decompressed notes. It can skip a block that exceeds the remaining budget. A missing field alone cannot establish that the source file lacks that field. Install the matching library and SQL files, reconnect and run `ALTER EXTENSION image_metadata UPDATE TO '0.1.1'`. Function signatures and result columns are unchanged.
