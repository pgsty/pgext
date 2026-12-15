## 用法

来源：

- [README.md](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/README.md)
- [multicorn.control](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/multicorn.control)
- [CHANGELOG](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/CHANGELOG)

`multicorn` 3.2 通过继承 `multicorn.ForeignDataWrapper` 的 Python 类访问外部数据。在 Debian 和 Ubuntu 上，请配套安装同版的 `python3-multicorn`。上方链接指向保留 3.2 原始源码的分叉提交 `91d26f01`，尚无官方迁移确认。

### 定义 Python FDW 类

创建一个 PostgreSQL 进程可访问的 Python 模块（例如 `myfdw.py`）：

```python
from multicorn import ForeignDataWrapper

class MyFDW(ForeignDataWrapper):
    def __init__(self, options, columns):
        super().__init__(options, columns)
        self.options = options
        self.columns = columns

    def execute(self, quals, columns):
        """Yield rows as dictionaries. quals contains WHERE pushdown info."""
        yield {"id": 1, "name": "example"}
```

### 创建服务器和外部表

```sql
CREATE EXTENSION multicorn;

CREATE SERVER multicorn_srv FOREIGN DATA WRAPPER multicorn
  OPTIONS (wrapper 'myfdw.MyFDW');

CREATE FOREIGN TABLE my_table (
  id integer,
  name text
)
SERVER multicorn_srv
OPTIONS (
  option1 'value1'
);

SELECT * FROM my_table;
```

`wrapper` 选项指定完全限定的 Python 类名。任何额外选项都会传递给类构造函数的 `options` 参数。

### 内置 FDW 示例

Multicorn 附带了几个可以直接使用或作为参考的 FDW 实现：

- **CsvFdw** -- 读取 CSV 文件
- **ProcessFdw** -- 执行系统命令并解析输出
- **GCalFdw** -- 访问 Google 日历
- **ImapFdw** -- 查询 IMAP 邮箱
- **RssFdw** -- 读取 RSS/Atom 订阅

```sql
CREATE SERVER csv_srv FOREIGN DATA WRAPPER multicorn
  OPTIONS (wrapper 'multicorn.csvfdw.CsvFdw');

CREATE FOREIGN TABLE csvtest (
  col1 text,
  col2 text
)
SERVER csv_srv
OPTIONS (
  filename '/tmp/data.csv',
  skip_header '1',
  delimiter ','
);
```

### 版本说明

Multicorn 3.2 支持基本的 OFFSET/LIMIT 下推和 LDAP 分页，并修复 LDAP 右括号转义问题。上游 3.1 增加 PostgreSQL 18 和 Python 3.13 支持，同时停止支持 PostgreSQL 14 之前的版本。

### 注意事项

上游提示 Python 3.12 下与 PL/Python 混用有兼容风险。PostgreSQL 19 的 PGSTY DEB 修订版 `3.2-2PGSTY` 修复了 Python 初始化问题，两种加载顺序均通过测试。PostgreSQL 15–18 建议分会话使用。实测 PostgreSQL 15 在查询外表后调用 PL/Python 会导致后端进程中止。PostgreSQL 19 的 RPM 环境尚未验证两种顺序，也建议分会话使用。
