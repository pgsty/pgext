## 用法

来源：

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/README.md)
- [chparser.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/chparser.control)
- [chparser--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/sql/chparser--1.0.sql)
- [chparser.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/chparser.cpp)
- [COPYRIGHT](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/COPYRIGHT)

`chparser` 1.0 是 openGauss 的中文全文检索解析器，基于 SCWS，并由 zhparser 改编。它具有独立扩展名 `chparser`；这里的 openGauss 实现不代表支持上游 PostgreSQL。

### 分词与搜索

安装匹配的 openGauss 模块、SCWS 库和词典，由超级用户创建扩展。文档中的工作流不要求共享预加载。

```sql
CREATE EXTENSION chparser;
CREATE TEXT SEARCH CONFIGURATION chinese_demo (PARSER = chparser);
ALTER TEXT SEARCH CONFIGURATION chinese_demo
    ADD MAPPING FOR n,v,a,i,e,l WITH simple;
SELECT * FROM ts_parse('chparser', '数据库全文检索');
SELECT to_tsvector('chinese_demo', '数据库全文检索');
SELECT to_tsquery('chinese_demo', '数据库');
```

按应用需要选择词元映射，不能假定所有词类都会索引。解析器回调包括 `chprs_start`、`chprs_getlexeme`、`chprs_end` 和 `chprs_lextype`；普通应用通过全文检索配置使用它。

### 词典与运维

`chparser.extra_dicts` 接受逗号分隔的 TXT/XDB 文件名，文件位于安装目录的 tsearch_data 子目录，后列出的词典优先级更高。它和 `chparser.dict_in_memory` 必须在后端启动前配置；重载服务器配置后建立新会话。标点、二字聚合和复合词选项可以在会话中调整。

安装 SQL 创建 `chparser.chprs_custom_word`。管理员可以维护词语、TF、IDF 和属性字段，再调用 `sync_chprs_custom_word()` 并重新连接。核对的 SQL 在服务器数据目录下写入按数据库命名的词典和标记文件，需要服务器文件访问权限；表写入和函数执行都应限制给可信运维人员。

词典变更会改变分词结果。采用新的分词规则时，应重新计算已保存的搜索向量，并重建受影响的表达式索引。应明确备份自定义词条数据及外部词典文件：本版 SQL 没有将词条表登记到扩展配置转储机制。组件保留 PostgreSQL 许可证，SCWS 另有许可条款。
