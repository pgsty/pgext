## Usage

Sources:

- [spqplugin.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/plugin/spqplugin.html)
- [spqplugin_guc_parameters.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/plugin/spqplugin_guc_parameters.html)
- [spqplugin.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/spqplugin.control)
- [spqplugin--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/spqplugin--1.0.sql)
- [spqplugin.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/src/spqplugin.cpp)
- [guc_spq.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/src/guc_spq.cpp)

`spqplugin` 1.0 supplies SharedEverything Parallel Query for openGauss resource pools. It divides query plans among nodes sharing storage, then gathers results. It requires the matching openGauss kernel, a supported resource-pool topology and xerces-c 3.0 or later; it is distinct from the sharded `spq` extension.

### Enablement

The openGauss 7.0 guide describes an automatically installed module enabled through `shared_preload_libraries`. Keep existing preload entries, add `spqplugin` on participating nodes and restart them. Configure each node's unique `pgxc_node_name`, database port and communication ports, plus an identical `spqplugin.cluster_map`.

Each map entry has the form `pgxc_node_name|ip|port`, and entries are comma-separated. Names must match each node's configuration; the documented port is the database port. Provision the network and shared-storage topology before enabling queries. The default map is empty and `spqplugin.enable_spq` defaults to off.

After an administrator has completed that setup, inspect the session configuration:

```sql
SHOW spqplugin.cluster_map;
SET spqplugin.enable_spq = on;
SHOW spqplugin.enable_spq;
```

Use EXPLAIN on a representative query to check whether a parallel plan is chosen. Enabling the switch alone does not create a working cluster.

### Scope and Limits

The extension supports selected query, index-building and data-modification operations. Controls such as `spqplugin.spq_optimizer_enable_dml` and `spqplugin.spq_enable_btbuild` gate additional paths; review each operation's documented constraints before enabling it.

The control and SQL files retain an extension identity and a `pg_catalog.spqplugin_invoke()` loader entry point. Follow the documented preload path: the guide warns that a manually created extension cannot be dropped. It does not establish that creating the SQL object configures the resource pool.

Insufficient reserved disk space can fail execution. Monitor plans and resources on every participating node. This entry makes no upstream PostgreSQL compatibility claim. The module's own source carries MulanPSL-2.0; retain bundled optimizer notices separately.
