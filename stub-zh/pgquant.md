## 用法

来源：

- [Official release source](https://github.com/pranshu05/pgQuant/releases/tag/v0.7.2)

- [Official source](https://github.com/pranshu05/pgQuant/blob/v0.7.2/docs/optimization.md)
- [Official source](https://github.com/pranshu05/pgQuant/blob/v0.7.1/Cargo.toml)
- [Official source](https://github.com/pranshu05/pgQuant/blob/v0.7.1/pgquant.control)

- [docs/optimization.md](https://github.com/pranshu05/pgQuant/blob/2e9ccbef42a5e121224831b02854005e4736f457/docs/optimization.md)
- [Cargo.toml](https://github.com/pranshu05/pgQuant/blob/2e9ccbef42a5e121224831b02854005e4736f457/Cargo.toml)
- [src/lib.rs](https://github.com/pranshu05/pgQuant/blob/2e9ccbef42a5e121224831b02854005e4736f457/src/lib.rs)

- [docs/factors.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/factors.md)
- [docs/volatility.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/volatility.md)
- [docs/covariance.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/covariance.md)
- [pgquant.control](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/pgquant.control)
- [README.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/README.md)
- [Cargo.toml](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/Cargo.toml)
- [src/lib.rs](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/src/lib.rs)
- [docs/returns.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/returns.md)
- [docs/risk.md](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/risk.md)
- [Portfolio optimization](https://github.com/pranshu05/pgQuant/blob/cbb28e372b248cff7c28f0b989f478180b1d99e9/docs/optimization.md)

`pgquant` 0.7.2 在 PostgreSQL 中计算投资组合收益率、波动率、协方差、风险价值和预期损失，也提供因子构建、仅做多及无约束均值–方差优化，以及 Black–Litterman 模型。

### 核心用法

```sql
CREATE EXTENSION pgquant;
SELECT pgquant_cumulative_simple_return(ARRAY[0.02,-0.01,0.03]::float8[]);
SELECT pgquant_var_historical(ARRAY[-0.03,0.01,-0.02,0.02]::float8[], 0.95);
SELECT pgquant_es_t(0.001, 0.015, 5.0, 0.95);
```

### 运行边界

上游文档列出 PostgreSQL 14–17。控制文件允许非超级用户安装，但未将扩展标记为可信；没有预加载要求。基于查询的函数要求按顺序返回标的、日期和双精度价格三列，每个标的的首条记录不产生收益率。查询文本应来自可信来源。置信水平、分布假设和输入校验会影响结果；Student-t ES 要求自由度大于一。

### 波动率与协方差

`pgquant_rolling_vol` 使用有序的收益率查询，`pgquant_ewma_vol` 返回数组，`pgquant_ewma_lambda_mle` 估计衰减参数。`pgquant_garch11_normal` 与 `pgquant_garch11_t` 拟合 GARCH 参数，至少需要十个观测值。`pgquant_sample_cov` 和 `pgquant_shrinkage_cov_lw` 接收包含标的、日期、双精度收益率三列的查询，基于共同日期的完整数据返回标的对协方差。输入顺序、缺失数据和分布假设都会影响估计。

```sql
SELECT pgquant_ewma_vol(ARRAY[0.02,-0.01,0.03,-0.02]::float8[], 0.94);
```

### 因子构建

`pgquant_portfolio_sort(query, num_buckets)` 要求依次返回 symbol TEXT、date DATE 和 characteristic_value DOUBLE PRECISION 三列，输出 symbol、date 和 bucket，bucket 1 包含最小值。`pgquant_construct_smb(query)` 与 `pgquant_construct_hml(query)` 接收 symbol、date、return DOUBLE PRECISION、size_bucket INT、btm_bucket INT 和 weight DOUBLE PRECISION。规模分桶使用 1/2，账面市值比分桶使用 1/2/3；结果为 date 及 smb_return 或 hml_return。须准备类型正确、时间对齐的面板，且只传入可信 SQL 文本。

```sql
SELECT * FROM pgquant_portfolio_sort(
  $$ SELECT * FROM (VALUES
     ('A'::text, DATE '2026-01-01', 100.0::float8),
     ('B'::text, DATE '2026-01-01', 200.0::float8)
  ) AS panel(symbol, date, characteristic_value) $$, 2);
```

### WML 动量因子

`pgquant_construct_wml(query)` 接收 symbol TEXT、date DATE、return DOUBLE PRECISION、size_bucket INT、mom_bucket INT 和 weight DOUBLE PRECISION 列。动量分组 1、2、3 分别表示输家、中性和赢家，输出为 date 与 wml_return。应准备类型正确、按规模与动量分组的数据面板，只传入受信任的 SQL。0.3.0 已实现 WML，无约束组合优化也已提供。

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
