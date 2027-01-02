## Usage

Sources:

- [pg_gaps--0.2.0--0.2.1.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/pg_gaps--0.2.0--0.2.1.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/CHANGELOG.md)
- [pg_gaps--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.0/pg_gaps--0.1.0--0.2.0.sql)
- [README.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/README.md)


- [pg_gaps.control](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/pg_gaps.control)
- [pg_gaps--0.2.0.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.0/pg_gaps--0.2.0.sql)
- [ROADMAP.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/ROADMAP.md)
- [doc/DESIGN.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/doc/DESIGN.md)
- [LICENSE](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/LICENSE)

`pg_gaps` is an experimental Bayesian-model extension for incomplete relational data. Version 0.2.1 contains model catalogs, exact inference, optional sampling and conditional-probability learning. The control, installation SQL and changelog identify 0.2.1; the README status heading still says 0.1.0. It targets PostgreSQL 17–19 and installs in the fixed `gaps` schema.

### Define a Small Model

Create the extension as a superuser. Model functions use the caller's table permissions and the catalogs apply role-based row security.

```sql
CREATE EXTENSION pg_gaps;
CREATE TABLE observations (id integer PRIMARY KEY, state text);
INSERT INTO observations VALUES (1, 'yes'), (2, NULL);
SELECT gaps.create_model('example');
SELECT gaps.declare_attribute(
  'example', 'observations', 'state', ARRAY['yes', 'no']);
SELECT gaps.add_stripe('example', 'state', 'observations', 'state');
SELECT gaps.add_factor(
  'example', 'prior', 'state', ARRAY[]::text[], ARRAY[0.6,0.4]::float8[]);
SELECT * FROM gaps.validate('example');
SELECT * FROM gaps.marginals('example');
SELECT * FROM gaps.impute('example');
```

A declared attribute has a finite domain; entity keys default to the table's primary key. Stripes identify groups of random variables, factors attach conditional-probability tables, and parent mappings connect related entities. `gaps.set_cpt()` replaces a factor's probabilities; `gaps.learn_cpts()` estimates them from complete observations with optional additive smoothing.

### Interpret Results

`gaps.marginals()` reports a distribution for each missing value. Variables in one component can be correlated, so multiplying their marginal probabilities does not produce the joint distribution. `gaps.impute()` returns the joint most likely assignment for exact components. With sampling it returns per-variable marginal choices, not a joint optimum, and the joint-probability field is NULL.

Inference defaults to exact computation or an error when resource bounds are exceeded. Positive `gaps.samples` enables sampling for components beyond those bounds; agreement between chains is not proof of correctness. `gaps.max_factor_cells` and `gaps.max_total_cells` bound inference allocations.

### Boundaries

The catalog tables and their sequences are registered for dump/restore. Data is read under caller privileges; learned probabilities become visible to roles allowed to read the model. Treat the learned model as data that can disclose information about its training observations.

Schema changes can invalidate model assumptions, and constants whose input depends on session settings remain an open issue. Validation is conservative and a failed structural proof does not always establish an invalid grounded model. Inference creates temporary tables and does not run on a hot standby. Keep model backups and test upgrades in an isolated database.

### Learning and 0.2.0 Upgrade

Counts use Dirichlet smoothing or per-cell priors from `gaps.set_prior`; `method => 'em'` also learns from missing observations. `gaps.set_frozen` preserves selected CPTs. Composite models use `gaps.add_member` and infer the combined network; logistic and noisy-OR parameters are not learned. EM's `tol` now means an absolute estimate of CPT-probability error, not relative objective change. Its default is 1e-6, `max_iterations` defaults to 500, and the new `last_change` output reports objective change in nats.

The supplied upgrade handles both released 0.1.0 and the earlier d35680c catalog. Install the matching library and close all old backends, including poolers; run the update from a fresh connection. Views/functions depending on changed signatures or results can block the atomic update. Save their definitions, deliberately drop and recreate the dependents, and review new result columns; do not use CASCADE as a shortcut.

```sql
ALTER EXTENSION pg_gaps UPDATE TO '0.2.0';
```

Model data is retained. Existing table REVOKEs survive, but recreated functions regain PUBLIC EXECUTE, so reapply restrictions. Upgrading d35680c also creates `gaps.model_member` with default grants that may need restriction. The new library refuses incompatible old SQL for C operations until the update is complete.

### Sampling in 0.2.1

Each Gibbs chain now discards at least 1,000 initial sweeps even for small `gaps.samples` values. After installing the new library, reconnect or restart, then run `ALTER EXTENSION pg_gaps UPDATE` in each database. This preserves existing models and aligns the catalog version with the library.
