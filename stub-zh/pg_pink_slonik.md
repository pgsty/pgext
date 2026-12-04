## 用法

来源：


- [README.md](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/README.md)
- [pg_pink_slonik.control](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/pg_pink_slonik.control)
- [Makefile](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/Makefile)
- [sql/10_import.sql](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/sql/10_import.sql)
- [sql/60_generate.sql](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/sql/60_generate.sql)
- [LICENSE](https://github.com/dpage/pg_pink_slonik/blob/036d66faf4e3b389fd35c1305907914b7a3e90e5/LICENSE)

`pg_pink_slonik` 0.1.0 在 PostgreSQL 内运行小型 Llama 模型，权重保存在表中，可选择 C 或 SQL 执行引擎。所核对源码支持 UTF-8 数据库中的 PostgreSQL 17–19。该项目处于实验阶段，模型输出可能有误。

### 导入与提问

安装匹配的库与 SQL 文件后，由超级用户启用扩展。它依赖 `plpgsql`，创建固定的 `pink_slonik` 模式，无需共享预加载。

```sql
CREATE EXTENSION pg_pink_slonik;
SELECT pink_slonik.import_model('smollm2-360m', '/srv/models/smollm2-360m');
SELECT pink_slonik.ask('What is PostgreSQL?', 'smollm2-360m', 'c', 120);
```

导入路径由数据库服务器读取。调用者需要超级用户权限或 `pg_read_server_files` 成员资格，服务器操作系统用户也须能读取文件。模型目录采用 Hugging Face 格式，包含 `config.json`、`tokenizer.json` 和单个 bfloat16 `model.safetensors`。支持的架构为 `LlamaForCausalLM`，不能使用 `attention_bias`、`mlp_bias` 或 `rope_scaling`，也不接受分片权重。即使导入成功，字节级 BPE 分词规则不同仍可能导致分词差异；经过测试的是 SmolLM2 系列。

### 生成与权限

`pink_slonik.ask` 接收提示词、模型、引擎、令牌上限及可选系统提示词。默认引擎为 `c`；`sql` 较慢，且还需要数据库的 `TEMPORARY` 权限。省略模型参数时优先使用 `pink_slonik.default_model`，否则选取最近导入的模型。`ask` 假设使用 ChatML；其他模板应通过底层 `pink_slonik.generate` 显式传入令牌 ID。

普通调用者需要模式 `USAGE` 权限，以及对 `model`、`tensor`、`tensor_row`、`vocab`、`merge`、`byte_map` 的 `SELECT` 权限。`SET client_min_messages = debug1` 可显示生成中的令牌；`SET pink_slonik.stats = off` 可关闭耗时提示。应检查应用日志中提示词和生成内容的可见范围。

### 内存与维护

C 引擎在每个后端单独缓存权重，每个参数约占四字节；连接池会放大内存开销。原地修改张量行后，应在受影响会话重置缓存。删除模型会清除调用后端的对应缓存，其他后端在下次调用 C 引擎时发现删除。

```sql
SELECT pink_slonik.c_cache_reset();
```
