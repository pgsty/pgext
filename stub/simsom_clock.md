## Usage

Sources:

- [LICENSE](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/LICENSE)
- [README.md](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/libs/simsom/db/clock/README.md)
- [simsom_clock.control](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/libs/simsom/db/clock/simsom_clock.control)
- [simsom_clock--1.0.sql](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/libs/simsom/db/clock/simsom_clock--1.0.sql)
- [simsom_clock.c](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/libs/simsom/db/clock/simsom_clock.c)

`simsom_clock` 1.0 assigns monotonically increasing logical timestamps to a SimSoM simulation. A singleton state row serializes allocation. Each value is simulated elapsed milliseconds relative to the configured origin. Install the matching extension files and enable the module as a superuser. No preload is required.

### Assign a Timestamp

```sql
CREATE EXTENSION simsom_clock;

CREATE TABLE action (
    action_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    timestamp bigint NOT NULL DEFAULT simsom_clock_nextval()
);
```

Initialize the singleton state with `simsom_clock_configure_exponential` before inserting rows. Use either the column default with `simsom_clock_nextval` or the `simsom_clock_stamp_timestamp` trigger for a table to allocate a single tick per row. Use the same clock state for the tables that must share ordering.

Protect write access to the clock state and include it when backing up a simulation. Storing the logical tick as `bigint` preserves its exact value.
