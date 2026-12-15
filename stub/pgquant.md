## Usage

Sources:

- [README.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/README.md)
- [Cargo.toml](https://github.com/pranshu05/pgQuant/blob/v0.7.5/Cargo.toml)
- [pgquant.control](https://github.com/pranshu05/pgQuant/blob/v0.7.5/pgquant.control)
- [src/lib.rs](https://github.com/pranshu05/pgQuant/blob/v0.7.5/src/lib.rs)
- [docs/returns.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/returns.md)
- [docs/risk.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/risk.md)
- [docs/volatility.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/volatility.md)
- [docs/covariance.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/covariance.md)
- [docs/factors.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/factors.md)
- [docs/optimization.md](https://github.com/pranshu05/pgQuant/blob/v0.7.5/docs/optimization.md)

`pgquant` 0.7.5 computes portfolio returns, volatility, covariance, value at risk and expected shortfall in PostgreSQL. It also supports factor construction, long-only and unconstrained mean-variance optimization, and Black–Litterman models.

### Core Workflow

```sql
CREATE EXTENSION pgquant;
SELECT pgquant_cumulative_simple_return(ARRAY[0.02,-0.01,0.03]::float8[]);
SELECT pgquant_var_historical(ARRAY[-0.03,0.01,-0.02,0.02]::float8[], 0.95);
SELECT pgquant_es_t(0.001, 0.015, 5.0, 0.95);
```

### Operational Boundaries

Upstream documents PostgreSQL 14–17. The control file permits non-superuser installation but does not mark the extension trusted. No preload is specified. Query-based functions require ordered symbol, date and double-precision price columns; the first observation per symbol has no return. Supply trusted SQL text. Confidence levels, distribution assumptions and input validation affect results; Student-t ES requires degrees of freedom greater than one.

### Volatility and Covariance

`pgquant_rolling_vol` uses an ordered returns query; `pgquant_ewma_vol` returns an array and `pgquant_ewma_lambda_mle` estimates its decay parameter. `pgquant_garch11_normal` and `pgquant_garch11_t` fit GARCH parameters and require at least ten observations. `pgquant_sample_cov` and `pgquant_shrinkage_cov_lw` return asset-pair covariance from complete shared dates, taking a query with symbol, date and double-precision return columns. Input ordering, missing data and distribution assumptions affect the estimates.

```sql
SELECT pgquant_ewma_vol(ARRAY[0.02,-0.01,0.03,-0.02]::float8[], 0.94);
```

### Factor Construction

`pgquant_portfolio_sort(query, num_buckets)` takes exactly symbol TEXT, date DATE and characteristic_value DOUBLE PRECISION columns and returns symbol, date and bucket; bucket 1 contains the lowest values. `pgquant_construct_smb(query)` and `pgquant_construct_hml(query)` consume symbol, date, return DOUBLE PRECISION, size_bucket INT, btm_bucket INT and weight DOUBLE PRECISION. Size buckets are 1/2; book-to-market buckets are 1/2/3. Returns are date with smb_return or hml_return. Prepare a correctly typed, aligned panel and supply trusted SQL text.

```sql
SELECT * FROM pgquant_portfolio_sort(
  $$ SELECT * FROM (VALUES
     ('A'::text, DATE '2026-01-01', 100.0::float8),
     ('B'::text, DATE '2026-01-01', 200.0::float8)
  ) AS panel(symbol, date, characteristic_value) $$, 2);
```

### WML Momentum Factor

`pgquant_construct_wml(query)` consumes symbol TEXT, date DATE, return DOUBLE PRECISION, size_bucket INT, mom_bucket INT and weight DOUBLE PRECISION columns. Momentum buckets are 1 for losers, 2 for neutral and 3 for winners; output is date and wml_return. Build a correctly typed size/momentum panel and supply trusted SQL. Version 0.3.0 includes WML, and unconstrained portfolio optimization is available.

### Unconstrained Portfolio Optimization

`pgquant_mv_optimize_unconstrained` takes expected returns, a flattened row-major covariance matrix, a risk-free rate and positive risk aversion. It returns risky-asset weights; they may be negative and need not sum to one. The residual allocation is to the risk-free asset. This is not a long-only optimizer.

### Portfolio Optimization in 0.5.1

Long-only optimization uses constrained quadratic programming. Black-Litterman functions compute posterior returns/covariance, and 0.5.1 adds Idzorek view-confidence calibration. Risk parity and portfolio risk decomposition in 0.7.1 are described below. Supply dimensionally consistent arrays and valid covariance/confidence inputs. These numerical models do not establish the suitability of a portfolio.

### Risk Parity and Attribution in 0.7.1

`pgquant_risk_parity_optimize` accepts a flattened row-major covariance matrix and returns normalized equal-risk-contribution weights. `pgquant_risk_decomposition` accepts portfolio weights and the covariance matrix and reports portfolio volatility plus marginal, component and percentage risk contributions. Supply dimensionally consistent, valid covariance inputs; mathematical outputs are not investment recommendations.

```sql
SELECT pgquant_risk_parity_optimize(
    ARRAY[0.04, 0.006, 0.006, 0.09]::float8[]);
```

### 0.7.2 Covariance Correction

Version 0.7.2 corrects the variance scaling factor used for Ledoit–Wolf shrinkage covariance. Recompute derived covariance and portfolio results when adopting it; a successful call alone does not imply numerical equivalence with 0.7.1.

### Benchmark and Performance Metrics in 0.7.5

`pgquant_beta` and `pgquant_alpha` consume finite asset/benchmark arrays aligned by date, with nonzero benchmark variance. Alpha is a per-period regression intercept; it is Jensen alpha only when both inputs are excess returns. `pgquant_max_drawdown` consumes time-ordered simple returns, rejecting nonfinite values and returns below -1.

`pgquant_sharpe` uses sample standard deviation. `pgquant_sortino` measures downside deviations below the risk-free rate, averaged over all observations. Both take a per-period risk-free rate and a positive annualization factor; undefined denominators raise errors. These functions cannot detect mismatched dates in input arrays.
