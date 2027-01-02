## 用法

来源：

- [README.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/README.md)
- [pgquant.control](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/pgquant.control)
- [Cargo.toml](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/Cargo.toml)
- [docs/optimization.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/optimization.md)
- [docs/returns.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/returns.md)
- [docs/risk.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/risk.md)
- [v0.16.0](https://github.com/pranshu05/pgQuant/releases/tag/v0.16.0)
- [src/spi_helpers.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/spi_helpers.rs)
- [src/lib.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/lib.rs)
- [docs/volatility.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/volatility.md)
- [docs/covariance.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/covariance.md)
- [docs/factors.md](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/docs/factors.md)
- [src/covariance/oas.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/covariance/oas.rs)
- [src/risk/var_es.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/risk/var_es.rs)
- [src/risk/es_backtest.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/risk/es_backtest.rs)
- [src/covariance/nearest_correlation_sql.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/covariance/nearest_correlation_sql.rs)
- [src/optimization/risk_decomposition.rs](https://github.com/pranshu05/pgQuant/blob/197f20823dddf6b0a941a3e840d1091c951856f3/src/optimization/risk_decomposition.rs)

`pgquant` 0.19.0 在 PostgreSQL 中计算投资组合收益率、波动率、协方差、风险价值和预期损失，也提供因子构建、仅做多及无约束均值–方差优化，以及 Black–Litterman 模型。

### 核心用法

```sql
CREATE EXTENSION pgquant;
SELECT pgquant_cumulative_simple_return(ARRAY[0.02,-0.01,0.03]::float8[]);
SELECT pgquant_var_historical(ARRAY[-0.03,0.01,-0.02,0.02]::float8[], 0.95);
SELECT pgquant_es_t(0.001, 0.015, 5.0, 0.95);
```

### 运行边界

上游文档列出 PostgreSQL 15–18。控制文件允许非超级用户安装，但未将扩展标记为可信；没有预加载要求。收益率查询依次返回标的、日期和价格三列。函数按标的和日期排序，跳过每个标的的第一条记录。自 0.7.11 起，查询中的价格、收益率、特征值和权重列都可以是 `DOUBLE PRECISION` 或 `NUMERIC`。后者会转换为双精度，分桶列仍需使用 `INTEGER`。查询文本应来自可信来源。置信水平、分布假设和输入校验会影响结果；Student-t ES 要求自由度大于一。

### 波动率与协方差

`pgquant_rolling_vol` 使用有序的收益率查询，`pgquant_ewma_vol` 返回数组，`pgquant_ewma_lambda_mle` 估计衰减参数。`pgquant_garch11_normal` 与 `pgquant_garch11_t` 拟合 GARCH 参数，至少需要十个观测值。`pgquant_sample_cov` 和 `pgquant_shrinkage_cov_lw` 接收包含标的、日期、收益率三列的查询，基于共同日期的完整数据返回标的对协方差。输入顺序、缺失数据和分布假设都会影响估计。

```sql
SELECT pgquant_ewma_vol(ARRAY[0.02,-0.01,0.03,-0.02]::float8[], 0.94);
```

### 因子构建

`pgquant_portfolio_sort(query, num_buckets)` 要求依次返回 symbol TEXT、date DATE 和 characteristic_value 三列，输出 symbol、date 和 bucket，bucket 1 包含最小值。`pgquant_construct_smb(query)` 与 `pgquant_construct_hml(query)` 接收 symbol、date、return、size_bucket INT、btm_bucket INT 和 weight。规模分桶使用 1/2，账面市值比分桶使用 1/2/3；结果为 date 及 smb_return 或 hml_return。须准备类型正确、时间对齐的面板，且只传入可信 SQL 文本。

```sql
SELECT * FROM pgquant_portfolio_sort(
  $$ SELECT * FROM (VALUES
     ('A'::text, DATE '2026-01-01', 100.0::float8),
     ('B'::text, DATE '2026-01-01', 200.0::float8)
  ) AS panel(symbol, date, characteristic_value) $$, 2);
```

### WML 动量因子

`pgquant_construct_wml(query)` 接收 symbol TEXT、date DATE、return、size_bucket INT、mom_bucket INT 和 weight 列。动量分组 1、2、3 分别表示输家、中性和赢家，输出为 date 与 wml_return。应准备类型正确、按规模与动量分组的数据面板，只传入受信任的 SQL。0.3.0 已实现 WML，无约束组合优化也已提供。

### 无约束投资组合优化

`pgquant_mv_optimize_unconstrained` 接收预期收益、按行展开的协方差矩阵、无风险利率和正的风险厌恶参数，返回风险资产权重。权重可以为负，也不保证总和为一，剩余比例分配给无风险资产。这不是仅做多优化器。

### 0.5.1 的投资组合优化

仅做多优化采用带约束的二次规划；Black-Litterman 函数计算后验收益与协方差，0.5.1 新增 Idzorek 观点置信度校准。0.7.1 的风险平价及组合风险分解见下文。须提供维度一致的数组及有效的协方差和置信度输入。这些数值模型本身不能证明投资组合适用性。

### 0.7.1 的风险平价与归因

`pgquant_risk_parity_optimize` 接收按行展开的协方差矩阵，返回归一化的等风险贡献权重。`pgquant_risk_decomposition` 接收组合权重及协方差矩阵，报告组合波动率，以及边际、成分和百分比风险贡献。须提供维度一致且有效的协方差输入；数学结果不构成投资建议。

```sql
SELECT pgquant_risk_parity_optimize(
    ARRAY[0.04, 0.006, 0.006, 0.09]::float8[]);
```

### 0.7.2 协方差修正

0.7.2 修正了 Ledoit–Wolf 收缩协方差使用的方差缩放因子。升级后应重新计算相关协方差及投资组合结果；调用成功不代表数值与 0.7.1 等价。

### 基准与绩效指标

`pgquant_beta` 和 `pgquant_alpha` 接收按日期对齐的有限资产收益与基准收益数组，要求基准方差非零。Alpha 是每期回归截距，仅当两组输入都是超额收益时才是 Jensen alpha。`pgquant_max_drawdown` 接收按时间排序的简单收益率，拒绝非有限值和小于 -1 的收益率。

`pgquant_sharpe` 使用样本标准差，收益率恒定时会报错。`pgquant_sortino` 度量低于无风险利率的下行偏差，并以全部观测数求平均。两者均接收每期无风险利率和正的年化系数；分母无定义时会报错。这些函数无法检测输入数组中的日期错位。

`pgquant_calmar` 用几何年化收益率除以最大回撤。最大回撤为零时会报错。

### 滚动风险与回测

`pgquant_rolling_var_es` 按标的计算历史 VaR 和 ES，窗口包含当天观测值。做单期样本外回测时，请用每个标的上一期的 VaR 预测本期风险，避免把本期收益纳入预测。

`pgquant_var_backtest` 要求按期对齐收益率与以正数表示的预测损失。仅当 `returns[i] < -var_forecast[i]` 时才记为一次超限。函数返回 Kupiec 无条件覆盖检验、Christoffersen 独立性检验及联合条件覆盖检验的结果，无法计算的统计量和对应的 p 值为 `NULL`。

从 0.13.0 起，`pgquant_shrinkage_cov_oas(query)` 使用 Oracle Approximating Shrinkage 估算协方差。输入查询应依次返回标的、日期和收益率。至少需要两个标的和三个共有观测日，缺失数据会减少有效样本。

### 过滤历史模拟与预期损失回测

0.14.0 和 0.15.0 增加了用于过滤历史模拟的 `pgquant_var_fhs` 和 `pgquant_es_fhs`，以及用于比较预测值和实际收益的 `pgquant_es_backtest`。依次传入三个按同一日期顺序排列的等长数组，最后传入置信水平。收益率保留正负号，风险价值和预期损失预测值均为正数，且预期损失不能低于风险价值。没有超限事件时，`z1` 为 `NULL`。

`pgquant_nearest_correlation` 近似求解邻近的相关矩阵，返回结果与输入之间的距离。`pgquant_risk_decomposition` 现在会拒绝非对称协方差矩阵。

### 0.16.0 的投资组合参数

`pgquant_mdp_optimize` 接收协方差矩阵，求使分散化比率最大的权重。`pgquant_risk_budget_optimize` 还需要一个与资产顺序一致的风险预算数组。调用前先检查输入。此版本拒绝空值组合输入、用于协方差估计的非有限收益率，以及计算组合收益率时共同日期不足的样本。

### 0.19.0 的时间序列与协方差分析

使用 `pgquant_rolling_sharpe` 跟踪连续窗口的夏普比率。检查分布时，`pgquant_jarque_bera` 返回偏度和超额峰度。可先用 `pgquant_rmt_spectrum` 检查特征值，再用 `pgquant_cov_rmt` 对协方差矩阵降噪。
