## 用法

来源：

- [COPYING.LESSER](https://github.com/brahle/croatian-stemmer/blob/3838b9c2cf011d7499e5a38f4d73de64440ca198/COPYING.LESSER)

- [README.md](https://github.com/brahle/croatian-stemmer/blob/3838b9c2cf011d7499e5a38f4d73de64440ca198/README.md)
- [dict_croatian_stem.control](https://github.com/brahle/croatian-stemmer/blob/3838b9c2cf011d7499e5a38f4d73de64440ca198/pg/dict_croatian_stem.control)
- [dict_croatian_stem--1.0.sql](https://github.com/brahle/croatian-stemmer/blob/3838b9c2cf011d7499e5a38f4d73de64440ca198/pg/dict_croatian_stem--1.0.sql)

`dict_croatian_stem` 添加克罗地亚语词干字典与全文检索配置。所核对源码声明扩展版本为 1.0，并测试了 PostgreSQL 15–18。这是 C 扩展，没有额外运行时依赖，也无需预加载。

### 检索克罗地亚语文本

服务端文件安装完成后，具有数据库 CREATE 权限的角色即可安装这个受信任扩展。

```sql
CREATE EXTENSION dict_croatian_stem;
SELECT ts_lexize('croatian_stem', 'gradovima');
SELECT to_tsvector('croatian', 'Lijepe kuće u velikom gradu')
       @@ to_tsquery('croatian', 'kuća & grad');
```

字典将屈折变化后的单词还原为词干。扩展创建 `croatian_stem_template` 模板、`croatian_stem` 字典与 `croatian` 配置；文档索引和查询处理应使用相同配置。

### 停用词与维护

内置停用词始终会被丢弃。如需添加自定义列表，先将文件安装到服务器的全文检索数据目录，再创建独立字典：

```sql
CREATE TEXT SEARCH DICTIONARY my_croatian_stem (
    TEMPLATE = croatian_stem_template,
    StopWords = my_croatian
);
```

该字典读取 `my_croatian.stop`；仅创建字典不会替换现有检索配置的映射，采用时还需将相关词元类别映射到新字典。词干规则或停用词行为变化后，应重新计算已保存的检索向量并重建相关索引。词干提取是启发式处理，不代表语义等价。源码采用 LGPL-3.0-or-later 许可。
