# Contributing

## Proposing a change

Open a pull request against `master`. Explain the purpose and scope of the
change, list the validation you ran, and link every issue the change fixes with
`Closes #<number>`, so that each issue closes when the pull request merges.
Follow the pull request template.

## Branch names

Use `chore/<kebab-desc>` for task branches. Use a short, lowercase English
description with words separated by hyphens, for example `chore/github-actions`.

## Commit messages

Use past tense and a subject under 72 characters, including the pull request
number that GitHub appends. Do not write a description body: the subject is the
whole message. Pull requests are squash-merged, so the pull request title
becomes the subject of the one commit that lands on `master`.

## Validation

Run `make check` before opening a pull request and tick the checks in the
template. The `Test` job runs `make test` and `make build`; the `Lint` job runs
`make lint`, `make fmt-check`, and `make format-check`. Both must pass before a
pull request can merge. `make help` lists every target.
