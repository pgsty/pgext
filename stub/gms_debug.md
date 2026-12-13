## Usage

Sources:

- [gms_debug.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_debug/gms_debug.control)
- [gms_debug--1.0.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_debug/gms_debug--1.0.sql)
- [gms_debug.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_debug.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)

`gms_debug` 1.0 provides server-side PL/SQL debugging in standalone openGauss. It requires the openGauss debugging runtime and the `gs_role_pldebugger` privilege; no upstream PostgreSQL compatibility is asserted.

### Two-Session Workflow

Install the extension as an administrator:

```sql
CREATE EXTENSION gms_debug;
```

The target session initializes the debugger and keeps that connection open:

```sql
SELECT * FROM gms_debug.initialize('demo_debug');
```

A second, authorized debugging session attaches to that identifier:

```sql
SET behavior_compat_options = 'proc_outparam_override';
SELECT * FROM gms_debug.attach_session('demo_debug');
```

Use `gms_debug.set_breakpoint` with the program information and line number, then `gms_debug.continue` to resume execution and obtain stop information. `gms_debug.get_runtime_info` reports the current line, stack depth and stop reason. The debugger finishes with `gms_debug.detach_session`; the target can disable debugging with `gms_debug.debug_off`.

### Privileges and Limits

An administrator grants the debugger role only to intended operators. Debugging controls another session and can pause its work; use dedicated diagnostic sessions. The compatibility option is required on the debugging side. Diagnostic trace output and the fuzzy/iteration breakpoint parameters are documented as unsupported; continue-event mask combinations are also unsupported. The fixed `gms_debug` schema cannot be relocated. CASCADE removal deletes dependent objects.
