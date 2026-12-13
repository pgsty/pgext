## Usage

Sources:

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/README.md)
- [assessment.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment.control)
- [assessment--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment--1.0.sql)
- [assessment.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment.cpp)

`assessment` 1.0 supplies the SQL compatibility assessment module used by the openGauss `gs_assessment` executable. It evaluates source SQL against an actual openGauss database. The module and executable must match the kernel; no upstream PostgreSQL compatibility is asserted.

### Evaluate SQL

Install the module, control/SQL files and companion executable. Use a dedicated evaluation database with an appropriate privileged operator. For an existing database named evaluation:

```bash
gs_assessment -p 5432 -d evaluation -f input.sql -o result.html
```

The tool creates required extensions in the selected database. Alternatively, its compatibility-mode option creates a separate evaluation database and leaves that database for the operator to remove. Do not use a production database as an evaluation scratch area: the assessment includes execution checks as well as parsing.

The SQL extension exports the native helper `ast_support(text)` returning an integer classification. The executable presents classifications and error explanations as an HTML report.

### Interpretation and Limits

Input is SQL text separated by semicolons. Hash-prefixed comments are unsupported; replace them with SQL comments before assessment. Procedure/function analysis checks definition validity and body syntax, rather than proving runtime behavior.

A fully compatible result can depend on preceding SQL and objects present in the evaluation database. A syntax-compatible result can still fail because of unsupported data types or missing functions. Unsupported assessment and ignored statements are separate outcomes. Matching compatibility plugins can improve diagnostics, but their own database-mode requirements still apply.

Protect connection credentials, source SQL and generated reports. Review the objects and database left by the tool. Compatibility assessment does not prove semantic equivalence, performance or migration safety. The module declares MulanPSL-2.0.
