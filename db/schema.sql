-----------------------------------
-- Schema: pgext
-----------------------------------
-- DROP SCHEMA IF EXISTS pgext CASCADE;
CREATE SCHEMA IF NOT EXISTS pgext;
COMMENT ON SCHEMA pgext IS 'PostgreSQL Extension Manager Schema';

-----------------------------------
-- Status Record
-----------------------------------
-- Singleton table tracking the last update time of various catalog components
-- There is only one record in this table with id = 0
CREATE TABLE IF NOT EXISTS pgext.status
(
    id         INTEGER PRIMARY KEY CHECK (id = 0),      -- Singleton constraint: only record with id=0 allowed
    init_time  TIMESTAMPTZ NOT NULL DEFAULT now(),      -- Initial database schema creation timestamp
    ext_time   TIMESTAMPTZ          DEFAULT now(),      -- Last extension catalog update time
    repo_time  TIMESTAMPTZ          DEFAULT now(),      -- Last repository metadata refresh time
    fetch_time TIMESTAMPTZ          DEFAULT NULL,       -- Last package metadata fetch operation time
    parse_time TIMESTAMPTZ          DEFAULT NULL,       -- Last package metadata parse completion time
    recap_time TIMESTAMPTZ          DEFAULT NULL,       -- Last catalog recapitulation time
    pkg_time   TIMESTAMPTZ          DEFAULT NULL,       -- Last availability pkg rebuild time
    extra      JSONB                DEFAULT '{}'::JSONB -- Additional status metadata
);
COMMENT ON TABLE pgext.status IS 'Extension Catalog Status Singleton Table';
COMMENT ON COLUMN pgext.status.id IS 'Singleton constraint: must always be 0, ensures only one status record exists';
COMMENT ON COLUMN pgext.status.init_time IS 'Database schema initialization timestamp, set once during creation';
COMMENT ON COLUMN pgext.status.ext_time IS 'Last time the extension catalog was updated with new extension data';
COMMENT ON COLUMN pgext.status.repo_time IS 'Last time repository metadata was refreshed or synchronized';
COMMENT ON COLUMN pgext.status.fetch_time IS 'Last time package repository metadata was fetched from upstream sources';
COMMENT ON COLUMN pgext.status.parse_time IS 'Last time fetched package metadata was parsed and processed';
COMMENT ON COLUMN pgext.status.recap_time IS 'Last time the catalog was recapitulated or summarized';
COMMENT ON COLUMN pgext.status.pkg_time IS 'Last time the extension availability pkg was rebuilt';
COMMENT ON COLUMN pgext.status.extra IS 'Additional status information and metadata in JSONB format';
INSERT INTO pgext.status(id, init_time)
VALUES (0, now())
ON CONFLICT (id) DO NOTHING;

-----------------------------------
-- PostgreSQL Versions
-----------------------------------
-- Store PostgreSQL major version information and release details
CREATE TABLE IF NOT EXISTS pgext.pg
(
    pg      INTEGER PRIMARY KEY,           -- PostgreSQL major version number (e.g., 14, 15, 16, 17, 18, 19)
    active  BOOLEAN NOT NULL DEFAULT true, -- Whether this major version is an active build target
    version TEXT,                          -- Latest full version string (e.g., '17.6', '16.10')
    minor   INTEGER,                       -- Latest minor version number (e.g., 6, 10)
    src_url TEXT                           -- Source code tarball download URL
);
COMMENT ON TABLE pgext.pg IS 'PostgreSQL Major Version Info';
COMMENT ON COLUMN pgext.pg.pg IS 'PostgreSQL major version number (e.g., 14, 15, 16, 17, 18, 19)';
COMMENT ON COLUMN pgext.pg.active IS 'Whether this major version is an active build and availability-matrix target; historical rows remain inactive';
COMMENT ON COLUMN pgext.pg.version IS 'Latest full version string in format x.y (e.g., 17.6, 16.10)';
COMMENT ON COLUMN pgext.pg.minor IS 'Latest minor version number as integer (e.g., 6 for 17.6, 10 for 16.10)';
COMMENT ON COLUMN pgext.pg.src_url IS 'Official PostgreSQL source code tarball download URL';

-----------------------------------
-- Linux Versions
-----------------------------------
-- Store Linux distribution version information for extension packaging
CREATE TABLE IF NOT EXISTS pgext.os
(
    os        TEXT PRIMARY KEY,                     -- Unique OS identifier (e.g., 'u24.x86_64', 'el9.aarch64')
    active    BOOLEAN NOT NULL DEFAULT true,        -- Whether this OS distribution is actively supported
    os_type   TEXT    NOT NULL,                     -- Package manager type: 'rpm' or 'deb'
    os_mark   TEXT    NULL,                         -- Short OS marker (e.g., 'el9i', 'u24a', 'd12i')
    os_code   TEXT    NOT NULL,                     -- OS version code (e.g., 'el8', 'el9', 'u20', 'u22', 'u24', 'd12')
    os_major  INTEGER NULL,                         -- Major version number as integer (e.g., 9 for EL9, 24 for Ubuntu 24)
    os_arch   TEXT    NOT NULL,                     -- CPU architecture: 'x86_64' or 'aarch64'
    os_vendor TEXT    NOT NULL,                     -- OS vendor name: 'EL', 'Debian', 'Ubuntu'
    os_full   TEXT    NOT NULL,                     -- Full descriptive name (e.g., 'RockyLinux 9 x86', 'Ubuntu 24.04 x86')
    os_minor  TEXT    NULL,                         -- Latest minor version (e.g., '9.6', '24.04.3')
    tf_img    TEXT    NULL,                         -- Terraform cloud image identifier
    vg_box    TEXT    NULL,                         -- Vagrant box name for VM provisioning
    extra     JSONB   NOT NULL DEFAULT '{}'::JSONB, -- Additional metadata in JSON format
    comment   TEXT    NOT NULL DEFAULT ''           -- Extra notes or status (e.g., 'EOL', 'OK', 'TBD')
);
COMMENT ON TABLE pgext.os IS 'Linux Distribution Major Version Info';
COMMENT ON COLUMN pgext.os.os IS 'Unique OS identifier combining code and architecture (e.g., u24.x86_64, el9.aarch64)';
COMMENT ON COLUMN pgext.os.active IS 'Whether this OS/architecture is an active build and availability-matrix target; historical rows remain inactive';
COMMENT ON COLUMN pgext.os.os_type IS 'Package manager type: rpm for RedHat/CentOS/Rocky, deb for Debian/Ubuntu';
COMMENT ON COLUMN pgext.os.os_mark IS 'Short OS marker for identification (e.g., el9i for EL9 x86, u24a for Ubuntu 24 ARM)';
COMMENT ON COLUMN pgext.os.os_code IS 'OS version code using 3-4 char format (el7/el8/el9/el10, u20/u22/u24/u26, d11/d12/d13)';
COMMENT ON COLUMN pgext.os.os_major IS 'Major version number as integer (e.g., 9 for EL9, 24 for Ubuntu 24.04)';
COMMENT ON COLUMN pgext.os.os_arch IS 'CPU architecture: x86_64 for Intel/AMD 64-bit, aarch64 for ARM 64-bit';
COMMENT ON COLUMN pgext.os.os_vendor IS 'Operating system vendor/family: EL (Enterprise Linux), Debian, Ubuntu';
COMMENT ON COLUMN pgext.os.os_full IS 'Full human-readable distribution name (e.g., RockyLinux 9 x86, Ubuntu 24.04 ARM)';
COMMENT ON COLUMN pgext.os.os_minor IS 'Latest minor version string (e.g., 9.6 for Rocky 9.6, 24.04.3 for Ubuntu)';
COMMENT ON COLUMN pgext.os.tf_img IS 'Terraform cloud image identifier, aliyun as example';
COMMENT ON COLUMN pgext.os.vg_box IS 'Vagrant box name for local VM development and testing';
COMMENT ON COLUMN pgext.os.extra IS 'Additional metadata stored as JSONB for flexibility';
COMMENT ON COLUMN pgext.os.comment IS 'Status notes (e.g., EOL=End of Life, OK=Stable, TBD=To Be Determined)';


-----------------------------------
-- Active PGSQL & Linux Versions
-----------------------------------
CREATE OR REPLACE VIEW pgext.active_pg AS
SELECT pg
FROM pgext.pg
WHERE active
ORDER BY pg DESC;
COMMENT ON VIEW pgext.active_pg IS 'Active PostgreSQL Major Versions';

CREATE OR REPLACE VIEW pgext.active_os AS
SELECT os
FROM pgext.os
WHERE active
ORDER BY os_major;
COMMENT ON VIEW pgext.active_os IS 'Active Linux Distribution Major Versions';


-----------------------------------
-- Extension Repository
-----------------------------------
-- Define PostgreSQL extension repositories with access information for both default and mirror sources
-- DROP TABLE IF EXISTS pgext.repository CASCADE;
CREATE TABLE IF NOT EXISTS pgext.repository
(
    id           TEXT PRIMARY KEY,              -- Repository identifier in format: os_code.os_arch.org (e.g., 'el9.x86_64.pgdg')
    os           TEXT REFERENCES pgext.os (os), -- OS platform identifier combining code and arch (e.g., 'u22.arm', 'el7.amd')
    org          TEXT,                          -- Repository organization/source (e.g., 'pgdg', 'pigsty', 'epel')
    type         TEXT,                          -- Package manager type: 'rpm' for YUM/DNF or 'deb' for APT
    os_code      TEXT,                          -- OS distribution code in 3-char format (e.g., 'u22', 'el7', 'd12')
    os_arch      TEXT,                          -- CPU architecture: 'x86_64' or 'aarch64' (simplified as 'amd' or 'arm')
    default_url  TEXT,                          -- Base URL for default repository location (upstream/official)
    default_meta TEXT,                          -- Metadata file URL for default repository (repomd.xml or Packages)
    mirror_url   TEXT,                          -- Base URL for China/regional mirror repository
    mirror_meta  TEXT,                          -- Metadata file URL for mirror repository
    comment      TEXT,                          -- Additional notes or status information about repository
    extra        JSONB DEFAULT '{}'::JSONB      -- Extended metadata in JSON format for flexibility
);

COMMENT ON TABLE pgext.repository IS 'PostgreSQL Extension Repository Definitions with Default and Mirror Sources';
COMMENT ON COLUMN pgext.repository.id IS 'Unique repository identifier in format os_code.os_arch.org (e.g., el9.x86_64.pgdg, u24.aarch64.pigsty)';
COMMENT ON COLUMN pgext.repository.os IS 'Operating system platform identifier, reference pgext.os';
COMMENT ON COLUMN pgext.repository.org IS 'Repository organization/maintainer: pgdg (PostgreSQL Global Development Group), pigsty (Pigsty Project), epel (Extra Packages for Enterprise Linux)';
COMMENT ON COLUMN pgext.repository.type IS 'Package manager type: rpm for YUM/DNF repositories (RedHat-based), deb for APT repositories (Debian-based)';
COMMENT ON COLUMN pgext.repository.os_code IS 'Operating system version code in 3-4 character format: el7/el8/el9/el10 (Enterprise Linux), u20/u22/u24/u26 (Ubuntu), d11/d12/d13 (Debian)';
COMMENT ON COLUMN pgext.repository.os_arch IS 'CPU architecture: x86_64 (Intel/AMD 64-bit) or aarch64 (ARM 64-bit), often simplified as amd or arm';
COMMENT ON COLUMN pgext.repository.default_url IS 'Base URL for default/upstream repository (e.g., https://download.postgresql.org/pub/repos/)';
COMMENT ON COLUMN pgext.repository.default_meta IS 'Full URL to repository metadata file: repodata/repomd.xml for YUM, Packages(.gz) for APT';
COMMENT ON COLUMN pgext.repository.mirror_url IS 'Base URL for China/regional mirror repository for faster access in specific regions';
COMMENT ON COLUMN pgext.repository.mirror_meta IS 'Full URL to mirror repository metadata file, using same format as default_meta';
COMMENT ON COLUMN pgext.repository.comment IS 'Additional notes, status information, or special instructions for this repository';
COMMENT ON COLUMN pgext.repository.extra IS 'Extended metadata in JSONB format for storing additional repository-specific information';


-----------------------------------
-- Repository Raw Metadata
-----------------------------------
-- Store uncompressed RPM primary XML and APT Packages metadata.
-- DROP TABLE IF EXISTS pgext.repo_data;
CREATE TABLE IF NOT EXISTS pgext.repo_data
(
    id            TEXT PRIMARY KEY REFERENCES pgext.repository (id), -- Repository ID (references pgext.repository.id)
    etag          TEXT,                                              -- HTTP ETag header for cache validation
    size          BIGINT,                                            -- Size of repository metadata in bytes
    extra         JSONB,                                             -- Additional metadata for caching
    data          BYTEA,                                             -- Raw repository metadata file content
    last_modified TIMESTAMPTZ,                                       -- HTTP Last-Modified timestamp from source
    update_at     TIMESTAMP DEFAULT now()::DATE                      -- Local record update timestamp
);

COMMENT ON TABLE pgext.repo_data IS 'Uncompressed RPM primary XML and APT Packages metadata cache';
COMMENT ON COLUMN pgext.repo_data.id IS 'Repository identifier in format os_code.os_arch.org (e.g., d12.arm.pigsty, el9.x86_64.pgdg)';
COMMENT ON COLUMN pgext.repo_data.etag IS 'Payload HTTP ETag; APT uses conditional requests, RPM uses manifest checksums and source URL';
COMMENT ON COLUMN pgext.repo_data.size IS 'Size of the uncompressed cached metadata payload in bytes';
COMMENT ON COLUMN pgext.repo_data.extra IS 'RPM primary XML cache descriptor: format, source_url, compression, checksum, open_checksum, content_sha256, package_count and declared sizes';
COMMENT ON COLUMN pgext.repo_data.data IS 'Uncompressed primary XML for RPM repositories; uncompressed Packages text for APT repositories';
COMMENT ON COLUMN pgext.repo_data.last_modified IS 'HTTP Last-Modified timestamp from upstream repository source';
COMMENT ON COLUMN pgext.repo_data.update_at IS 'Local timestamp when this record was last updated or refreshed';

-----------------------------------
-- Extension Category (16 categories)
-----------------------------------
-- Classification of PostgreSQL extensions into functional categories
CREATE TABLE IF NOT EXISTS pgext.category
(
    id      INTEGER PRIMARY KEY,       -- Category ID, derived from minimum extension ID in category
    name    TEXT UNIQUE,               -- Category name (e.g., 'TIME', 'GIS', 'RAG', 'FTS', 'OLAP')
    icon1   TEXT,                      -- FontAwesome icon class for UI display
    icon2   TEXT,                      -- Lucide icon name for alternative UI frameworks
    extra   JSONB DEFAULT '{}'::JSONB, -- Additional category metadata
    zh_desc TEXT,                      -- Chinese description of category purpose
    en_desc TEXT                       -- English description of category purpose
);
COMMENT ON TABLE pgext.category IS 'PG Extension Category Constant Table';
COMMENT ON COLUMN pgext.category.id IS 'Category identifier, set to minimum extension.id within this category';
COMMENT ON COLUMN pgext.category.name IS 'Short category name (TIME, GIS, RAG, FTS, OLAP, FEAT, LANG, TYPE, etc.)';
COMMENT ON COLUMN pgext.category.icon1 IS 'FontAwesome icon class (e.g., fas fa-clock) for web UI display';
COMMENT ON COLUMN pgext.category.icon2 IS 'Lucide icon name (e.g., Clock) for React/modern UI frameworks';
COMMENT ON COLUMN pgext.category.extra IS 'Additional category metadata in JSONB format';
COMMENT ON COLUMN pgext.category.zh_desc IS 'Chinese language description of category purpose and scope';
COMMENT ON COLUMN pgext.category.en_desc IS 'English language description of category purpose and scope';

-----------------------------------
-- Extension
-----------------------------------
-- Central catalog of PostgreSQL extensions with metadata and package information
-- DROP TABLE IF EXISTS pgext.extension CASCADE;
CREATE TABLE IF NOT EXISTS pgext.extension
(
    id          INTEGER PRIMARY KEY,      -- Unique extension identifier
    name        TEXT NOT NULL UNIQUE,     -- Extension name as it appears in pg_extension
    pkg         TEXT NOT NULL,            -- Normalized package name (may differ from extension name)
    lead_ext    TEXT NOT NULL,            -- Leading/primary extension in multi-extension packages
    category    TEXT,                     -- Category classification (TIME, GIS, RAG, FTS, etc.)
    state       TEXT,                     -- Extension state: available, deprecated, removed, not-ready
    url         TEXT,                     -- Extension homepage or source repository URL
    license     TEXT CONSTRAINT extension_primary_license CHECK (license !~* '(^|[[:space:]()])(and|or)($|[[:space:]()])'),
    tags        TEXT[],                   -- Additional classification tags
    version     TEXT,                     -- Latest available version of this extension
    repo        TEXT,                     -- Principal package supplier (PGDG, PIGSTY, MIXED, CONTRIB)
    lang        TEXT,                     -- Primary programming language (C, SQL, PLpgSQL, Rust, etc.)
    contrib     BOOLEAN,                  -- Whether this is a PostgreSQL contrib extension
    lead        BOOLEAN NOT NULL,         -- Whether this is the lead extension in its package
    has_bin     BOOLEAN,                  -- Whether extension includes binary executables
    has_lib     BOOLEAN,                  -- Whether extension includes shared libraries (.so/.dll)
    need_ddl    BOOLEAN,                  -- Whether requires CREATE EXTENSION DDL to install
    need_load   BOOLEAN,                  -- Whether requires LOAD or shared_preload_libraries
    trusted     BOOLEAN,                  -- Whether non-superuser can install (trusted extension)
    relocatable BOOLEAN,                  -- Whether extension can be relocated to different schema
    schemas     TEXT[],                   -- Fixed schema names if not relocatable
    pg_ver      TEXT[],                   -- Supported PostgreSQL major versions
    requires    TEXT[],                   -- Extension dependencies (other extensions required)
    require_by  TEXT[],                   -- Extensions that depend on this extension
    see_also    TEXT[],                   -- Related or similar extensions
    rpm_ver     TEXT,                     -- Latest RPM package version
    rpm_repo    TEXT,                     -- Principal RPM supplier; Pigsty gap builds do not replace PGDG
    rpm_pkg     TEXT,                     -- RPM package name template ($v for PG version)
    rpm_pg      TEXT[],                   -- PostgreSQL versions available in RPM
    rpm_deps    TEXT[],                   -- RPM package dependencies
    deb_ver     TEXT,                     -- Latest DEB package version
    deb_repo    TEXT,                     -- Principal DEB supplier; independent of local build capability
    deb_pkg     TEXT,                     -- DEB package name template ($v for PG version)
    deb_deps    TEXT[],                   -- DEB package dependencies
    deb_pg      TEXT[],                   -- PostgreSQL versions available in DEB
    source      TEXT,                     -- Source tarball name if built by Pigsty
    extra       JSONB,                    -- Additional metadata in JSONB format
    en_desc     TEXT,                     -- English description of extension functionality
    zh_desc     TEXT,                     -- Chinese description of extension functionality
    comment     TEXT,                     -- Additional notes or special instructions
    mtime       DATE DEFAULT CURRENT_DATE, -- Last modification date of this record

    CONSTRAINT extension_lead_self_check CHECK (lead = (name = lead_ext)),
    CONSTRAINT extension_pkg_name_key UNIQUE (pkg, name),
    CONSTRAINT extension_pkg_lead_fk FOREIGN KEY (pkg, lead_ext)
        REFERENCES pgext.extension (pkg, name) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX IF NOT EXISTS ext_name_pkg_idx ON pgext.extension (name, pkg);
CREATE UNIQUE INDEX IF NOT EXISTS extension_pkg_lead_uidx ON pgext.extension (pkg) WHERE lead;

CREATE OR REPLACE FUNCTION pgext.validate_extension_package_identity(package_name TEXT)
RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    member_count BIGINT;
    lead_count BIGINT;
    lead_name_count BIGINT;
BEGIN
    SELECT count(*), count(*) FILTER (WHERE lead), count(DISTINCT lead_ext)
      INTO member_count, lead_count, lead_name_count
      FROM pgext.extension
     WHERE pkg = package_name;
    IF member_count > 0 AND (lead_count <> 1 OR lead_name_count <> 1) THEN
        RAISE EXCEPTION 'pgext.extension package % must have one lead and one lead_ext, got members=%, leads=%, lead_exts=%',
            package_name, member_count, lead_count, lead_name_count
            USING ERRCODE = 'check_violation';
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION pgext.validate_extension_package_identity_trigger()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP <> 'DELETE' THEN
        PERFORM pgext.validate_extension_package_identity(NEW.pkg);
    END IF;
    IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND OLD.pkg IS DISTINCT FROM NEW.pkg) THEN
        PERFORM pgext.validate_extension_package_identity(OLD.pkg);
    END IF;
    RETURN NULL;
END;
$$;

DROP TRIGGER IF EXISTS extension_package_identity_ct ON pgext.extension;
CREATE CONSTRAINT TRIGGER extension_package_identity_ct
AFTER INSERT OR UPDATE OR DELETE ON pgext.extension
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION pgext.validate_extension_package_identity_trigger();

COMMENT ON TABLE pgext.extension IS 'Packaged PostgreSQL extension standard catalog; pgext.universe is its ecosystem superset';
COMMENT ON COLUMN pgext.extension.id IS 'Unique integer identifier for each extension';
COMMENT ON COLUMN pgext.extension.name IS 'Extension name as it appears in PostgreSQL system catalog (pg_extension)';
COMMENT ON COLUMN pgext.extension.pkg IS 'Normalized package name used for package management (may differ from extension name)';
COMMENT ON COLUMN pgext.extension.lead_ext IS 'Primary/leading extension name in multi-extension packages';
COMMENT ON COLUMN pgext.extension.category IS 'Functional category: TIME, GIS, RAG, FTS, OLAP, FEAT, LANG, TYPE, UTIL, FUNC, ADMIN, STAT, SEC, FDW, SIM, ETL';
COMMENT ON COLUMN pgext.extension.state IS 'Extension lifecycle state: available, deprecated, removed, not-ready';
COMMENT ON COLUMN pgext.extension.url IS 'Extension homepage or source code repository URL (GitHub, GitLab, etc.)';
COMMENT ON COLUMN pgext.extension.license IS 'Single short primary license name for the packaged extension source, such as PostgreSQL, MIT or Apache-2.0.';
COMMENT ON COLUMN pgext.extension.tags IS 'Additional classification tags as string array for flexible categorization';
COMMENT ON COLUMN pgext.extension.version IS 'Latest available version of this extension';
COMMENT ON COLUMN pgext.extension.repo IS 'Principal package supplier (PGDG, PIGSTY, MIXED, CONTRIB); local gap builds do not change the principal supplier';
COMMENT ON COLUMN pgext.extension.lang IS 'Primary implementation language (C, SQL, PLpgSQL, Rust, Go, Python, etc.)';
COMMENT ON COLUMN pgext.extension.contrib IS 'Whether this is an official PostgreSQL contrib extension';
COMMENT ON COLUMN pgext.extension.lead IS 'Whether this is the primary/lead extension in a multi-extension package';
COMMENT ON COLUMN pgext.extension.has_bin IS 'Whether the extension package includes binary executables/utilities';
COMMENT ON COLUMN pgext.extension.has_lib IS 'Whether the extension includes shared library files (.so on Linux, .dll on Windows)';
COMMENT ON COLUMN pgext.extension.need_ddl IS 'Whether extension requires CREATE EXTENSION DDL command to install';
COMMENT ON COLUMN pgext.extension.need_load IS 'Whether requires explicit LOAD or shared_preload_libraries configuration';
COMMENT ON COLUMN pgext.extension.trusted IS 'Whether non-superuser can install this extension (trusted extension feature)';
COMMENT ON COLUMN pgext.extension.relocatable IS 'Whether extension can be relocated to a different schema after installation';
COMMENT ON COLUMN pgext.extension.schemas IS 'Fixed schema names if extension is not relocatable (must be installed in specific schema)';
COMMENT ON COLUMN pgext.extension.pg_ver IS 'Array of supported PostgreSQL major versions (e.g., {14,15,16,17,18,19})';
COMMENT ON COLUMN pgext.extension.requires IS 'Array of extension dependencies (other extensions that must be installed first)';
COMMENT ON COLUMN pgext.extension.require_by IS 'Array of extensions that depend on this extension (reverse dependency list)';
COMMENT ON COLUMN pgext.extension.see_also IS 'Array of related or similar extensions (for discovery and comparison)';
COMMENT ON COLUMN pgext.extension.rpm_ver IS 'Latest available RPM package version';
COMMENT ON COLUMN pgext.extension.rpm_repo IS 'Principal RPM package supplier (PGDG, PIGSTY, EPEL, etc.); independent of local SPEC/build capability';
COMMENT ON COLUMN pgext.extension.rpm_pkg IS 'RPM package name template where $v is replaced with PostgreSQL major version';
COMMENT ON COLUMN pgext.extension.rpm_pg IS 'PostgreSQL package range across RPM suppliers; not limited to the current Pigsty build batch';
COMMENT ON COLUMN pgext.extension.rpm_deps IS 'Array of RPM package dependencies (system libraries and other packages)';
COMMENT ON COLUMN pgext.extension.deb_ver IS 'Latest available DEB package version';
COMMENT ON COLUMN pgext.extension.deb_repo IS 'Principal DEB package supplier (PGDG, PIGSTY, etc.); independent of local recipe/build capability';
COMMENT ON COLUMN pgext.extension.deb_pkg IS 'DEB package name template where $v is replaced with PostgreSQL major version';
COMMENT ON COLUMN pgext.extension.deb_deps IS 'Array of DEB package dependencies (system libraries and other packages)';
COMMENT ON COLUMN pgext.extension.deb_pg IS 'PostgreSQL package range across DEB suppliers; not limited to the current Pigsty build batch';
COMMENT ON COLUMN pgext.extension.source IS 'Source code tarball filename if built and distributed by Pigsty';
COMMENT ON COLUMN pgext.extension.extra IS 'Additional metadata; rpm/deb flags indicate local build recipes, not repository ownership or publication';
COMMENT ON COLUMN pgext.extension.en_desc IS 'English description of extension functionality and purpose';
COMMENT ON COLUMN pgext.extension.zh_desc IS 'Chinese description of extension functionality and purpose';
COMMENT ON COLUMN pgext.extension.comment IS 'Additional notes, special instructions, or warnings';
COMMENT ON COLUMN pgext.extension.mtime IS 'Last modification timestamp of this record';

-- BEGIN PGEXT UNIVERSE DDL



-----------------------------------
-- Extension Universe
-----------------------------------
-- DROP TABLE IF EXISTS pgext.universe CASCADE;

CREATE TABLE pgext.universe
(
    id              INTEGER GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,                         -- Stable internal identifier.
    name            TEXT        NOT NULL UNIQUE,                                                   -- Extension name used by the control file and CREATE EXTENSION.
    pkg             TEXT        NOT NULL,                                                          -- Project, source distribution, or shared package unit.
    lead_ext        TEXT        NOT NULL,                                                          -- Primary extension in the extension family.
    category        TEXT        NOT NULL REFERENCES pgext.category(name),                          -- Primary functional category.

    packaged        BOOLEAN     NOT NULL DEFAULT false,                                            -- Membership in the curated pgext.extension catalog.
    lifecycle       TEXT,                                                                          -- Upstream lifecycle: preview, active, deprecated, archived, or abandoned.
    kind            TEXT        NOT NULL,                                                          -- Extension form, such as standard, preload, puresql, or headless.
    kernel          TEXT,                                                                          -- Required or associated PostgreSQL-compatible kernel.
    vendor          TEXT,                                                                          -- Extension, kernel, or managed-service vendor.
    contrib         BOOLEAN     NOT NULL DEFAULT false,                                            -- Whether the extension is part of PostgreSQL contrib.
    lang            TEXT        NOT NULL,                                                          -- Primary implementation language or data format.
    license         TEXT CONSTRAINT universe_primary_license CHECK (license !~* '(^|[[:space:]()])(and|or)($|[[:space:]()])'),
    tags            TEXT[],                                                                        -- Tags used for search and presentation.

    version         TEXT,                                                                          -- Catalog or control-file extension version.
    url             TEXT        NOT NULL,                                                          -- Preferred user-facing URL.
    repo_url        TEXT,                                                                          -- Source repository or monorepo subdirectory URL.
    home_url        TEXT,                                                                          -- Project, product, or extension homepage.
    doc_url         TEXT,                                                                          -- Official documentation or specification URL.
    license_url     TEXT,                                                                          -- License file or official license page URL.
    control_url     TEXT,                                                                          -- Control file or generated definition URL.
    author_url      TEXT,                                                                          -- Author, maintainer, or publisher URL.
    cargo_url       TEXT,                                                                          -- Cargo.toml or workspace manifest URL.
    pgxn_url        TEXT,                                                                          -- PGXN distribution URL.

    has_bin         BOOLEAN,                                                                       -- Whether the package includes user-facing executables.
    has_lib         BOOLEAN,                                                                       -- Whether the package includes PostgreSQL loadable libraries.
    need_ddl        BOOLEAN     NOT NULL DEFAULT true,                                             -- Whether CREATE EXTENSION or equivalent DDL is required.
    need_load       BOOLEAN,                                                                       -- Whether LOAD, preloading, or another explicit load step is required.
    trusted         BOOLEAN,                                                                       -- Trusted setting from the control file.
    relocatable     BOOLEAN,                                                                       -- Relocatable setting from the control file.
    libs            TEXT[],                                                                        -- Libraries that must be loaded or preloaded.
    schemas         TEXT[],                                                                        -- Schemas fixed, created, or required by the extension.
    pg_ver          TEXT[],                                                                        -- Supported PostgreSQL major versions in ascending order.
    requires        TEXT[],                                                                        -- Forward extension dependencies.
    required_by     TEXT[],                                                                        -- Reverse dependency cache derived from requires.
    see_also        TEXT[],                                                                        -- Related, alternative, or complementary extensions.

    tarball         TEXT,                                                                          -- Source archive used by Pigsty builds.
    pgrx_ver        TEXT,                                                                          -- Effective pgrx build version.
    rpm_ver         TEXT,                                                                          -- RPM catalog version.
    rpm_repo        TEXT,                                                                          -- RPM package source.
    rpm_pkg         TEXT,                                                                          -- RPM package name template.
    rpm_pg          SMALLINT[],                                                                    -- PostgreSQL major versions with RPM packages.
    rpm_deps        TEXT[],                                                                        -- RPM system package dependencies.
    rpm_build       BOOLEAN     NOT NULL DEFAULT false,                                            -- Whether Pigsty maintains an RPM build recipe.
    deb_ver         TEXT,                                                                          -- DEB catalog version.
    deb_repo        TEXT,                                                                          -- DEB package source.
    deb_pkg         TEXT,                                                                          -- DEB package name template.
    deb_pg          SMALLINT[],                                                                    -- PostgreSQL major versions with DEB packages.
    deb_deps        TEXT[],                                                                        -- DEB system package dependencies.
    deb_build       BOOLEAN     NOT NULL DEFAULT false,                                            -- Whether Pigsty maintains a DEB build recipe.

    stars           INTEGER,                                                                       -- Latest observed upstream repository star count, attributed to one repository representative.
    watchers        INTEGER,                                                                       -- Latest observed repository watcher or subscriber count, attributed to one representative.
    forks           INTEGER,                                                                       -- Latest observed repository fork count, attributed to one representative.
    repo_created_at DATE,                                                                          -- Upstream repository creation date for the representative row.
    last_commit     DATE,                                                                          -- Latest known upstream commit date for the representative row.
    last_release    DATE,                                                                          -- Latest known release, tag, or PGXN publication date for the representative row.
    last_active     DATE,                                                                          -- Latest credible upstream activity date for the representative row.
    checked_at      DATE,                                                                          -- Date when repository metadata was last verified for the representative row.

    en_desc         TEXT,                                                                          -- Short English description.
    zh_desc         TEXT,                                                                          -- Short Chinese description.
    comment         TEXT        CONSTRAINT universe_comment_single_line CHECK (comment !~ E'[\r\n]'), -- Maintenance notes, caveats, exceptions, and manual decisions.
    extra           JSONB       NOT NULL DEFAULT '{}'::JSONB,                                      -- Compact attributes not promoted to dedicated columns.
    mtime           DATE        NOT NULL DEFAULT CURRENT_DATE,                                     -- Date of the latest catalog-level change to the row.

    CONSTRAINT universe_pkg_name_key UNIQUE (pkg, name),
    CONSTRAINT universe_pkg_lead_fk FOREIGN KEY (pkg, lead_ext)
        REFERENCES pgext.universe (pkg, name) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX universe_pkg_idx ON pgext.universe (pkg);
CREATE UNIQUE INDEX IF NOT EXISTS universe_pkg_lead_uidx ON pgext.universe (pkg) WHERE name = lead_ext;

CREATE OR REPLACE FUNCTION pgext.validate_universe_package_identity(package_name TEXT)
RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    member_count BIGINT;
    lead_count BIGINT;
    lead_name_count BIGINT;
BEGIN
    SELECT count(*), count(*) FILTER (WHERE name = lead_ext), count(DISTINCT lead_ext)
      INTO member_count, lead_count, lead_name_count
      FROM pgext.universe
     WHERE pkg = package_name;
    IF member_count > 0 AND (lead_count <> 1 OR lead_name_count <> 1) THEN
        RAISE EXCEPTION 'pgext.universe package % must have one lead and one lead_ext, got members=%, leads=%, lead_exts=%',
            package_name, member_count, lead_count, lead_name_count
            USING ERRCODE = 'check_violation';
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION pgext.validate_universe_package_identity_trigger()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP <> 'DELETE' THEN
        PERFORM pgext.validate_universe_package_identity(NEW.pkg);
    END IF;
    IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND OLD.pkg IS DISTINCT FROM NEW.pkg) THEN
        PERFORM pgext.validate_universe_package_identity(OLD.pkg);
    END IF;
    RETURN NULL;
END;
$$;

DROP TRIGGER IF EXISTS universe_package_identity_ct ON pgext.universe;
CREATE CONSTRAINT TRIGGER universe_package_identity_ct
AFTER INSERT OR UPDATE OR DELETE ON pgext.universe
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION pgext.validate_universe_package_identity_trigger();

COMMENT ON TABLE pgext.universe IS 'Canonical PostgreSQL extension catalog with one row per extension name.';
COMMENT ON COLUMN pgext.universe.id              IS 'Stable internal identifier; packaged rows must reuse pgext.extension.id for the same extension name.';
COMMENT ON COLUMN pgext.universe.name            IS 'Extension name used by the control file and CREATE EXTENSION.';
COMMENT ON COLUMN pgext.universe.pkg             IS 'Project, source distribution, or shared package unit.';
COMMENT ON COLUMN pgext.universe.lead_ext        IS 'Primary extension in the extension family.';
COMMENT ON COLUMN pgext.universe.category        IS 'Primary functional category.';
COMMENT ON COLUMN pgext.universe.packaged        IS 'Whether this extension belongs to the curated pgext.extension packaged catalog.';
COMMENT ON COLUMN pgext.universe.lifecycle       IS 'Upstream lifecycle: preview, active, deprecated, archived, or abandoned.';
COMMENT ON COLUMN pgext.universe.kind            IS 'Extension form, such as standard, preload, puresql, or headless.';
COMMENT ON COLUMN pgext.universe.kernel          IS 'Required or associated PostgreSQL-compatible kernel.';
COMMENT ON COLUMN pgext.universe.vendor          IS 'Extension, kernel, or managed-service vendor.';
COMMENT ON COLUMN pgext.universe.contrib         IS 'Whether the extension is part of PostgreSQL contrib.';
COMMENT ON COLUMN pgext.universe.lang            IS 'Primary implementation language or data format.';
COMMENT ON COLUMN pgext.universe.license         IS 'Single short primary license name for the upstream extension. Reuse packaged catalog spelling and link the upstream grant in license_url.';
COMMENT ON COLUMN pgext.universe.tags            IS 'Tags used for search and presentation.';
COMMENT ON COLUMN pgext.universe.version         IS 'Catalog or control-file extension version.';
COMMENT ON COLUMN pgext.universe.url             IS 'Preferred user-facing URL.';
COMMENT ON COLUMN pgext.universe.repo_url        IS 'Source repository or monorepo subdirectory URL.';
COMMENT ON COLUMN pgext.universe.home_url        IS 'Project, product, or extension homepage.';
COMMENT ON COLUMN pgext.universe.doc_url         IS 'Official documentation or specification URL.';
COMMENT ON COLUMN pgext.universe.license_url     IS 'License file or official license page URL.';
COMMENT ON COLUMN pgext.universe.control_url     IS 'Control file or generated definition URL.';
COMMENT ON COLUMN pgext.universe.author_url      IS 'Author, maintainer, or publisher URL.';
COMMENT ON COLUMN pgext.universe.cargo_url       IS 'Cargo.toml or workspace manifest URL.';
COMMENT ON COLUMN pgext.universe.pgxn_url        IS 'PGXN distribution URL.';
COMMENT ON COLUMN pgext.universe.has_bin         IS 'Whether the package includes user-facing executables.';
COMMENT ON COLUMN pgext.universe.has_lib         IS 'Whether the package includes PostgreSQL loadable libraries.';
COMMENT ON COLUMN pgext.universe.need_ddl        IS 'Whether CREATE EXTENSION or equivalent DDL is required.';
COMMENT ON COLUMN pgext.universe.need_load       IS 'Whether LOAD, preloading, or another explicit load step is required.';
COMMENT ON COLUMN pgext.universe.trusted         IS 'Trusted setting from the control file.';
COMMENT ON COLUMN pgext.universe.relocatable     IS 'Relocatable setting from the control file.';
COMMENT ON COLUMN pgext.universe.libs            IS 'Libraries that must be loaded or preloaded.';
COMMENT ON COLUMN pgext.universe.schemas         IS 'Schemas fixed, created, or required by the extension.';
COMMENT ON COLUMN pgext.universe.pg_ver          IS 'Supported PostgreSQL major versions in ascending order.';
COMMENT ON COLUMN pgext.universe.requires        IS 'Forward extension dependencies.';
COMMENT ON COLUMN pgext.universe.required_by     IS 'Reverse dependency cache derived from requires.';
COMMENT ON COLUMN pgext.universe.see_also        IS 'Related, alternative, or complementary extensions.';
COMMENT ON COLUMN pgext.universe.tarball         IS 'Source archive used by Pigsty builds.';
COMMENT ON COLUMN pgext.universe.pgrx_ver        IS 'Effective pgrx build version.';
COMMENT ON COLUMN pgext.universe.rpm_ver         IS 'RPM catalog version.';
COMMENT ON COLUMN pgext.universe.rpm_repo        IS 'RPM package source.';
COMMENT ON COLUMN pgext.universe.rpm_pkg         IS 'RPM package name template.';
COMMENT ON COLUMN pgext.universe.rpm_pg          IS 'PostgreSQL major versions with RPM packages.';
COMMENT ON COLUMN pgext.universe.rpm_deps        IS 'RPM system package dependencies.';
COMMENT ON COLUMN pgext.universe.rpm_build       IS 'Whether Pigsty maintains an RPM build recipe.';
COMMENT ON COLUMN pgext.universe.deb_ver         IS 'DEB catalog version.';
COMMENT ON COLUMN pgext.universe.deb_repo        IS 'DEB package source.';
COMMENT ON COLUMN pgext.universe.deb_pkg         IS 'DEB package name template.';
COMMENT ON COLUMN pgext.universe.deb_pg          IS 'PostgreSQL major versions with DEB packages.';
COMMENT ON COLUMN pgext.universe.deb_deps        IS 'DEB system package dependencies.';
COMMENT ON COLUMN pgext.universe.deb_build       IS 'Whether Pigsty maintains a DEB build recipe.';
COMMENT ON COLUMN pgext.universe.stars           IS 'Latest observed upstream repository star count for the repository representative.';
COMMENT ON COLUMN pgext.universe.watchers        IS 'Latest observed repository watcher or subscriber count for the repository representative.';
COMMENT ON COLUMN pgext.universe.forks           IS 'Latest observed repository fork count for the repository representative.';
COMMENT ON COLUMN pgext.universe.repo_created_at IS 'Upstream repository creation date for the repository representative.';
COMMENT ON COLUMN pgext.universe.last_commit     IS 'Latest known upstream commit date for the repository representative.';
COMMENT ON COLUMN pgext.universe.last_release    IS 'Latest known release, tag, or PGXN publication date for the repository representative.';
COMMENT ON COLUMN pgext.universe.last_active     IS 'Latest credible upstream activity date for the repository representative.';
COMMENT ON COLUMN pgext.universe.checked_at      IS 'Date when repository metadata was last verified for the repository representative.';
COMMENT ON COLUMN pgext.universe.en_desc         IS 'Short English description.';
COMMENT ON COLUMN pgext.universe.zh_desc         IS 'Short Chinese description.';
COMMENT ON COLUMN pgext.universe.comment         IS 'Maintenance notes, caveats, exceptions, and manual decisions.';
COMMENT ON COLUMN pgext.universe.extra           IS 'Compact attributes not promoted to dedicated columns.';
COMMENT ON COLUMN pgext.universe.mtime           IS 'Date of the latest catalog-level change to the row.';

-- refresh_deps() recalculates the required_by column for all extensions in pgext.universe based on the requires column of other extensions.
CREATE OR REPLACE FUNCTION pgext.refresh_deps()
    RETURNS VOID
    LANGUAGE SQL
AS $function$
WITH reverse_deps AS (
    SELECT dep.name, array_agg(DISTINCT source.name ORDER BY source.name) AS required_by
    FROM pgext.universe AS source
             CROSS JOIN LATERAL unnest(source.requires) AS dep(name)
    WHERE dep.name <> source.name
    GROUP BY dep.name
), calculated AS (
    SELECT target.name, reverse_deps.required_by
    FROM pgext.universe AS target
             LEFT JOIN reverse_deps USING (name)
)
UPDATE pgext.universe AS target
SET required_by = calculated.required_by
FROM calculated
WHERE target.name = calculated.name
  AND target.required_by IS DISTINCT FROM calculated.required_by;
$function$;

COMMENT ON FUNCTION pgext.refresh_deps() IS 'Recalculate the required_by column for all extensions in pgext.universe.';


-----------------------------------
-- GitHub Repository Activity Cache
-----------------------------------
CREATE OR REPLACE FUNCTION pgext.repo_url_norm(url TEXT)
RETURNS TEXT
LANGUAGE SQL IMMUTABLE PARALLEL SAFE
AS $function$
WITH cleaned AS (
    SELECT regexp_replace(regexp_replace(lower(btrim(url)), '[?#].*$', ''), '/+$', '') AS u
), stripped AS (
    SELECT regexp_replace(u, '\.git$', '') AS u FROM cleaned
)
SELECT CASE
    WHEN url IS NULL OR btrim(url) = '' THEN NULL
    WHEN u ~ '^https?://(github\.com|gitlab\.com|bitbucket\.org)/[^/]+/[^/]+' THEN
        regexp_replace(u, '^(https?://(?:github\.com|gitlab\.com|bitbucket\.org)/[^/]+/[^/]+).*$', '\1')
    ELSE u
END
FROM stripped;
$function$;

COMMENT ON FUNCTION pgext.repo_url_norm(TEXT) IS 'Normalize repository/homepage URLs for extension catalog deduplication';

CREATE TABLE IF NOT EXISTS pgext.gh_repo
(
    url_norm                    TEXT PRIMARY KEY,
    repo_host                   TEXT        NOT NULL DEFAULT 'github.com',
    repo_owner                  TEXT        NOT NULL,
    repo_name                   TEXT        NOT NULL,
    api_url                     TEXT        NOT NULL,
    extension_ids               INTEGER[]   NOT NULL DEFAULT '{}',
    extension_names             TEXT[]      NOT NULL DEFAULT '{}',
    extension_count             INTEGER     NOT NULL DEFAULT 0,
    status                      TEXT        NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending','collecting','fetched','rate_limited','blocked','error')),
    attempts                    INTEGER     NOT NULL DEFAULT 0,
    http_status                 INTEGER,
    etag                        TEXT,
    rate_limit_remaining        INTEGER,
    rate_limit_reset            TIMESTAMPTZ,
    api_json                    JSONB,
    stargazers_count            INTEGER,
    forks_count                 INTEGER,
    watchers_count              INTEGER,
    subscribers_count           INTEGER,
    pushed_at                   TIMESTAMPTZ,
    updated_at_api              TIMESTAMPTZ,
    fetched_at                  TIMESTAMPTZ,
    error                       TEXT,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    default_branch              TEXT,
    archived                    BOOLEAN,
    last_commit_at              TIMESTAMPTZ,
    last_commit_sha             TEXT,
    last_commit_html_url        TEXT,
    latest_release_tag          TEXT,
    latest_release_published_at TIMESTAMPTZ,
    latest_release_created_at   TIMESTAMPTZ,
    last_release_at             TIMESTAMPTZ,
    latest_tag_name             TEXT,
    latest_tag_at               TIMESTAMPTZ,
    latest_tag_date_source      TEXT,
    latest_tag_target_type      TEXT,
    latest_tag_commit_sha       TEXT,
    latest_tag_commit_at        TIMESTAMPTZ,
    last_release_or_tag_at      TIMESTAMPTZ,
    last_release_or_tag_source  TEXT,
    last_update_at              TIMESTAMPTZ,
    last_update_source          TEXT,
    activity_json               JSONB
);

CREATE INDEX IF NOT EXISTS gh_repo_status_idx
    ON pgext.gh_repo(status, updated_at);
CREATE INDEX IF NOT EXISTS gh_repo_owner_repo_idx
    ON pgext.gh_repo(lower(repo_owner), lower(repo_name));
CREATE INDEX IF NOT EXISTS gh_repo_last_commit_at_idx
    ON pgext.gh_repo(last_commit_at DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS gh_repo_last_release_or_tag_at_idx
    ON pgext.gh_repo(last_release_or_tag_at DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS gh_repo_last_update_at_idx
    ON pgext.gh_repo(last_update_at DESC NULLS LAST);

COMMENT ON TABLE pgext.gh_repo IS 'GitHub repository metadata and activity cache keyed by normalized repository URL.';
COMMENT ON COLUMN pgext.gh_repo.extension_ids IS 'Current pgext.universe ids associated with this repository.';
COMMENT ON COLUMN pgext.gh_repo.extension_names IS 'Current pgext.universe names associated with this repository.';
COMMENT ON COLUMN pgext.gh_repo.api_json IS 'Latest successful raw GitHub repository REST response.';
COMMENT ON COLUMN pgext.gh_repo.subscribers_count IS 'GitHub subscribers_count, the explicit watch count.';
COMMENT ON COLUMN pgext.gh_repo.activity_json IS 'Auditable REST commit and GraphQL release/tag evidence for the latest attempt.';



-----------------------------------
-- Universe to Extension Map
-----------------------------------
-- DROP VIEW IF EXISTS pgext.ext;
CREATE OR REPLACE VIEW pgext.ext AS
SELECT u.id, u.name, u.pkg, u.lead_ext, u.category, 'available'::TEXT AS state,
       u.url, u.license, u.tags, u.version,
       COALESCE(u.extra->>'repo', CASE WHEN u.contrib THEN 'CONTRIB' WHEN u.rpm_repo = u.deb_repo THEN u.rpm_repo WHEN u.rpm_repo IS NULL THEN u.deb_repo WHEN u.deb_repo IS NULL THEN u.rpm_repo ELSE 'MIXED' END) AS repo,
       u.lang, u.contrib, u.name = u.lead_ext AS lead, u.has_bin, u.has_lib, u.need_ddl, u.need_load, u.trusted, u.relocatable,
       u.schemas, u.pg_ver, u.requires, u.required_by AS require_by, u.see_also,
       u.rpm_ver, u.rpm_repo, u.rpm_pkg, u.rpm_pg::TEXT[] AS rpm_pg, u.rpm_deps,
       u.deb_ver, u.deb_repo, u.deb_pkg, u.deb_deps, u.deb_pg::TEXT[] AS deb_pg, u.tarball AS source,
       (u.extra - 'repo') || jsonb_strip_nulls(jsonb_build_object('type', u.kind, 'kernel', u.kernel, 'vendor', u.vendor, 'star', u.stars, 'pgxn', NULLIF(u.pgxn_url IS NOT NULL, false), 'pgrx', u.pgrx_ver, 'rpm', NULLIF(u.rpm_build, false), 'deb', NULLIF(u.deb_build, false), 'lib', array_to_string(u.libs, ','))) AS extra,
       u.en_desc, u.zh_desc, u.comment, u.mtime
FROM pgext.universe AS u
WHERE u.packaged;

COMMENT ON VIEW pgext.ext IS 'Compatibility projection of packaged pgext.universe rows in pgext.extension format.';

-- END PGEXT UNIVERSE DDL




-----------------------------------
-- Extension Documentation
-----------------------------------
-- Local Markdown documentation for each curated extension.
-- English and Chinese docs are synchronized from stub/ and stub-zh/.
CREATE TABLE IF NOT EXISTS pgext.doc
(
    id          INTEGER PRIMARY KEY,
    ext         TEXT NOT NULL UNIQUE,
    pkg         TEXT NOT NULL,
    repo_url    TEXT,
    license_url TEXT,
    control_url TEXT,
    author_url  TEXT,
    home_url    TEXT,
    cargo_url   TEXT,
    en_doc      TEXT,
    zh_doc      TEXT
);

CREATE INDEX IF NOT EXISTS doc_ext_pkg_idx ON pgext.doc (ext, pkg);

COMMENT ON TABLE pgext.doc IS 'PostgreSQL extension local documentation synchronized from stub directories against pgext.universe';
COMMENT ON COLUMN pgext.doc.id IS 'Extension identifier copied from pgext.universe.id';
COMMENT ON COLUMN pgext.doc.ext IS 'Extension name copied from pgext.universe.name';
COMMENT ON COLUMN pgext.doc.pkg IS 'Package name copied from pgext.universe.pkg';
COMMENT ON COLUMN pgext.doc.repo_url IS 'Source repository URL copied from pgext.universe.url';
COMMENT ON COLUMN pgext.doc.license_url IS 'Optional upstream license URL';
COMMENT ON COLUMN pgext.doc.control_url IS 'Optional upstream control file URL';
COMMENT ON COLUMN pgext.doc.author_url IS 'Optional upstream author or maintainer URL';
COMMENT ON COLUMN pgext.doc.home_url IS 'Optional upstream homepage URL';
COMMENT ON COLUMN pgext.doc.cargo_url IS 'pgrx Cargo.toml file URL for rust extension';
COMMENT ON COLUMN pgext.doc.en_doc IS 'English Markdown documentation from stub/<ext>.md';
COMMENT ON COLUMN pgext.doc.zh_doc IS 'Chinese Markdown documentation from stub-zh/<ext>.md';


-----------------------------------
-- Extension Changelog
-----------------------------------
-- Per-package release history distilled from the RPM/DEB release notes.
-- One row per (release batch date, normalized package); RPM and DEB sides of
-- the same batch are merged under one aligned date. Generated from
-- pgext.cloud/content/release/{rpm,deb}{,.zh}.md by bin/changelog.py into db/changelog.csv.
CREATE TABLE IF NOT EXISTS pgext.changelog
(
    ds      DATE NOT NULL, -- release batch date (RPM/DEB sides aligned)
    pkg     TEXT NOT NULL, -- normalized extension package name (pgext.extension.pkg)
    old_ver TEXT,          -- version before this batch (NULL: new package / not recorded)
    new_ver TEXT,          -- version after this batch (NULL: unchanged rebuild / not recorded)
    note_en TEXT,          -- English release comment
    note_zh TEXT,          -- Chinese release comment
    PRIMARY KEY (ds, pkg)
);

CREATE INDEX IF NOT EXISTS changelog_pkg_ds_idx ON pgext.changelog (pkg, ds DESC);

COMMENT ON TABLE pgext.changelog IS 'Extension package release history merged from RPM/DEB release notes';
COMMENT ON COLUMN pgext.changelog.ds IS 'Release batch date; RPM and DEB sides of one batch share the same aligned date';
COMMENT ON COLUMN pgext.changelog.pkg IS 'Normalized package name matching pgext.extension.pkg (kernel packages keep their own names)';
COMMENT ON COLUMN pgext.changelog.old_ver IS 'Package version before this batch; NULL for new packages or unrecorded values';
COMMENT ON COLUMN pgext.changelog.new_ver IS 'Package version after this batch; NULL for unchanged rebuilds or unrecorded values';
COMMENT ON COLUMN pgext.changelog.note_en IS 'English release comment for this package in this batch';
COMMENT ON COLUMN pgext.changelog.note_zh IS 'Chinese release comment for this package in this batch';


-----------------------------------
-- Extension Visit Counter
-----------------------------------
-- Global page hit / download counters keyed by extension name. Server
-- processes accumulate increments in memory and flush them periodically with
-- additive updates (visit = visit + delta), so multiple pgext processes can
-- share this table without conflicting on absolute values.
CREATE TABLE IF NOT EXISTS pgext.counter
(
    ext      TEXT NOT NULL PRIMARY KEY, -- extension name (pgext.universe.name)
    visit    BIGINT NOT NULL DEFAULT 0, -- accumulated page visit count
    download BIGINT NOT NULL DEFAULT 0  -- accumulated package download count
);

COMMENT ON TABLE pgext.counter IS 'Extension page visit / download counters, updated additively by pgext serve';
COMMENT ON COLUMN pgext.counter.ext IS 'Extension name this counter belongs to';
COMMENT ON COLUMN pgext.counter.visit IS 'Accumulated page visit count across all server processes';
COMMENT ON COLUMN pgext.counter.download IS 'Accumulated package download count across all server processes';


-----------------------------------
-- YUM Packages
-----------------------------------
-- Parsed RPM package metadata from the primary XML named by repomd.xml.
-- DROP TABLE IF EXISTS pgext.dnf;
CREATE TABLE IF NOT EXISTS pgext.dnf
(
    repo             TEXT    NOT NULL REFERENCES pgext.repository (id), -- Repository identifier
    pkg_key          INTEGER NOT NULL,                                  -- One-based package ordinal in primary XML
    pkg_id           TEXT    NOT NULL,                                  -- Package checksum identifier
    name             TEXT    NOT NULL,                                  -- RPM package name
    arch             TEXT,                                              -- Target architecture (x86_64, aarch64, noarch)
    version          TEXT,                                              -- Package version
    epoch            TEXT,                                              -- RPM epoch value
    release          TEXT,                                              -- RPM release string
    summary          TEXT,                                              -- Short package description
    description      TEXT,                                              -- Detailed package description
    url              TEXT,                                              -- Project homepage URL
    time_file        INTEGER,                                           -- File timestamp (Unix epoch)
    time_build       INTEGER,                                           -- Build timestamp (Unix epoch)
    rpm_license      TEXT,                                              -- Package license
    rpm_vendor       TEXT,                                              -- Package vendor/maintainer
    rpm_group        TEXT,                                              -- RPM package group classification
    rpm_buildhost    TEXT,                                              -- Hostname where package was built
    rpm_sourcerpm    TEXT,                                              -- Source RPM filename
    rpm_header_start INTEGER,                                           -- RPM header start offset
    rpm_header_end   INTEGER,                                           -- RPM header end offset
    rpm_packager     TEXT,                                              -- Person/organization who packaged
    size_package     INTEGER,                                           -- Package file size in bytes
    size_installed   INTEGER,                                           -- Installed size in bytes
    size_archive     INTEGER,                                           -- Archive size in bytes
    location_href    TEXT,                                              -- Relative package file path
    location_base    TEXT,                                              -- Base URL for package download
    checksum_type    TEXT,                                              -- Checksum algorithm (sha256, etc.)
    PRIMARY KEY (repo, pkg_key)
);
COMMENT ON TABLE pgext.dnf IS 'RPM package metadata parsed from repository primary XML';
COMMENT ON COLUMN pgext.dnf.repo IS 'Repository identifier (foreign key to pgext.repository)';
COMMENT ON COLUMN pgext.dnf.pkg_key IS 'One-based package ordinal within this primary XML snapshot; not a stable package identifier';
COMMENT ON COLUMN pgext.dnf.pkg_id IS 'Package checksum identifier used for integrity verification';
COMMENT ON COLUMN pgext.dnf.name IS 'RPM package name (e.g., postgresql17-pgvector)';
COMMENT ON COLUMN pgext.dnf.arch IS 'Target CPU architecture: x86_64, aarch64, or noarch for arch-independent packages';
COMMENT ON COLUMN pgext.dnf.version IS 'Package version string';
COMMENT ON COLUMN pgext.dnf.epoch IS 'RPM epoch for version comparison (usually 0 or empty)';
COMMENT ON COLUMN pgext.dnf.release IS 'RPM release identifier (e.g., 1.el9)';
COMMENT ON COLUMN pgext.dnf.summary IS 'One-line package summary description';
COMMENT ON COLUMN pgext.dnf.description IS 'Detailed multi-line package description';
COMMENT ON COLUMN pgext.dnf.url IS 'Project homepage or documentation URL';
COMMENT ON COLUMN pgext.dnf.time_file IS 'File modification timestamp in Unix epoch seconds';
COMMENT ON COLUMN pgext.dnf.time_build IS 'Package build timestamp in Unix epoch seconds';
COMMENT ON COLUMN pgext.dnf.rpm_license IS 'Software license(s) of the package';
COMMENT ON COLUMN pgext.dnf.rpm_vendor IS 'Package vendor/maintainer organization';
COMMENT ON COLUMN pgext.dnf.rpm_group IS 'RPM package group for categorization';
COMMENT ON COLUMN pgext.dnf.rpm_buildhost IS 'Hostname of the build system';
COMMENT ON COLUMN pgext.dnf.rpm_sourcerpm IS 'Source RPM filename used to build this package';
COMMENT ON COLUMN pgext.dnf.rpm_header_start IS 'Start byte offset of RPM header in package file';
COMMENT ON COLUMN pgext.dnf.rpm_header_end IS 'End byte offset of RPM header in package file';
COMMENT ON COLUMN pgext.dnf.rpm_packager IS 'Name and email of the person/org who created the package';
COMMENT ON COLUMN pgext.dnf.size_package IS 'Size of the RPM package file in bytes';
COMMENT ON COLUMN pgext.dnf.size_installed IS 'Disk space required after installation in bytes';
COMMENT ON COLUMN pgext.dnf.size_archive IS 'Size of the compressed payload archive in bytes';
COMMENT ON COLUMN pgext.dnf.location_href IS 'Relative path to package file in repository';
COMMENT ON COLUMN pgext.dnf.location_base IS 'Base URL prefix for package download location';
COMMENT ON COLUMN pgext.dnf.checksum_type IS 'Checksum algorithm type (sha256, sha1, md5)';


-----------------------------------
-- APT Packages
-----------------------------------
-- Parsed APT/DEB repository package metadata from Packages files
-- DROP TABLE IF EXISTS pgext.apt;
CREATE TABLE IF NOT EXISTS pgext.apt
(
    repo         TEXT NOT NULL REFERENCES pgext.repository (id), -- Repository identifier
    package      TEXT NOT NULL,                                  -- Package name
    version      TEXT NOT NULL,                                  -- Package version string
    architecture TEXT NOT NULL,                                  -- Target architecture (amd64, arm64, all)
    size         INTEGER,                                        -- Package file size in bytes
    size_install INTEGER,                                        -- Installed size in kilobytes
    priority     TEXT,                                           -- Package priority (required, important, standard, optional, extra)
    section      TEXT,                                           -- Package section/category
    filename     TEXT,                                           -- Relative path to .deb file
    sha256       TEXT,                                           -- SHA256 checksum for integrity verification
    sha1         TEXT,                                           -- SHA1 checksum (legacy)
    md5sum       TEXT,                                           -- MD5 checksum (legacy)
    maintainer   TEXT,                                           -- Package maintainer name and email
    homepage     TEXT,                                           -- Project homepage URL
    depends      TEXT,                                           -- Required package dependencies
    source       TEXT,                                           -- Source package name
    provides     TEXT,                                           -- Virtual package names provided
    recommends   TEXT,                                           -- Recommended additional packages
    suggests     TEXT,                                           -- Suggested related packages
    conflicts    TEXT,                                           -- Packages that conflict with this one
    breaks       TEXT,                                           -- Packages broken by this version
    replaces     TEXT,                                           -- Packages replaced by this one
    enhances     TEXT,                                           -- Packages enhanced by this one
    pre_depends  TEXT,                                           -- Pre-installation dependencies
    build_ids    TEXT,                                           -- Debug build identifiers
    package_type TEXT,                                           -- Package type (deb, udeb for installer)
    auto_built   TEXT,                                           -- Automated build flag
    multi_arch   TEXT,                                           -- Multi-architecture support (same, foreign, allowed)
    description  TEXT,                                           -- Full package description
    extra        JSONB,                                          -- Additional fields in JSON format
    PRIMARY KEY (repo, package, version, architecture)
);
COMMENT ON TABLE pgext.apt IS 'APT/DEB Package Metadata Parsed from Repository Packages Files';
COMMENT ON COLUMN pgext.apt.repo IS 'Repository identifier (foreign key to pgext.repository)';
COMMENT ON COLUMN pgext.apt.package IS 'Debian package name (e.g., postgresql-17-pgvector)';
COMMENT ON COLUMN pgext.apt.version IS 'Package version string including upstream and Debian revision';
COMMENT ON COLUMN pgext.apt.architecture IS 'Target architecture: amd64 (x86_64), arm64 (aarch64), or all (arch-independent)';
COMMENT ON COLUMN pgext.apt.size IS 'Size of the .deb package file in bytes';
COMMENT ON COLUMN pgext.apt.size_install IS 'Approximate disk space required after installation in kilobytes';
COMMENT ON COLUMN pgext.apt.priority IS 'Package priority level: required, important, standard, optional, or extra';
COMMENT ON COLUMN pgext.apt.section IS 'Package category/section for organization (database, admin, libs, etc.)';
COMMENT ON COLUMN pgext.apt.filename IS 'Relative path to .deb file within repository';
COMMENT ON COLUMN pgext.apt.sha256 IS 'SHA256 cryptographic checksum for package integrity verification';
COMMENT ON COLUMN pgext.apt.sha1 IS 'SHA1 checksum (legacy, less secure than SHA256)';
COMMENT ON COLUMN pgext.apt.md5sum IS 'MD5 checksum (legacy, primarily for backward compatibility)';
COMMENT ON COLUMN pgext.apt.maintainer IS 'Package maintainer name and email address';
COMMENT ON COLUMN pgext.apt.homepage IS 'Project homepage or documentation URL';
COMMENT ON COLUMN pgext.apt.depends IS 'Comma-separated list of required package dependencies';
COMMENT ON COLUMN pgext.apt.source IS 'Source package name if different from binary package';
COMMENT ON COLUMN pgext.apt.provides IS 'Virtual package names that this package provides';
COMMENT ON COLUMN pgext.apt.recommends IS 'Recommended packages that enhance functionality';
COMMENT ON COLUMN pgext.apt.suggests IS 'Suggested optional packages for additional features';
COMMENT ON COLUMN pgext.apt.conflicts IS 'Packages that cannot be installed alongside this one';
COMMENT ON COLUMN pgext.apt.breaks IS 'Package versions broken by installing this package';
COMMENT ON COLUMN pgext.apt.replaces IS 'Packages that this package replaces or supersedes';
COMMENT ON COLUMN pgext.apt.enhances IS 'Packages whose functionality is enhanced by this package';
COMMENT ON COLUMN pgext.apt.pre_depends IS 'Dependencies that must be configured before installing this package';
COMMENT ON COLUMN pgext.apt.build_ids IS 'Debug symbol build identifiers for debugging';
COMMENT ON COLUMN pgext.apt.package_type IS 'Package type: deb (standard) or udeb (installer micro-package)';
COMMENT ON COLUMN pgext.apt.auto_built IS 'Whether package was automatically built by build system';
COMMENT ON COLUMN pgext.apt.multi_arch IS 'Multi-architecture support: same, foreign, allowed, or no';
COMMENT ON COLUMN pgext.apt.description IS 'Full package description with synopsis and detailed information';
COMMENT ON COLUMN pgext.apt.extra IS 'Additional non-standard fields stored as JSONB for flexibility';

-----------------------------------
-- BIN: RPM/DEB binary packages
-----------------------------------
-- DROP TABLE IF EXISTS pgext.bin;
CREATE TABLE IF NOT EXISTS pgext.bin
(
    pg         INTEGER REFERENCES pgext.pg (pg),                -- PostgreSQL major version; active build targets are 15-19
    os         TEXT REFERENCES pgext.os (os),                   -- OS identifier (e.g., 'el9.x86_64', 'u24.aarch64')
    name       TEXT,                                            -- Full package name with version
    repo       TEXT REFERENCES pgext.repository (id),           -- Source repository identifier
    ver        TEXT,                                            -- Raw package version including nonzero epoch and release
    version    TEXT,                                            -- Cleansed semantic version number
    file       TEXT,                                            -- Package filename
    sha256     TEXT,                                            -- SHA256 checksum
    href       TEXT,                                            -- href URL for download (+default_url/mirror_url)
    size       integer,                                         -- Package file size in bytes
    size_full  integer                                          -- Installed size in bytes
);

CREATE INDEX IF NOT EXISTS package_pg_os_idx ON pgext.bin USING BTREE (pg,os);
CREATE INDEX IF NOT EXISTS package_name_ver_idx ON pgext.bin USING BTREE (name,pg,os);

COMMENT ON TABLE pgext.bin IS 'Binary Packages (RPM/DEB) for PostgreSQL Extensions';
COMMENT ON COLUMN pgext.bin.pg IS 'PostgreSQL major version this package is built for (14, 15, 16, 17, 18, 19)';
COMMENT ON COLUMN pgext.bin.os IS 'Operating system and architecture identifier (e.g., el9.x86_64, u24.aarch64)';
COMMENT ON COLUMN pgext.bin.repo IS 'Source repository identifier this package was parsed from';
COMMENT ON COLUMN pgext.bin.name IS 'Full package name including PostgreSQL version (e.g., postgresql-17-pgvector)';
COMMENT ON COLUMN pgext.bin.ver IS 'Complete raw version string combining version and release';
COMMENT ON COLUMN pgext.bin.version IS 'Cleansed semantic version number';
COMMENT ON COLUMN pgext.bin.file IS 'Package filename for download (e.g., postgresql17-pgvector-0.7.0-1.el9.x86_64.rpm)';
COMMENT ON COLUMN pgext.bin.sha256 IS 'SHA256 cryptographic checksum for package integrity verification';
COMMENT ON COLUMN pgext.bin.href IS 'Relative href URL for downloading the package (combined with base URL)';
COMMENT ON COLUMN pgext.bin.size IS 'Package file size in bytes (download size)';
COMMENT ON COLUMN pgext.bin.size_full IS 'Installed size';


-----------------------------------
-- Extension Package Availability
-----------------------------------
-- DROP TYPE IF EXISTS pgext.pkg_state CASCADE;
CREATE TYPE pgext.pkg_state AS ENUM ('AVAIL', 'MISS', 'N/A');

-- Cross-reference table showing extension package availability across PG versions and OS platforms
-- DROP TABLE IF EXISTS pgext.pkg CASCADE;
CREATE TABLE IF NOT EXISTS pgext.pkg
(
    pg      INTEGER REFERENCES pgext.pg,            -- PostgreSQL major version; active build targets are 15-19
    os      TEXT REFERENCES pgext.os,               -- OS identifier (e.g., 'el9.x86_64', 'u24.aarch64')
    name    TEXT,                                   -- Versioned package name (e.g., 'postgresql-17-pgvector')
    pkg     TEXT,                                   -- Normalized extension package name (like pgvector, postgis)
    ext     TEXT REFERENCES pgext.extension (name) ON DELETE CASCADE, -- Leading extension name in this package
    state   pgext.pkg_state DEFAULT 'MISS',         -- State: AVAIL, MISS, N/A
    hide    BOOLEAN         DEFAULT false,          -- Hide this entry in the extension category listing
    org     TEXT            DEFAULT NULL,           -- Repository source of latest package (pgdg or pigsty)
    version TEXT            DEFAULT NULL,           -- Latest available version for this combination
    count   BIGINT          DEFAULT 0,              -- Number of available package variants
    PRIMARY KEY (pg, os, pkg)
);
CREATE INDEX IF NOT EXISTS pkg_pg_os_name_idx ON pgext.pkg (pg, os, name);
CREATE INDEX IF NOT EXISTS pkg_pkg_os_pg_idx ON pgext.pkg (pkg, os, pg);

COMMENT ON TABLE pgext.pkg IS 'PostgreSQL Extension Package Availability Table';
COMMENT ON COLUMN pgext.pkg.pg IS 'PostgreSQL major version number (19,18,17,...)';
COMMENT ON COLUMN pgext.pkg.os IS 'OS and architecture identifier in format os_code.arch (e.g., el9.x86_64, u24.aarch64)';
COMMENT ON COLUMN pgext.pkg.pkg IS 'Normalized extension package name like pgvector, postgis';
COMMENT ON COLUMN pgext.pkg.ext IS 'Leading extension name within this package';
COMMENT ON COLUMN pgext.pkg.name IS 'Full versioned package name (e.g., postgresql-17-pgvector, postgresql-16-postgis)';
COMMENT ON COLUMN pgext.pkg.state IS 'State code: AVAIL, MISS, N/A';
COMMENT ON COLUMN pgext.pkg.org IS 'Latest package source organization (pgdg or pigsty)';
COMMENT ON COLUMN pgext.pkg.version IS 'Latest available package version for this specific PG+OS combination';
COMMENT ON COLUMN pgext.pkg.count IS 'Count of available package variants (including different repos and versions)';

-----------------------------------
-- Domain: Semantic Version
-----------------------------------
-- DROP DOMAIN pgext.version CASCADE;
CREATE DOMAIN pgext.version AS TEXT;

-- BEGIN PGEXT VERSION FUNCTIONS
-- Sort native versions once per row. Integer arrays compare lexicographically
-- without depending on database collation or overflowing long digit runs.
CREATE OR REPLACE FUNCTION pgext.version_segment_key(part TEXT, deb BOOLEAN) RETURNS INTEGER[] AS $$
DECLARE
    result INTEGER[] := '{}';
    token TEXT;
    digits TEXT;
    code INTEGER;
    numeric_end BOOLEAN := false;
BEGIN
    FOR token IN SELECT m[1] FROM regexp_matches(part COLLATE "C",
            CASE WHEN deb THEN '([0-9]+|.)' ELSE '([0-9]+|[a-zA-Z]+|[~^])' END, 'g') AS m
    LOOP
        code := ascii(token);
        numeric_end := code BETWEEN 48 AND 57;
        IF numeric_end THEN
            -- RPM numbers sort after letters. In dpkg's non-digit pass,
            -- a number starts at the same rank as the end of the string.
            digits := ltrim(token, '0');
            result := result || ARRAY[CASE WHEN deb THEN 0 ELSE 3 END, length(digits)];
            FOR i IN 1..length(digits) LOOP
                result := array_append(result, ascii(substr(digits, i, 1)));
            END LOOP;
        ELSIF token = '~' THEN
            result := array_append(result, -1);
        ELSIF deb THEN
            -- Letters sort before punctuation, both in ASCII order.
            result := array_append(result, CASE WHEN code BETWEEN 65 AND 90 OR code BETWEEN 97 AND 122
                                               THEN code ELSE code + 256 END);
        ELSIF token = '^' THEN
            -- RPM snapshots sort after end (0), before alpha (2) or numeric (3).
            result := array_append(result, 1);
        ELSE
            result := array_append(result, 2);
            FOR i IN 1..length(token) LOOP
                result := array_append(result, ascii(substr(token, i, 1)));
            END LOOP;
            result := array_append(result, 0);
        END IF;
    END LOOP;
    -- dpkg compares an omitted trailing numeric run as zero.
    IF deb AND NOT numeric_end THEN result := result || ARRAY[0, 0]; END IF;
    RETURN array_append(result, 0);
END;
$$ LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE;

CREATE OR REPLACE FUNCTION pgext.package_version_key(ver TEXT, fmt TEXT) RETURNS INTEGER[] AS $$
DECLARE
    epoch TEXT := substring(ver FROM '^([0-9]+):');
    parts TEXT[];
    deb BOOLEAN := fmt = 'deb';
BEGIN
    IF epoch IS NOT NULL THEN ver := substr(ver, length(epoch) + 2); END IF;
    -- Split at the last dash. Debian upstream versions can contain dashes.
    parts := regexp_match(ver, '^(.*)-([^-]*)$');
    RETURN pgext.version_segment_key(coalesce(epoch, '0'), false)
        || pgext.version_segment_key(coalesce(parts[1], ver), deb)
        || pgext.version_segment_key(coalesce(parts[2], ''), deb);
END;
$$ LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE;

-- Keep the original domain and operators for clients comparing untyped EVRs.
CREATE OR REPLACE FUNCTION pgext.version_segment_compare(v1 TEXT, v2 TEXT) RETURNS INTEGER AS $$
    SELECT pg_catalog.btarraycmp(pgext.package_version_key(replace(v1, '-', '.'), 'rpm'),
                                 pgext.package_version_key(replace(v2, '-', '.'), 'rpm'))
$$ LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;

CREATE OR REPLACE FUNCTION pgext.version_compare(v1 TEXT, v2 TEXT) RETURNS INTEGER AS $$
    SELECT pg_catalog.btarraycmp(pgext.package_version_key(v1, 'rpm'), pgext.package_version_key(v2, 'rpm'))
$$ LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
-- END PGEXT VERSION FUNCTIONS

-- Comparison operators (SQL for performance)
CREATE OR REPLACE FUNCTION pgext.version_lt(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) < 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_le(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) <= 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_eq(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) = 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_ne(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) <> 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_ge(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) >= 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_gt(pgext.version, pgext.version) RETURNS BOOLEAN AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT) > 0' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;
CREATE OR REPLACE FUNCTION pgext.version_cmp(pgext.version, pgext.version) RETURNS INTEGER AS 'SELECT pgext.version_compare($1::TEXT, $2::TEXT)' LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE;

-- Operator definitions (compact inline form)
CREATE OPERATOR pgext.< (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_lt, COMMUTATOR = OPERATOR(pgext.>), NEGATOR = OPERATOR(pgext.>=), RESTRICT = scalarltsel, JOIN = scalarltjoinsel);
CREATE OPERATOR pgext.<= (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_le, COMMUTATOR = OPERATOR(pgext.>=), NEGATOR = OPERATOR(pgext.>), RESTRICT = scalarlesel, JOIN = scalarlejoinsel);
CREATE OPERATOR pgext.= (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_eq, COMMUTATOR = OPERATOR(pgext.=), NEGATOR = OPERATOR(pgext.<>), RESTRICT = eqsel, JOIN = eqjoinsel);
CREATE OPERATOR pgext.<> (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_ne, COMMUTATOR = OPERATOR(pgext.<>), NEGATOR = OPERATOR(pgext.=), RESTRICT = neqsel, JOIN = neqjoinsel);
CREATE OPERATOR pgext.>= (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_ge, COMMUTATOR = OPERATOR(pgext.<=), NEGATOR = OPERATOR(pgext.<), RESTRICT = scalargesel, JOIN = scalargejoinsel);
CREATE OPERATOR pgext.> (LEFTARG = pgext.version, RIGHTARG = pgext.version, PROCEDURE = pgext.version_gt, COMMUTATOR = OPERATOR(pgext.<), NEGATOR = OPERATOR(pgext.<=), RESTRICT = scalargtsel, JOIN = scalargtjoinsel);

-- Optional compatibility class for clients that index pgext.version explicitly.
-- Package queries and views use package_version_key on every installation.
DO $legacy$
BEGIN
    IF current_setting('is_superuser')::boolean THEN
        CREATE OPERATOR CLASS pgext.version_ops DEFAULT FOR TYPE pgext.version USING btree AS
            OPERATOR 1 pgext.<, OPERATOR 2 pgext.<=, OPERATOR 3 pgext.=, OPERATOR 4 pgext.>=, OPERATOR 5 pgext.>,
            FUNCTION 1 pgext.version_cmp(pgext.version, pgext.version);
    END IF;
END
$legacy$;


-----------------------------------
-- What-if Package Availability
-----------------------------------
-- pgext.pkg recomputed as if only one repository organization existed:
-- a slot is AVAIL only when that org ships a matching binary; slots that are
-- N/A on the real matrix stay N/A; every other slot degrades to MISS.
-- org/version/count describe the surviving organization only. `pgext serve`
-- inlines the same logic for /api/v1/matrix?repo=pgdg|pigsty, so these views
-- exist for analysis and as the canonical definition of the what-if worlds.
-- BEGIN PGEXT VERSION VIEWS
CREATE OR REPLACE VIEW pgext.pkg_pgdg AS
SELECT p.pg, p.os, p.name, p.pkg, p.ext,
       CASE WHEN o.count > 0 THEN 'AVAIL'
            WHEN p.state = 'N/A' THEN 'N/A'
            ELSE 'MISS' END::pgext.pkg_state AS state,
       p.hide,
       CASE WHEN o.count > 0 THEN 'pgdg' END AS org,
       o.version,
       coalesce(o.count, 0) AS count
FROM pgext.pkg p
LEFT JOIN (SELECT b.pg, b.os, b.name, count(*) AS count,
                  (array_agg(b.version ORDER BY pgext.package_version_key(b.ver, r.type) DESC NULLS LAST))[1] AS version
           FROM pgext.bin b JOIN pgext.repository r ON r.id = b.repo
           WHERE r.org = 'pgdg'
           GROUP BY b.pg, b.os, b.name) o
          ON o.pg = p.pg AND o.os = p.os AND o.name = p.name;

COMMENT ON VIEW pgext.pkg_pgdg IS 'pgext.pkg as if only PGDG repositories existed (Pigsty removed)';

CREATE OR REPLACE VIEW pgext.pkg_pigsty AS
SELECT p.pg, p.os, p.name, p.pkg, p.ext,
       CASE WHEN o.count > 0 THEN 'AVAIL'
            WHEN p.state = 'N/A' THEN 'N/A'
            ELSE 'MISS' END::pgext.pkg_state AS state,
       p.hide,
       CASE WHEN o.count > 0 THEN 'pigsty' END AS org,
       o.version,
       coalesce(o.count, 0) AS count
FROM pgext.pkg p
LEFT JOIN (SELECT b.pg, b.os, b.name, count(*) AS count,
                  (array_agg(b.version ORDER BY pgext.package_version_key(b.ver, r.type) DESC NULLS LAST))[1] AS version
           FROM pgext.bin b JOIN pgext.repository r ON r.id = b.repo
           WHERE r.org = 'pigsty'
           GROUP BY b.pg, b.os, b.name) o
          ON o.pg = p.pg AND o.os = p.os AND o.name = p.name;

COMMENT ON VIEW pgext.pkg_pigsty IS 'pgext.pkg as if only Pigsty repositories existed (PGDG removed)';
-- END PGEXT VERSION VIEWS


-----------------------------------
-- View: Extension Summary
-----------------------------------
CREATE OR REPLACE VIEW pgext.summary AS
SELECT 1::INTEGER AS id, 'ALL Extensions' AS title, count(*) AS total,
       count(*) FILTER ( WHERE rpm_repo = 'PGDG' or deb_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE rpm_repo = 'PIGSTY' or deb_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, 0 AS miss,
       count(*) FILTER ( WHERE pg_ver @> '{19}') AS pg19, count(*) FILTER ( WHERE pg_ver @> '{18}') AS pg18, count(*) FILTER ( WHERE pg_ver @> '{17}') AS pg17, count(*) FILTER ( WHERE pg_ver @> '{16}') AS pg16, count(*) FILTER ( WHERE pg_ver @> '{15}') AS pg15, count(*) FILTER ( WHERE pg_ver @> '{14}') AS pg14
FROM pgext.extension
UNION ALL
SELECT 2::INTEGER AS id, 'EL Extensions' AS title, count(*) AS total,
       count(*) FILTER ( WHERE rpm_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE rpm_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, (SELECT count(*) FROM pgext.extension) - count(*) AS miss,
       count(*) FILTER ( WHERE rpm_pg @> '{19}') AS pg19, count(*) FILTER ( WHERE rpm_pg @> '{18}') AS pg18, count(*) FILTER ( WHERE rpm_pg @> '{17}') AS pg17, count(*) FILTER ( WHERE rpm_pg @> '{16}') AS pg16, count(*) FILTER ( WHERE rpm_pg @> '{15}') AS pg15, count(*) FILTER ( WHERE rpm_pg @> '{14}') AS pg14
FROM pgext.extension WHERE rpm_repo IS NOT NULL
UNION ALL
SELECT 3::INTEGER AS id, 'Debian Extensions' AS title, count(*) AS total,
       count(*) FILTER ( WHERE deb_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE deb_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, (SELECT count(*) FROM pgext.extension) - count(*) AS miss,
       count(*) FILTER ( WHERE deb_pg @> '{19}') AS pg19, count(*) FILTER ( WHERE deb_pg @> '{18}') AS pg18, count(*) FILTER ( WHERE deb_pg @> '{17}') AS pg17, count(*) FILTER ( WHERE deb_pg @> '{16}') AS pg16, count(*) FILTER ( WHERE deb_pg @> '{15}') AS pg15, count(*) FILTER ( WHERE deb_pg @> '{14}') AS pg14
FROM pgext.extension WHERE deb_repo IS NOT NULL
UNION ALL
SELECT 4::INTEGER AS id, 'ALL Packages' AS title, count(*) AS total,
       count(*) FILTER ( WHERE rpm_repo = 'PGDG' or deb_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE rpm_repo = 'PIGSTY' or deb_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, 0 AS miss,
       count(*) FILTER ( WHERE pg_ver @> '{19}') AS pg19, count(*) FILTER ( WHERE pg_ver @> '{18}') AS pg18, count(*) FILTER ( WHERE pg_ver @> '{17}') AS pg17, count(*) FILTER ( WHERE pg_ver @> '{16}') AS pg16, count(*) FILTER ( WHERE pg_ver @> '{15}') AS pg15, count(*) FILTER ( WHERE pg_ver @> '{14}') AS pg14
FROM pgext.extension WHERE lead AND NOT contrib
UNION ALL
SELECT 5::INTEGER AS id, 'EL Packages' AS title, count(*) AS total,
       count(*) FILTER ( WHERE rpm_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE rpm_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, (SELECT count(*) FROM pgext.extension WHERE lead AND NOT contrib) - count(*) AS miss,
       count(*) FILTER ( WHERE rpm_pg @> '{19}') AS pg19, count(*) FILTER ( WHERE rpm_pg @> '{18}') AS pg18, count(*) FILTER ( WHERE rpm_pg @> '{17}') AS pg17, count(*) FILTER ( WHERE rpm_pg @> '{16}') AS pg16, count(*) FILTER ( WHERE rpm_pg @> '{15}') AS pg15, count(*) FILTER ( WHERE rpm_pg @> '{14}') AS pg14
FROM pgext.extension WHERE rpm_repo IS NOT NULL AND lead AND NOT contrib
UNION ALL
SELECT 6::INTEGER AS id, 'Debian Packages' AS title, count(*) AS total,
       count(*) FILTER ( WHERE deb_repo = 'PGDG' ) AS pgdg, count(*) FILTER ( WHERE deb_repo = 'PIGSTY' ) AS pigsty, count(*) FILTER ( WHERE contrib ) AS contrib, (SELECT count(*) FROM pgext.extension WHERE lead AND NOT contrib) - count(*) AS miss,
       count(*) FILTER ( WHERE deb_pg @> '{19}') AS pg19, count(*) FILTER ( WHERE deb_pg @> '{18}') AS pg18, count(*) FILTER ( WHERE deb_pg @> '{17}') AS pg17, count(*) FILTER ( WHERE deb_pg @> '{16}') AS pg16, count(*) FILTER ( WHERE deb_pg @> '{15}') AS pg15, count(*) FILTER ( WHERE deb_pg @> '{14}') AS pg14
FROM pgext.extension WHERE deb_repo IS NOT NULL AND lead AND NOT contrib;


-----------------------------------
-- View used by pig the PM
-----------------------------------
CREATE OR REPLACE VIEW pgext.pig AS
    SELECT
        e.id, e.name, e.pkg, e.lead_ext, e.category, e.state, e.url, e.license,
        e.tags, e.version, e.repo, e.lang, e.contrib, e.lead, e.has_bin, e.has_lib,
        e.need_ddl, e.need_load, e.trusted, e.relocatable, e.schemas, e.pg_ver,
        e.requires, e.require_by, e.see_also,
        e.rpm_ver, e.rpm_repo, e.rpm_pkg, e.rpm_pg, e.rpm_deps,
        e.deb_ver, e.deb_repo, e.deb_pkg, e.deb_deps, e.deb_pg,
        e.source,
        CASE WHEN e.lead THEN
                 COALESCE(e.extra, '{}'::jsonb) || jsonb_build_object('matrix', m.arr)
             ELSE e.extra END AS extra,
        e.en_desc, e.zh_desc, e.comment, e.mtime
    FROM pgext.extension e
             LEFT JOIN LATERAL (
        SELECT array_agg(
                       split_part(p.os,'.',1) || CASE WHEN p.os LIKE '%x86%' THEN 'i' ELSE 'a' END
                           ||':'|| p.pg ||':'|| left(p.state::TEXT,1)
                           ||':'|| CASE p.hide WHEN true THEN 't' ELSE 'f' END
                           ||':'|| COALESCE(p.count,0)
                           ||':'|| COALESCE(CASE p.org WHEN 'pgdg' then 'G' when 'pigsty' then 'P' else '' END)
                           ||':'|| COALESCE(p.version,'')
                       ORDER BY p.os, p.pg DESC
               ) AS arr
        FROM pgext.pkg p WHERE p.pkg = e.pkg
        ) m ON e.lead = true
    ORDER BY id;

COMMENT ON VIEW pgext.pig IS 'Extensions with Package Availability Matrix';
