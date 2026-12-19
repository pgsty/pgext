"""Export the seven tracked catalogs from one read-only PostgreSQL snapshot."""
import fcntl
import os
import stat
import subprocess
import tempfile
from pathlib import Path

ORDER = {
    "pg": "pg DESC",
    "os": ("os_major, CASE WHEN os_code IN ('el10','d11','u22') THEN "
           "CASE os_arch WHEN 'aarch64' THEN 0 ELSE 1 END ELSE "
           "CASE os_arch WHEN 'x86_64' THEN 0 ELSE 1 END END, "
           'os COLLATE "C"'),
    "category": "id",
    "repository": 'id COLLATE "C"',
    "extension": "id",
    "universe": "id",
    # Match bin/changelog.py's package ordering on every database locale.
    "changelog": 'ds DESC, pkg COLLATE "C"',
}


def dump_catalog(destination, pgurl):
    directory = os.open(destination, os.O_RDONLY)
    try:
        fcntl.flock(directory, fcntl.LOCK_EX)
        with tempfile.TemporaryDirectory(dir=destination) as temporary:
            stage = Path(temporary)
            commands = ["BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;"]
            for table, order in ORDER.items():
                commands.append(
                    rf"\copy (SELECT * FROM pgext.{table} ORDER BY {order}) "
                    f"TO '{table}.csv' WITH (FORMAT csv, HEADER)"
                )
            commands.append("COMMIT;")
            result = subprocess.run(
                ["psql", "-X", "-q", "-v", "ON_ERROR_STOP=1", "-d", pgurl],
                cwd=stage, text=True, input="\n".join(commands) + "\n",
            )
            if result.returncode:
                raise SystemExit(result.returncode)

            files = [table + ".csv" for table in ORDER]
            for name in files:
                target = destination / name
                if target.exists():
                    os.link(target, stage / (name + ".old"))
                    (stage / name).chmod(stat.S_IMODE(target.stat().st_mode))
            replaced = []
            try:
                for name in files:
                    os.replace(stage / name, destination / name)
                    replaced.append(name)
            except OSError:
                for name in reversed(replaced):
                    previous = stage / (name + ".old")
                    if previous.exists():
                        os.replace(previous, destination / name)
                    else:
                        (destination / name).unlink()
                raise
    finally:
        os.close(directory)


if __name__ == "__main__":
    dump_catalog(Path("db"), os.environ.get("PGURL") or "postgres:///pgext")
