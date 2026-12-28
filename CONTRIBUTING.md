# Contributing to yaml

Thanks for helping! yaml is BinX's YAML: it reads files into types and trees, writes them, and changes one value of a file without touching its comments or layout.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the smallest YAML text that shows it, `binx --version`, your system). Search the issues first; it may already be there. A security problem (a crash or a hang on hostile input, a limit that doesn't hold) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/yaml/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests, the 402 cases of the YAML test suite among them, and requires every line of the package to run. A change to the reader must keep every case of the suite passing. A change to `writing/edit.bx` also passes `tests/fuzz_test.bx` with more rounds than it has by default. `interop/` compares with Go's yaml.v3 and goccy/go-yaml on random values. Format with `binx fmt`, and say what changed in the README. A change that touches speed comes with `binx bench` numbers before and after.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
