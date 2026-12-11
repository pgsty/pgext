## Usage

Sources:

- [databases/pg-decider/README.md](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/README.md)
- [databases/pg-decider/decider.control](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/decider.control)
- [databases/pg-decider/LICENSE](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/LICENSE)
- [databases/pg-decider/sql/decider--0.1.0.sql](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/sql/decider--0.1.0.sql)

`decider` 0.1.0 sends row or column values to an external Strands Decider service for yes/no, choice and score judgments. It is sample code for trusted development environments, using untrusted PL/Python with database-server OS privileges.

### Enable and Query

Use PostgreSQL 14–17 with `plpython3u` and a separately running service. A superuser installs the fixed `decider` schema. The default endpoint is the server-local loopback address; a superuser changes it in `decider.decider_config`.

```sql
CREATE EXTENSION decider CASCADE;
SELECT decider.decider_health();
SELECT decider.decide('My payouts have failed for three days'::text,
                      'This conveys urgency');
```

`decide_prob` returns a probability; `decide_choice` chooses an option; `decide_score` returns an expected ordinal score. `decide_eval` returns JSONB, and `decide_ask` sends several questions about one row. Prefer a necessary column over a whole row to minimize disclosure.

### Access and Operational Limits

Application roles need explicit execution grants on `decider._decider(text,text,text)` and `decider._decider_endpoint()`; diagnostic helpers also restrict execution. The bearer key comes from the server process environment variable `DECIDER_API_KEY`. Non-loopback endpoints require HTTPS when that key is used.

`decider.timeout`, `decider.retries`, `decider.cache`, `decider.max_rows_per_statement` and `decider.truncation` control requests and limits. Results are model-dependent. Requests leave the database and cannot be undone by transaction rollback; the service has no authentication by default. There is no preload requirement.
