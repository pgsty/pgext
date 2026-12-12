-- Project package coordinates onto individual Universe members. Most members
-- reuse the cached family cell. A different native binary (or a kernel bundle
-- without a matrix row) needs its own repository evidence.
WITH coordinates AS (
    SELECT u.name AS ext, u.pkg, p.pg, p.os, p.name AS family_name,
           p.state AS family_state, p.org, p.version, p.count,
           CASE o.os_type WHEN 'rpm' THEN u.rpm_pkg ELSE u.deb_pkg END AS pattern,
           CASE o.os_type WHEN 'rpm' THEN u.rpm_pg ELSE u.deb_pg END AS majors
    FROM pgext.universe u JOIN pgext.pkg p USING (pkg) JOIN pgext.os o ON o.os = p.os
    WHERE u.packaged
    UNION ALL
    SELECT u.name, u.pkg, pg.pg, o.os, NULL, 'MISS', NULL, NULL, NULL,
           CASE o.os_type WHEN 'rpm' THEN u.rpm_pkg ELSE u.deb_pkg END,
           CASE o.os_type WHEN 'rpm' THEN u.rpm_pg ELSE u.deb_pg END
    FROM pgext.universe u CROSS JOIN pgext.active_pg pg CROSS JOIN pgext.os o
    WHERE o.active AND NOT u.packaged AND u.kernel = 'polardb'
      AND u.rpm_pkg = 'polardb-$v' AND u.deb_pkg = 'polardb-$v'
), targets AS (
    SELECT c.*, CASE WHEN pg = ANY(majors) THEN
        split_part(replace(replace(pattern, '*', ''), '$v', pg::text), ' ', 1)
    END AS name FROM coordinates c
)
SELECT t.ext, t.pkg, t.pg, t.os, t.name,
       CASE WHEN t.name IS NULL THEN 'N/A'::pgext.pkg_state
            WHEN t.name = t.family_name THEN t.family_state
            WHEN b.count > 0 THEN 'AVAIL'::pgext.pkg_state
            WHEN t.family_state = 'N/A' THEN t.family_state ELSE 'MISS'::pgext.pkg_state END AS state,
       CASE WHEN t.name = t.family_name THEN t.org ELSE b.org END AS org,
       CASE WHEN t.name = t.family_name THEN t.version ELSE b.version END AS version,
       CASE WHEN t.name = t.family_name THEN t.count ELSE b.count END AS count
FROM targets t LEFT JOIN LATERAL (
    SELECT r.org, b.version, count(*) OVER () AS count
    FROM pgext.bin b JOIN pgext.repository r ON r.id = b.repo
    WHERE t.name IS DISTINCT FROM t.family_name AND b.name = t.name AND b.pg = t.pg AND b.os = t.os
    ORDER BY pgext.package_version_key(b.ver, r.type) DESC NULLS LAST, b.repo, b.file LIMIT 1
) b ON true
