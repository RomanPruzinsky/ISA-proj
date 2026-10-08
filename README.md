# ISA-proj

## Prostredie

Vyvíjané a testované v `devShell` `go` z [dev-envs](https://git.fit.vutbr.cz/NESFIT/dev-envs), commit `9aff6a51c50002d880b189657f37eff14a880413`.

```shell
nix develop ../dev-envs#go
```

alebo `make shell`. Priečinok obsahuje `.envrc` pre `direnv` - po `direnv allow` sa shell nahrá automaticky.

## Build a spustenie

```shell
make
./isa-dnsproxy <argumenty>
```

## Testovanie

TODO

## Známe obmedzenia

TODO

## Use of AI

Anthropic Claude Code (Claude Sonnet 5) was used to generate supporting artifacts, not core solution code:

- `Makefile` - generated based on structure of author's own previous IPK project makefiles
- `README.md` skeleton (section headings) and this `Use of AI` section
- `.editorconfig` - based on author's other projects' `.editorconfig` files
- `CHANGELOG.md` template - based on structure of author's own previous IPK project changelogs
- `.gitignore`

## Referencie

TODO
