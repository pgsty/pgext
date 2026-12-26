## 用法

来源：

- [README.md](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/README.md)
- [image_metadata.control](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/image_metadata.control)
- [Cargo.toml](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/Cargo.toml)
- [sql/type.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/sql/type.sql)
- [src/lib.rs](https://github.com/alexadams6ix/pg-image-metadata/blob/6116d243fa423d2921bd4e8bac5789aa58b512a9/src/lib.rs)

`image_metadata` 从 PostgreSQL 15–19 中以 `bytea` 保存的图像提取 EXIF、XMP 等元数据。它支持 JPEG、PNG、WebP、HEIC、AVIF 和 TIFF，也能读取 GIF 尺寸。先安装服务端文件。对数据库有 `CREATE` 权限的角色可以启用这个可信扩展，无需预加载。

```sql
CREATE EXTENSION image_metadata;
CREATE TEMP TABLE photos (id bigint, content bytea);
SELECT p.id, m.width, m.height, m.camera_model, m.taken_at,
       image_ai_origin(p.content) AS ai_mark
FROM photos AS p
CROSS JOIN LATERAL image_metadata(p.content) AS m;
```

向示例表写入图像字节，或改用现有照片表。`image_metadata(content)` 返回相机参数，也可能包含 GPS 坐标。共享结果时应限制这些字段的访问权限。

`image_ai_origin(content)` 读取文件声明的 `generated` 或 `edited` 标记。扩展不会校验内容凭证的签名。返回 `NULL` 可能是因为网站移除了元数据。
