---
title: Command-line tools
weight: 40
---

Published builds currently provide `json-simple-path` for JSON and
`yaml-simple-path` for YAML. Both read from `-f` or standard input. Historical
releases also shipped the alternate spellings `json-simpe-path` and
`yaml-simpe-path`.

```sh
printf '{"names":["Ada","Grace"]}\n' | json-simple-path -raw 'names[-1]'
yaml-simple-path -strict -f config.yaml -e 'service.name' 'service.port'
```

The first query prints `Grace`. The second processes both paths in order.

Common options:

- `-f <file>`: input file (defaults to standard input).
- `-e <query>`: SimplePath query (repeatable; positional paths are also accepted).
- `-strict`: exit non-zero on invalid queries, missing paths, evaluation errors, or conflicting output flags.
- `-json`, `-yaml`, `-raw`: select output encoding.
- `-grep <regex>` and `-v`: filter or invert-filter matched results.
- `-n`, `-count`, `-d`, `-0`: prefix indices, print match count, or set output delimiter / NUL.

Run the command with `-h` for the full option list, or read the checked-in
[JSON manual](https://github.com/arran4/lookup/blob/main/man/json-simple-path.1)
and [YAML manual](https://github.com/arran4/lookup/blob/main/man/yaml-simple-path.1).
