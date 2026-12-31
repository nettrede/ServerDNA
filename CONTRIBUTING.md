# Contributing

Read [DEVELOP](DEVELOP) and [the code of conduct](CODE_OF_CONDUCT.md). Start with the user need and the least data needed to solve it. Keep collection, formatting and CLI concerns separate. Use English for code and technical docs.

Include synthetic fixtures, permission failures, redaction checks and a CHANGELOG.md entry. Avoid new dependencies, outbound connections, helpers, writable caches, arbitrary file paths and privileged operations. Never attach production reports.

Maintainer review and tests on both target architectures are required before release. Contributions are submitted under the MIT license.

## From fork to merge

1. Fork nettrede/ServerDNA. Clone your fork and create a branch with `git switch -c fix/disk-labels`.
2. Make a focused change. Use synthetic examples, run the checks in DEVELOP and add a short note to CHANGELOG.md.
3. Commit and push the branch to your fork with `git push -u origin HEAD`.
4. Open a pull request against `nettrede/ServerDNA:main`. Describe the behavior before and after, test coverage, input sources and privacy impact.
5. Wait for @aleols1 to review. Push revisions to the same branch. New changes require a fresh review.

Please use the private reporting process in SECURITY.md for vulnerabilities.
