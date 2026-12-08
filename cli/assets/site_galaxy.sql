-- The Galaxy's downloadable JSON and direct-open JS share this projection.
-- Dates describe the catalog snapshot, so unchanged inputs yield identical files.
WITH snapshot AS (
    SELECT greatest(max(mtime), max(checked_at))::date AS day FROM pgext.universe
), targets AS (
    SELECT (SELECT count(*) FROM pgext.active_pg) * (SELECT count(*) FROM pgext.active_os) AS total
), slots AS (
    SELECT pkg, count(*) AS n FROM pgext.pkg
    JOIN pgext.active_pg USING (pg) JOIN pgext.active_os USING (os)
    WHERE state = 'AVAIL' GROUP BY pkg
), facts AS (
    SELECT u.*, s.day, targets.total,
           coalesce(catalog.repo, u.extra->>'repo', u.rpm_repo, u.deb_repo, 'n/a') AS repo,
           coalesce(cardinality(u.rpm_pg), 0) > 0 AS rpm,
           coalesce(cardinality(u.deb_pg), 0) > 0 AS deb,
           CASE WHEN u.packaged THEN coalesce(slots.n, 0) ELSE 0 END AS nslots,
           rank() OVER (ORDER BY u.stars DESC NULLS LAST) AS rank,
           coalesce(cardinality(u.requires), 0) AS dependencies,
           coalesce(cardinality(u.required_by), 0) AS dependents,
           coalesce(cardinality(u.pg_ver), 0) AS majors,
           extract(year FROM age(s.day, u.last_active))::int AS activity_age,
           extract(year FROM age(s.day, u.last_release))::int AS release_age,
           CASE u.kind WHEN 'standard' THEN 'Standard Extension' WHEN 'preload' THEN 'Preload Extension'
                WHEN 'puresql' THEN 'Pure SQL Extension' WHEN 'headless' THEN 'Headless / Metadata'
                ELSE 'Unknown Type' END AS type_label
    FROM pgext.universe u CROSS JOIN snapshot s CROSS JOIN targets
    LEFT JOIN slots USING (pkg)
    LEFT JOIN pgext.ext catalog ON catalog.id = u.id
), nodes AS (
    SELECT f.id, f.stars, to_jsonb(node) AS node, dim.values AS dimensions
    FROM facts f
    CROSS JOIN LATERAL (SELECT jsonb_object_agg(k, v) AS values FROM (VALUES
        ('category', coalesce(category, 'Unknown')), ('language', coalesce(lang, 'Unknown')),
        ('license', coalesce(license, 'Unknown')), ('extensionType', type_label),
        ('cloudVendor', coalesce(vendor, 'No cloud vendor')), ('kernelFork', coalesce(kernel, 'Core PostgreSQL')),
        ('repo', repo), ('catalogStatus', CASE WHEN packaged THEN 'Packaged' ELSE 'Unpackaged' END),
        ('packageAvailability', CASE WHEN rpm AND deb THEN 'RPM + DEB' WHEN rpm THEN 'RPM only' WHEN deb THEN 'DEB only' ELSE 'No package' END),
        ('binaryRepo', CASE WHEN rpm AND deb AND rpm_repo = deb_repo THEN rpm_repo || ' RPM + DEB'
                           WHEN rpm OR deb THEN concat_ws(' + ', CASE WHEN rpm THEN rpm_repo || ' RPM' END, CASE WHEN deb THEN deb_repo || ' DEB' END)
                           ELSE 'No binary repo' END),
        ('pgCoverage', CASE majors WHEN 0 THEN 'No PG major metadata' WHEN 1 THEN '1 PG major' ELSE majors || ' PG majors' END),
        ('starTier', CASE WHEN stars IS NULL THEN 'Unknown' WHEN stars >= 10000 THEN 'T0: 10,000+ stars' WHEN stars >= 1000 THEN 'T1: 1,000-9,999 stars' WHEN stars >= 100 THEN 'T2: 100-999 stars' WHEN stars >= 10 THEN 'T3: 10-99 stars' ELSE 'T4: 0-9 stars' END),
        ('watchTier', CASE WHEN watchers IS NULL THEN 'Unknown' WHEN watchers >= 100 THEN 'T0: 100+ watchers' WHEN watchers >= 50 THEN 'T1: 50-99 watchers' WHEN watchers >= 10 THEN 'T2: 10-49 watchers' WHEN watchers >= 1 THEN 'T3: 1-9 watchers' ELSE 'T4: 0 watchers' END),
        ('forkTier', CASE WHEN forks IS NULL THEN 'Unknown' WHEN forks >= 1000 THEN 'T0: 1,000+ forks' WHEN forks >= 100 THEN 'T1: 100-999 forks' WHEN forks >= 10 THEN 'T2: 10-99 forks' WHEN forks >= 1 THEN 'T3: 1-9 forks' ELSE 'T4: 0 forks' END),
        ('lastUpdated', CASE WHEN activity_age IS NULL THEN 'Unknown' WHEN activity_age < 1 THEN 'Within 1 year' WHEN activity_age >= 10 THEN '10+ years' ELSE format('%s-%s years', activity_age, activity_age + 1) END),
        ('lastRelease', CASE WHEN release_age IS NULL THEN 'Unknown' WHEN release_age < 1 THEN 'Within 1 year' WHEN release_age >= 10 THEN '10+ years' ELSE format('%s-%s years', release_age, release_age + 1) END),
        ('contrib', CASE contrib WHEN true THEN 'PostgreSQL contrib' WHEN false THEN 'External extension' ELSE 'Contrib unknown' END),
        ('lead', CASE WHEN name = lead_ext THEN 'Lead extension' ELSE 'Alias / sub-extension' END),
        ('hasBin', CASE has_bin WHEN true THEN 'Has client binary' WHEN false THEN 'No client binary' ELSE 'Binary flag unknown' END),
        ('hasLib', CASE has_lib WHEN true THEN 'Has shared library' WHEN false THEN 'No shared library' ELSE 'Library flag unknown' END),
        ('needDdl', CASE need_ddl WHEN true THEN 'Needs DDL' WHEN false THEN 'No DDL needed' ELSE 'DDL flag unknown' END),
        ('needLoad', CASE need_load WHEN true THEN 'Preload / LOAD required' WHEN false THEN 'No LOAD required' ELSE 'LOAD flag unknown' END),
        ('trusted', CASE trusted WHEN true THEN 'Trusted' WHEN false THEN 'Superuser required' ELSE 'Trust unknown' END),
        ('relocatable', CASE relocatable WHEN true THEN 'Relocatable' WHEN false THEN 'Fixed or default schema' ELSE 'Relocatability unknown' END),
        ('binaryMatrix', CASE WHEN rpm AND deb AND nslots = total THEN 'Full RPM + DEB matrix' WHEN rpm AND deb THEN 'Partial RPM + DEB matrix' WHEN rpm THEN 'RPM matrix only' WHEN deb THEN 'DEB matrix only' ELSE 'No binary matrix' END),
        ('packageCoverage', CASE WHEN nslots = 0 THEN '0 slots' WHEN nslots = total THEN total || ' slots' WHEN nslots < 5 THEN '1-4 slots' ELSE format('%s-%s slots', nslots / 5 * 5, nslots / 5 * 5 + 4) END),
        ('dependencyBand', CASE WHEN dependencies = 0 THEN 'No dependencies' WHEN dependencies = 1 THEN '1 dependency' WHEN dependencies <= 3 THEN '2-3 dependencies' ELSE '4+ dependencies' END),
        ('dependentBand', CASE WHEN dependents = 0 THEN 'Leaf extension' WHEN dependents <= 2 THEN 'Lightly reused' WHEN dependents < 10 THEN 'Shared dependency' ELSE 'Dependency hub' END),
        ('schemaModel', CASE WHEN cardinality(schemas) > 0 THEN 'Declared fixed schemas' WHEN relocatable THEN 'Relocatable schema' ELSE 'Default extension schema' END),
        ('pgrx', coalesce(pgrx_ver, 'Not PGRX')), ('pgxn', CASE WHEN pgxn_url IS NULL THEN 'PGXN unknown' ELSE 'Listed on PGXN' END),
        ('sourceArchive', CASE WHEN rpm_build AND deb_build THEN 'Both' WHEN rpm_build THEN 'Rpm' WHEN deb_build THEN 'Deb' ELSE 'None' END)
    ) AS d(k, v)) dim
    CROSS JOIN LATERAL (SELECT
        id, name, pkg, lead_ext AS "leadExt", name = lead_ext AS lead,
        category, lang AS language, license, tags, version, coalesce(url, repo_url, home_url) AS url,
        repo, CASE WHEN packaged THEN 'available' ELSE 'discovered' END AS state,
        en_desc AS "enDesc", zh_desc AS "zhDesc", type_label AS "extType", kernel AS "extKernel", vendor AS "extVendor",
        contrib, has_bin AS "hasBin", has_lib AS "hasLib", need_ddl AS "needDdl", need_load AS "needLoad",
        trusted, relocatable, schemas, pg_ver AS "pgVer", requires, required_by AS "requireBy", see_also AS "seeAlso",
        tarball AS source, pgrx_ver AS "pgrxVersion", pgxn_url AS pgxn, rpm_pg AS "rpmPg", deb_pg AS "debPg",
        rpm AS "hasRpm", deb AS "hasDeb", nslots AS "packageSlots", coalesce(stars, 0) AS stars,
        stars AS "starCnt", watchers AS "watchCnt", forks AS "forkCnt", rank AS "starRank", mtime,
        last_commit AS "lastCommitDate", last_release AS "lastReleaseDate", last_active AS "lastUpdateDate"
    ) node
), totals AS (
    SELECT count(*) AS "extensionCount", count(*) FILTER (WHERE packaged) AS "catalogCount",
           count(*) FILTER (WHERE NOT packaged) AS "discoveryCount", count(*) FILTER (WHERE rpm OR deb) AS "binaryExtensions",
           count(*) FILTER (WHERE rpm) AS "rpmExtensions", count(*) FILTER (WHERE deb) AS "debExtensions",
           count(*) FILTER (WHERE contrib) AS "contribExtensions", count(*) FILTER (WHERE need_load) AS "preloadExtensions",
           count(*) FILTER (WHERE trusted) AS "trustedExtensions", count(vendor) AS "vendorExtensions", count(kernel) AS "kernelForkExtensions",
           count(pgrx_ver) AS "pgrxExtensions", count(pgxn_url) AS "pgxnExtensions",
           count(DISTINCT category) AS "categoryCount", count(DISTINCT lang) AS "languageCount", count(DISTINCT license) AS "licenseCount",
           max(stars) AS "maxStars", sum(stars) AS "totalStars", count(stars) AS "starCoverage",
           percentile_cont(0.5) WITHIN GROUP (ORDER BY stars) AS "medianStars",
           max(watchers) AS "maxWatches", sum(watchers) AS "totalWatches", max(forks) AS "maxForks", sum(forks) AS "totalForks",
           max(total) AS "slotsPerPackage"
    FROM facts
), buckets AS (
    SELECT k, v AS label, count(*) AS count, coalesce(sum(stars), 0) AS stars
    FROM nodes CROSS JOIN LATERAL jsonb_each_text(dimensions) AS d(k, v) GROUP BY k, v
), legends AS (
    SELECT k, jsonb_agg(to_jsonb(buckets) - 'k' ORDER BY count DESC, label COLLATE "C") AS values
    FROM buckets GROUP BY k
)
SELECT jsonb_build_object(
    'source', jsonb_build_object('database', current_database(), 'schema', 'pgext', 'table', 'universe', 'unit', 'extension',
        'nodeKey', 'name', 'rowFilter', 'all rows', 'starField', 'stars', 'watchField', 'watchers', 'forkField', 'forks'),
    'generatedAt', (SELECT to_char(day, 'YYYY-MM-DD"T"00:00:00"Z"') FROM snapshot),
    'summary', (SELECT to_jsonb(totals) FROM totals),
    'dimensions', (SELECT jsonb_agg(meta || jsonb_build_object('values', values) ORDER BY ord)
        FROM jsonb_array_elements($1::jsonb) WITH ORDINALITY AS d(meta, ord) JOIN legends ON k = meta->>'key'),
    'extensions', (SELECT jsonb_agg(node || jsonb_build_object('dimensions', dimensions) ORDER BY id) FROM nodes)
)
