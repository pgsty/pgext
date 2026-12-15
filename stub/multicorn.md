## Usage

Sources:

- [README.md](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/README.md)
- [multicorn.control](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/multicorn.control)
- [CHANGELOG](https://github.com/ShaheedHaque/multicorn2/blob/91d26f01a3ab6da47770fe1a530d184e7ebe11ee/CHANGELOG)

`multicorn` 3.2 lets PostgreSQL query foreign data using Python classes derived from `multicorn.ForeignDataWrapper`. Install the matching `python3-multicorn` package on Debian and Ubuntu. The linked fork preserves the 3.2 source at `91d26f01`. An official move has not been confirmed.

### Define a Python FDW Class

Create a Python module (e.g., `myfdw.py`) accessible to the PostgreSQL process:

```python
from multicorn import ForeignDataWrapper

class MyFDW(ForeignDataWrapper):
    def __init__(self, options, columns):
        super().__init__(options, columns)
        self.options = options
        self.columns = columns

    def execute(self, quals, columns):
        """Yield rows as dictionaries. quals contains WHERE pushdown info."""
        yield {"id": 1, "name": "example"}
```

### Create Server and Foreign Table

```sql
CREATE EXTENSION multicorn;

CREATE SERVER multicorn_srv FOREIGN DATA WRAPPER multicorn
  OPTIONS (wrapper 'myfdw.MyFDW');

CREATE FOREIGN TABLE my_table (
  id integer,
  name text
)
SERVER multicorn_srv
OPTIONS (
  option1 'value1'
);

SELECT * FROM my_table;
```

The `wrapper` option specifies the fully qualified Python class name. Any additional options are passed to the class constructor's `options` parameter.

### Built-in FDW Examples

Multicorn ships with several example FDW implementations that can be used directly or as reference:

- **CsvFdw** -- read CSV files
- **ProcessFdw** -- execute system commands and parse output
- **GCalFdw** -- access Google Calendar
- **ImapFdw** -- query IMAP mailboxes
- **RssFdw** -- read RSS/Atom feeds

```sql
CREATE SERVER csv_srv FOREIGN DATA WRAPPER multicorn
  OPTIONS (wrapper 'multicorn.csvfdw.CsvFdw');

CREATE FOREIGN TABLE csvtest (
  col1 text,
  col2 text
)
SERVER csv_srv
OPTIONS (
  filename '/tmp/data.csv',
  skip_header '1',
  delimiter ','
);
```

### Version Notes

Multicorn 3.2 adds basic OFFSET/LIMIT pushdown and LDAP paging support, and fixes LDAP right-parenthesis escaping. Upstream 3.1 added PostgreSQL 18 and Python 3.13 support while dropping PostgreSQL versions before 14.

### Caveats

Upstream warns about mixing Multicorn with PL/Python under Python 3.12. On PostgreSQL 19, the PGSTY DEB revision `3.2-2PGSTY` fixes Python initialization and passed tests with either load order. On PostgreSQL 15–18, use separate sessions. Calling PL/Python after a foreign table query terminated a PostgreSQL 15 backend in testing. Use separate sessions on PostgreSQL 19 RPM builds until both orders have been verified there.
