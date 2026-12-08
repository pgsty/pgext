## Usage

Sources:

- [README.md](https://api.pgxn.org/src/flow/flow-3.2.0/README.md)
- [META.json](https://api.pgxn.org/src/flow/flow-3.2.0/META.json)
- [LICENSE](https://api.pgxn.org/src/flow/flow-3.2.0/LICENSE)
- [flow_client.control](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/client/flow_client.control)
- [flow_client--3.2.sql](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/client/flow_client--3.2.sql)

`flow_client` installs the SQL side of pgflow in an application database. It forwards requests to an orchestration database running `flow`, so callbacks and flow submission can live apart from the workflow state. Distribution 3.2.0 installs SQL version 3.2.

### Install the Client

```sql
CREATE EXTENSION flow_client CASCADE;
```

### Callbacks and Transaction Boundaries

Install as a superuser on PostgreSQL 16 or later. It uses the fixed `flow` schema and requires `async_client` from async 5.0.0. Configure the server through `async.server()`, and make the client database an allowed target on the orchestration server when callbacks run there. No preload or restart is required.

Use `flow.create_flow()` for a definition already stored on the server. `flow.push_steps()` and `flow.finish()` can commit the caller's transaction before forwarding; review `_flush_transaction_when_client` for procedures with their own transaction handling. Restrict connection credentials and callback privileges.
