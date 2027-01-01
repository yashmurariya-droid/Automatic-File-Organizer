# Security Policy

## Supported versions

SortVault is a single-binary Go CLI. The latest release is the only supported
version. Older releases do not receive security updates.

## Reporting a vulnerability

SortVault is a local-only tool: it does not upload files, does not require an
account, and does not track usage. It never deletes files and never overwrites
existing ones (clashes become `name (1)`, `name (2)`, …).

If you believe you have found a security issue, please open a bug report in this
repository and describe:

- The version of SortVault you are using.
- Your operating system.
- The steps to reproduce the issue.
- The expected vs. actual behavior.

Please do not attach private documents to an issue.

## Scope

Out of scope:
- Issues caused by modifying or deleting files outside SortVault's control.
- Issues caused by running SortVault with elevated privileges.
- Issues in third-party Go dependencies (report those to the upstream project).
