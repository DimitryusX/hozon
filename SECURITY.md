# Security

## Reporting

If you find a security issue, please email **dmytro@nexol.io** before filing a public issue.

## Notes for operators

- Registration is via the CLI only; the web `/` page is a stub.
- Run `hozon-server` behind HTTPS in production (reverse proxy).
- API tokens (`hoz_...`) are long-lived when `HOZON_TOKEN_TTL=0`. Treat them like passwords; use `hozon logout` or revoke on the server when a machine is lost.
- Only **hashes** of tokens and passwords are stored in SQLite.
- Snapshot archives are not encrypted at rest in the MVP.
