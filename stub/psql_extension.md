## Usage

Sources:

- [README.md](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/README.md)
- [psql_extension.control](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension.control)
- [psql_extension--1.0.sql](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension--1.0.sql)
- [psql_extension.c](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension.c)

`psql_extension` 1.0 is a research prototype for named simulation clocks. It stores logical millisecond counters in a table and advances each counter by a sampled Gaussian step, clamped to a positive minimum. Upstream explicitly warns that this prototype is not validated for production; no supported PostgreSQL major range is documented.

### Core Workflow

Install the compiled library and SQL files, then create the extension with a privileged role. The actual SQL argument names have a leading p_ prefix; positional arguments avoid the mismatched names in the upstream README example.

```sql
CREATE EXTENSION psql_extension;
SELECT sim_clock_create('simulation', 0, 250, 40, 1);
SELECT sim_clock_nextval('simulation');
SELECT sim_clock_peek('simulation');
SELECT sim_clock_set_distribution('simulation', 100, 10, 1);
```

`psql_normal_step` is the native random-step helper. `psql_extension_clocks` stores counters and distribution settings. Every advance updates one row in the current transaction, so rollback reverses it and concurrent calls to the same clock contend on that row. These values are simulation ticks, not wall-clock timestamps or PostgreSQL sequence semantics.

### Limits

Use trusted schemas on the search path and explicitly review table/function grants; the SQL helpers use unqualified object names and caller privileges. The random generator is not cryptographic. Clamping distorts the distribution's lower tail, and extreme values can overflow the counter. The installation SQL does not mark the clock table as extension configuration for dumps, so preserve and restore clock contents explicitly if experiments need them. The source declares CC-BY-NC-4.0; use the original terms when sharing the prototype.
