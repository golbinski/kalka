# Check plans in CI

At the end, every pull request that changes a plan is checked, and one with an error in a plan does not pass.

## What fails the job

A CI job fails when a command ends with any exit code but 0. `kalka check` has three:

| Result | Exit code | Fails the job? |
|---|---|---|
| Error | 1 | Yes |
| Only warnings | 2 | In most CI systems yes, as any code but 0 |
| Only divergences or questions | 0 | No: they are for a person to judge |

So a warning stops a pull request unless you say otherwise. The recipe below says otherwise.

## GitHub Actions

Put this into `.github/workflows/plans.yml`, and change `docs/plans` to your folder:

```yaml
name: Plans
on:
  pull_request:
    paths: ['docs/plans/**']
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v5
      - name: Check the plans
        shell: bash
        run: |
          set -euo pipefail
          v=0.11.0
          url=https://github.com/golbinski/kalka/releases/download/v$v
          curl -fsSLO "$url/kalka_${v}_linux_amd64.tar.gz"
          curl -fsSLO "$url/SHA256SUMS"
          sha256sum -c --ignore-missing SHA256SUMS
          tar xzf "kalka_${v}_linux_amd64.tar.gz"
          "./kalka_${v}_linux_amd64/kalka" check docs/plans || [ $? -eq 2 ]
```

`v` is the [release](https://github.com/golbinski/kalka/releases) you check with. It stays the same until you change it, so a new release of kalka never fails your build.

The job downloads kalka, compares the file with the release's checksums, and checks the folder. What kalka found is in the log of the job.

**The end of the last line lets warnings pass:** `|| [ $? -eq 2 ]` turns exit code 2 into 0 and leaves 1 as it is.

## Stricter

To fail on warnings too, end the last line after `docs/plans`, or say it with an option:

```sh
kalka check docs/plans --strict
```

## More

- With `--base <commit>`, kalka also says which plans use a term or an invariant that changed since that commit. The job then needs the history of the repository (`fetch-depth: 0`).
- The checksums show that the file arrived whole. That it comes from kalka is what their signature shows: [SECURITY.md](../../SECURITY.md#checking-a-download).
- `--json` prints the same for another program ([exit codes and errors](../errors.md)).

Next: [work with an agent](../agents.md).
