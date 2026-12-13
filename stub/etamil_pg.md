## Usage

Sources:

- [README.md](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/README.md)
- [etamil_pg.control](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/etamil_pg.control)
- [Cargo.toml](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/Cargo.toml)
- [lib.rs](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/src/lib.rs)
- [handler.rs](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/src/handler.rs)

`etamil_pg` is an experimental PostgreSQL integration for eTamil, with SQL/control version 0.0.1. It provides expression/program evaluation and the untrusted procedural language `pletamil`. The upstream explicitly calls this a spike, not a finished release; its documented database tests cover Linux x86-64 on PostgreSQL 14, 16 and 17.

### Use

After installing matching files, create the extension as a superuser:

```sql
CREATE EXTENSION etamil_pg;
SELECT etamil_expr('0.1 + 0.2');
SELECT etamil_eval('அச்சு("வணக்கம்");');
CREATE FUNCTION gst_total(amount numeric, rate numeric)
RETURNS numeric LANGUAGE pletamil AS $$
    திரும்பு amount * (1 + rate / 100);
$$;
SELECT gst_total(250.50, 18);
```

Function argument names become program variables; unnamed arguments use `arg1`, `arg2` and so on. Supported values include numeric, integer variants, floating point, text/varchar, boolean and SQL NULL. Arrays, composite results, set-returning functions and OUT/INOUT/VARIADIC arguments are unsupported.

### Safety and Operations

The language and extension are untrusted. A syntax allowlist refuses imports, file/network access and selected host operations, but upstream explicitly does not present it as a security sandbox. Programs have a one-million-instruction limit and a recursion limit of 256; neither limits arbitrary memory allocation or the cost of a single builtin.

The validator checks function bodies when `check_function_bodies` is enabled. Value-dependent failures occur at execution. Function definitions are cached per backend, but each invocation still consults the catalog. Memory allocated by Rust is outside PostgreSQL memory accounting. Long-lived sessions, concurrent use and additional server versions remain unverified upstream. Clock-dependent functions must not be declared immutable. The extension crate declares AGPL-3.0-or-later.
