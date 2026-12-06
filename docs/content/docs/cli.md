---
title: Command-line tools
weight: 40
---

Use `json-simple-path` with JSON or `yaml-simple-path` with YAML. Both also
accept standard input. Historical releases include the alternate spellings
`json-simpe-path` and `yaml-simpe-path`.

```sh
printf '{"names":["Ada","Grace"]}\n' | json-simple-path -raw 'names[-1]'
yaml-simple-path -strict -f config.yaml -e 'service.name' 'service.port'
```

The first query prints `Grace`. The second processes the two paths in order.
Strict mode returns a nonzero exit status for an invalid query, missing path
or evaluation error. Use `-json`, `-yaml` or `-raw` to select the output format.
Run the command with `-h` for the complete option list.

See the [JSON manual](https://github.com/arran4/lookup/blob/main/man/json-simple-path.1)
and [YAML manual](https://github.com/arran4/lookup/blob/main/man/yaml-simple-path.1)
for flags, examples and exit status.
