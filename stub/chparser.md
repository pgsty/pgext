## Usage

Sources:

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/README.md)
- [chparser.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/chparser.control)
- [chparser--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/sql/chparser--1.0.sql)
- [chparser.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/chparser.cpp)
- [COPYRIGHT](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/chparser/COPYRIGHT)

`chparser` 1.0 is an openGauss Chinese text-search parser based on SCWS and adapted from zhparser. It is a distinct extension named `chparser`; its openGauss implementation does not establish compatibility with upstream PostgreSQL.

### Parse and Search

Install the matching openGauss module, SCWS library and dictionaries. A superuser creates the extension. The documented workflow does not require shared preload.

```sql
CREATE EXTENSION chparser;
CREATE TEXT SEARCH CONFIGURATION chinese_demo (PARSER = chparser);
ALTER TEXT SEARCH CONFIGURATION chinese_demo
    ADD MAPPING FOR n,v,a,i,e,l WITH simple;
SELECT * FROM ts_parse('chparser', '数据库全文检索');
SELECT to_tsvector('chinese_demo', '数据库全文检索');
SELECT to_tsquery('chinese_demo', '数据库');
```

Choose token mappings for the application rather than assuming every token class is indexed. The parser callbacks are `chprs_start`, `chprs_getlexeme`, `chprs_end` and `chprs_lextype`; normal applications use text-search configurations.

### Dictionaries and Operations

`chparser.extra_dicts` accepts comma-separated TXT/XDB files under the installation's tsearch_data directory. Later dictionaries have higher priority. Configure it and `chparser.dict_in_memory` before a backend starts; reload server configuration and open new sessions. The punctuation, duality and multi-word options can be changed in a session.

The SQL installation creates `chparser.chprs_custom_word`. Administrators can maintain its word, TF, IDF and attribute fields, then call `sync_chprs_custom_word()` and reconnect. The exact SQL writes database-named dictionary and tag files under the server data directory. It requires server-file access; restrict both table writes and function execution to trusted operators.

Dictionary changes alter tokenization. Recompute stored search vectors and rebuild affected expression indexes when adopting changed segmentation. Preserve custom-word data and external dictionary files explicitly: this SQL does not register the custom-word table with the extension configuration-dump mechanism. The component retains the PostgreSQL license; SCWS has its own terms.
