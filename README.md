# cfnout

A utility tool when working with AWS CloudFormation stacks that allows you
to quickly return the value of a named stack output without having to
worry about JMESPATH or JSON vs TEXT output.

## Usage

```bash
$ cfnout --profile PROFILE --region REGION --stack STACK OUTPUT_NAME
```

where:
* PROFILE: the name of the AWS profile to use from `.aws/config`
* REGION: the region to target in AWS
* STACK: the name of the stack
* OUTPUT_NAME: The name of the output variable to return

Both the `--profile` and `--region` flags can be omitted if you have the
appropriate AWS env vars setup.  See `--help` for details.

## GitHub Actions lockfile

Every action used by the workflows is pinned to a commit in `.github/workflows/actions.lock`, and the `verify-lockfile` workflow fails if it is out of date. After adding a workflow or changing a `uses:` line, regenerate it and commit both together:

```sh
gh extension install github/gh-actions-lock
gh actions-lock
```

## License

[MIT](LICENSE)
