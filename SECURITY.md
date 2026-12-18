# Security Policy

## Supported versions

Only the latest released version of `dcping` receives security fixes.

## Reporting a vulnerability

Please do **not** open a public issue for security problems. Use GitHub private vulnerability reporting:

https://github.com/DCNF/dcping/security/advisories/new

Include the affected version (`dcping version`), a description of the issue, and a minimal reproduction if possible. You should receive an initial response within a few days.

## Scope

In scope: the `dcping` binary and its source code (protocol parsing, TLS handling, CLI, output generation), and the CI/release workflows in this repository.

Out of scope: the hubs being pinged, the upstream `direct-connect/go-dcpp` hub implementation, and `hublist.py` in the Hublist project (report those to their respective repositories).
