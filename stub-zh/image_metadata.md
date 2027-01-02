## 用法

来源：

- [README.md](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/README.md)
- [image_metadata.control](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/image_metadata.control)
- [Cargo.toml](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/Cargo.toml)
- [sql/type.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/sql/type.sql)
- [src/lib.rs](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/src/lib.rs)
- [sql/image_metadata--0.1.0--0.1.1.sql](https://github.com/alexadams6ix/pg-image-metadata/blob/98594fdab5419d186d3a4a96ceaf03299598850e/sql/image_metadata--0.1.0--0.1.1.sql)
- [Reader source](https://github.com/alexadams6ix/duckdb-image-metadata/blob/1b11051f1f09decdf3da730af31cecff6b3f37fe/crates/reader/src/source.rs)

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

### 0.1.1 的元数据大小限制

读取器对单张图像的元数据块合计设置 16 MiB 的额度，解压后的内容也会占用额度。超出剩余额度的块可能被跳过，因此结果中缺少字段并不能证明源文件中没有该字段。安装匹配的动态库和 SQL 文件，重新连接后执行 `ALTER EXTENSION image_metadata UPDATE TO '0.1.1'`。函数签名和返回列均保持不变。
