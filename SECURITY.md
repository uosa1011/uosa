# Security Policy

## Supported versions

UOSA is currently a technical preview. Security fixes are applied to the default branch; production deployments should track the latest commit and test their own configuration.

## Reporting a vulnerability

Please report security issues privately through [GitHub private vulnerability reporting](https://github.com/uosa1011/uosa/security/advisories/new) or by email to `uosa1011@gmail.com`.

Include:

- the affected component and version/commit;
- reproduction steps;
- potential impact;
- a proposed fix, if available.

Please do not open a public issue containing a password, API key, token or other secret.

## Security expectations

- Keep API keys out of source control and logs.
- Use TLS for public deployments.
- Treat `UOSA_AGENT_ENDPOINT` as a network address reachable by Hub.
- Run authentication and persistence tests after changing Hub or Agent behavior.
