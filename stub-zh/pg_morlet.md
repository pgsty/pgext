## 用法

来源：

- [Beta release](https://github.com/merkhet-io/morletdb/releases/tag/v0.4.0-beta.9)

- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/pg_morlet.control)
- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/docs/compatibility.md)
- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.11--0.3.12.sql)
- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.0--0.3.1.sql)
- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/README.md)
- [Official source](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/docs/recording-workflow.md)
- [CHANGELOG.md](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/CHANGELOG.md)
- [pg_morlet--0.3.12--0.3.13.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.12--0.3.13.sql)
- [pg_morlet--0.3.13--0.3.14.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.13--0.3.14.sql)
- [pg_morlet--0.3.14--0.3.15.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.14--0.3.15.sql)
- [pg_morlet--0.3.15--0.3.16.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.15--0.3.16.sql)
- [pg_morlet--0.3.16--0.3.17.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.16--0.3.17.sql)
- [pg_morlet--0.3.17--0.3.18.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.17--0.3.18.sql)
- [spectral-analysis.md](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/docs/spectral-analysis.md)
- [pg_morlet--0.3.18--0.3.19.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.18--0.3.19.sql)
- [pg_morlet--0.3.19--0.3.20.sql](https://github.com/merkhet-io/morletdb/blob/v0.4.0-beta.9/extensions/pg_morlet/sql/pg_morlet--0.3.19--0.3.20.sql)

`pg_morlet` 0.3.20 保存波形记录，并使用有版本标识的 Morlet 特征比较兼容区间。v0.4.0-beta.9 源码标签实际包含该 control/SQL 版本。PostgreSQL 17 是参考平台，18 与最终的 19.0 版本均有功能 CI 覆盖。该扩展仍属实验性质，使用 pgrx 0.19.3。

### 记录与搜索

```sql
CREATE EXTENSION pg_morlet;
SELECT morlet_create_stream_collection('public', 'signals');
SELECT morlet_enable_acquisitions('signals'::regclass);
SELECT morlet_create_acquisition('signals'::regclass, 'run-001', 'motor-1');
```

采集模型在整数纳秒时间线上对齐通道，并记录偏移、时钟来源和不确定度。`morlet_build_acquisition_segments`、`morlet_read_acquisition` 与 `morlet_compare_acquisition` 提供新的对齐工作流。版本化 SQL 文件定义了采集设置与函数签名；执行比较还需要已有记录及构建好的上下文分段。扩展不会重采样通道，也不估算通道间时钟偏移。

### 一致性与权限

摄取和特征发布仍在同一事务中完成。集合表遵循调用者权限和行安全策略，直接修改可能破坏跨表不变量。搜索只比较采样率、通道、单位、窗口及提取器版本兼容的数据。相似度是调查信号，不是经过校准的概率。

### 连续记录与维护

当前流程使用 `morlet_start_recording`、`morlet_append_chunk` / `morlet_append_chunks`、`morlet_read_interval` 和 `morlet_search_interval`。区间读取按调用者权限重组数据块；不兼容或部分不可见的区间会明确报错。可选包络探针需要 `vector`，普通存储和精确搜索不需要。

提供的 SQL 链将 0.3.12 逐步升级到 0.3.20，增加时间锚点、按数据流读取最新记录和匹配解释，并修复时间映射及转储还原后删除时间锚点的问题。更新前先安装匹配的库与 SQL 文件：

```sql
ALTER EXTENSION pg_morlet UPDATE TO '0.3.20';
```

当前标签提供版本化升级链。上游只在 PostgreSQL 17 测试过从旧 alpha 版本升级，18/19 使用全新安装。部分 README 段落仍描述没有升级路径的旧 0.1.0 框架，应以本修订的 control、SQL 升级链和兼容文档为准。保留记录和备份，不要为遵循旧演示而删除已有数据的扩展。

### 解释与校准

SQL 0.3.17 增加按需启用的解释历史。`morlet_enable_interpretation` 为集合启用历史；`morlet_correct_interpretation` 原子修改记录的单位或 `metadata.calibration`，不重写样本；`morlet_interpretation_review` 列出需要复核的标签。启用后，直接修改这些字段也必须有匹配的修订记录。

实验性的校准集分别保存草稿和已批准的不可变修订。批准需要独立角色，写入要求 REPEATABLE READ 或 SERIALIZABLE；尚不支持按历史时点选择或派生特征配置。已有集合在显式启用前保持原有行为。

导出与复制工具尚不能携带解释历史，因此会拒绝包含已修正记录、或包含调用者无权读取的历史的选择。应保留数据库及其备份，不要假设普通样本导出能保留这些修正。

SQL 0.3.18 将校准证据绑定到原始记录，而不是可复用的 ID。删除记录会永久切断引用，之后以相同 ID 创建的记录不能通过行级安全重新暴露旧证据。升级后应对每个 `<collection>_calibration_refs` 表授予写入者 INSERT、读取者 SELECT。调用者无法读取完整历史时，解释修订会被省略或报告未知；缺少证据不等于解释从未变化。样本到时间的映射现按索引读取相邻锚点，无需重建整条记录的时间轴。

### 频谱分析

SQL 0.3.19 增加 `morlet_spectrum`、`morlet_spectrogram`、`morlet_interval_indicators` 和 `morlet_envelope_spectrum`。这些函数从原始区间读取计算，沿用调用者权限、行级安全、覆盖范围和解释校验，不会静默地把派生相似性特征当作原始样本。

单个频谱区间最多接受 4,194,304 个样本，每次调用最多处理 67,108,864 个变换样本。声谱图总计最多处理 268,435,456 个变换样本，每列仍限 67,108,864 个，每列输入区间最多 4,194,304 个样本。应显式调整分段和输出限制，不能假定 FFT 工作量不受限。包络频谱还要求频带选择有效。从 0.3.18 到 0.3.19 的升级只增加函数，不重写已存储的数据块。

### Beta 运行限制

0.4.0-beta.9 发行版使用 SQL 版本 0.3.20，样本数据块格式不变。`morlet_latest` 仍为每条匹配记录返回一行；`morlet_latest_per_stream` 按声明的数据流选择最新记录。此前的持续摄取试验未达到稳定运行和搜索目标，后续调度与最新记录读取修复并不等于确认试验已经成功。应监控包络和验证积压，并针对实际负载验证恢复及查询延迟。

### SQL 0.3.20 边界修复

本次升级替换三个函数，不重写样本块或表。同步 append 拒绝下界不是 1 的数组；时间戳运算扩大中间类型，避免溢出；声谱图 PSD 缩减按 bin 因子归一化，并拒绝非法区间。使用命名的 SQL `window` 参数时须加双引号。原有频谱规模、权限及 beta 验证限制不变。
