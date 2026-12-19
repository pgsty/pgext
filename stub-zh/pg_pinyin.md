## 用法

来源：

- [v0.0.11](https://github.com/aiyou178/pg_pinyin/releases/tag/v0.0.11)
- [readme.md](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/readme.md)
- [pg_pinyin--0.0.10--0.0.11.sql](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/pg_pinyin--0.0.10--0.0.11.sql)
- [sql/data/NOTICE.md](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/sql/data/NOTICE.md)

- [Upstream source](https://github.com/aiyou178/pg_pinyin/releases/tag/v0.0.9)
- [Upstream source](https://github.com/aiyou178/pg_pinyin/blob/v0.0.9/readme.md)
- [Upstream source](https://github.com/aiyou178/pg_pinyin/blob/v0.0.9/pg_pinyin--0.0.8--0.0.9.sql)

- [pg_pinyin v0.0.8 README](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/readme.md)
- [pg_pinyin v0.0.8 control file](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/pg_pinyin.control)
- [0.0.7 到 0.0.8 升级 SQL](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/pg_pinyin--0.0.7--0.0.8.sql)
- [0.0.8 parallel read-only regression](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/test/pgtap/04_parallel_read_only.sql)
- [0.0.8 implementation](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/src/lib.rs)

pg_pinyin 对中文文本进行拉丁化，并提供分词器和查询辅助工具，适用于搜索应用。使用 pg_pinyin 可以创建稳定的拼音搜索键、分汉字文本或扩展拼音输入为 pg_search 正则表达式查询。

0.0.11 支持 PostgreSQL 15–19。安装对应主版本的库后，再应用随包 SQL 升级脚本。

### 创建扩展

    CREATE EXTENSION pg_pinyin;

该扩展是可重定位的，并不需要 shared_preload_libraries 或服务器重启。

### 拉丁化文本

逐字符拉丁化或使用词感知分割：

    SELECT pinyin_char_romanize('重庆');
    SELECT pinyin_word_romanize('重庆火锅');
    SELECT pinyin_word_romanize('重庆火锅', '_custom');

可选的 suffix 参数用于选择自定义词典表，不是输出分隔符。例如，_custom 对应 pinyin.pinyin_mapping_custom 和 pinyin.pinyin_words_custom，其中的条目优先于内置词典。词模式使用词典分词处理上下文读音。修改这些表后，调用 public.pinyin_clear_suffix_cache('_custom') 清理后缀词典缓存。

### 使用 pg_search 分词器输入

当安装了 pg_search 时，词拉丁化也接受 pg_search 分词器的结果：

    SELECT pinyin_word_romanize(
      description::pdb.icu::text[]
    )
    FROM documents;

该重载返回拉丁化文本；它不暴露每分词一行的 API。在不需要 pg_search 分词的情况下使用纯文本重载。

### 构建一个 pg_search 查询

如果在安装 pg_pinyin 之前已安装了 pg_search，pg_pinyin 提供了一个类型化的重载，返回 pdb.query：

    SELECT *
    FROM documents
    WHERE id @@@ pinyin_regex_phrase(
      'chong qing',
      slope => 1,
      max_expansions => 64,
      generated_pinyin => true
    );

如果未安装 pg_search，则相同的入口点将作为错误报告的占位符而不是静默返回不同类型的值。在升级后按预期顺序安装依赖项并测试函数签名。

### 对象索引

- pinyin_char_romanize(text [, suffix]) 返回基于字符的拼音文本。
- pinyin_word_romanize(text [, suffix]) 返回词典分割的拼音文本。
- pinyin_word_romanize(tokenizer_input [, suffix]) 接受一个 pg_search 分词器结果。
- pinyin_regex_phrase(text, slope, max_expansions, generated_pinyin) 当该集成可用时，构建一个 pg_search 拼音短语查询。
- pinyin_regex_phrase_patterns 是一个内部模式构建辅助函数；请优先使用公共查询函数。

### 运行注意事项

扩展在其 pinyin 模式中自带生成的字符和词字典。将这些表视为由扩展管理的数据，而不是应用程序表。拉丁化是规范化，不是翻译，并且可能需要应用端审查以处理模糊或领域特定的读音。

### 0.0.9 查询模式与批量输入

0.0.9 使用 pgrx 0.20.0，引入本节所述查询模式和批处理接口。当时 PostgreSQL 19 仍为候选版本。

显式撇号可保留 xi'an 等音节边界。pinyin_regex_phrase_mode 增加可选的 full、initials、autocomplete 与 auto 模式；pinyin_phrase 为纯音节字段提供精确原生词项/短语查询。应根据字段编码与用户意图选择模式。pg_search 仍是可选集成，使用其功能时须具备原生短语 API。

pinyin_word_romanize_batch(text[]) 接受独立的纯文本文档，支持 NULL 与可选后缀。导入可采用文档中的 COPY 暂存/批处理流程。内置 Rust 模式解析器无需运行时 SPI，具有 immutable 与 parallel safe 属性；这不意味着依赖词典的所有转写函数都有相同契约。既有默认行为保留，显式模式中的无效输入会报错，不会静默截断后搜索前缀。

### 0.0.10 解析与兼容性

0.0.10 新增 PostgreSQL 19 GA 支持，最低小版本为 15.20、16.16、17.12、18.7 和 19.0，源码构建使用 pgrx 0.20.1。核心扩展不依赖 pg_search；本版的 pg_search 集成单独在 PostgreSQL 18 与 pg_search 0.27.0 上验证。

最长优先解析在存在完整音节序列时可以回溯：tuikuanguize 会解析为 tui kuan gui ze。显式空格、撇号和声调边界仍约束解析。词典查找缓存现在遵循快照与命令状态，并正确处理保存点回滚、词典刷新和后缀表变化。分词器类型转换缓存遵循角色与权限变化，包括返回 SQL NULL 的转换。

### 0.0.11 的内置词典

安装对应的软件包，重新连接后执行 `ALTER EXTENSION pg_pinyin UPDATE TO '0.0.11'`。升级保留已有函数的 OID、生成列和自定义词条。词典表与随包词典一致时，查询可直接读取编译时嵌入的只读副本。修改词条前，可用 `pinyin_dictionary_status()` 查看词典状态。软件包包含词典来源及许可说明。
