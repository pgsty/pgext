## Usage

Sources:

- [README.md](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/README.md)
- [image_metadata.control](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/image_metadata.control)
- [Cargo.toml](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/Cargo.toml)
- [sql/type.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/sql/type.sql)
- [src/lib.rs](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/src/lib.rs)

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
