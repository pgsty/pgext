## Usage

Sources:

- [README.md](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/README.md)
- [Cargo.toml](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/lib/Cargo.toml)
- [lib.rs](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/lib/src/lib.rs)
- [deploy-pg-oauth-to-cloudnativepg.md](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/docs/deploy-pg-oauth-to-cloudnativepg.md)
- [LICENSE](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/LICENSE)

`pg_oauth` validates OIDC bearer tokens for PostgreSQL 18 connections.

### Enable and Use

Install the validator library where PostgreSQL can find it, including through the CloudNativePG 1.29 image volume described upstream. Configure the server's `oauth_validator_libraries` and the relevant OAuth entry in `pg_hba.conf`. Match the expected issuer, audience and scope to your identity provider. With `delegate_ident_mapping=1`, the validator determines which role names are permitted by the configured claim.
