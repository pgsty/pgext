## Usage

Sources:

- [KingresDB 0.3.1](https://github.com/KingresDB/Kingres/releases/tag/kingres-0.3.1-pg19)
- [Design and deployment](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/kingres/docs/design/ldap-password-hook-0.3.1.md)
- [Library](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/contrib/kingres_ldap_password/README.md)
- [PG18 module](https://github.com/KingresDB/Kingres/blob/fc5cd029e18536f789eec893f7b37a3fb190823a/contrib/kingres_ldap_password/README.md)
- [License](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/LICENSE)

`kingres_ldap_password` is a preload module shipped in KingresDB 0.3.1 for its PostgreSQL 18 and 19 branches. It resolves stored LDAP bind passwords at login from references in managed `pg_hba.conf` rules. The version refers to the KingresDB release.

### Enable the Module

Use the KingresDB package for the server major and the managed LDAP secret store. `kingresd` configures `kingres_ldap_password.store_dir` and includes `kingres_ldap_password` in `shared_preload_libraries`. The module initializes at server start. Check the managed settings and test a login via the intended LDAP rule after restart.

### Rotation and Upgrade

Use the KingresDB secret-management workflow for changes. Confirm that each server has the active secret before switching authentication rules. The 0.3.1 release changes the preload list and requires the documented upgrade path. The bind password is still present in the login backend during LDAP authentication. Continue to protect the store and use the appropriate LDAP transport settings.
