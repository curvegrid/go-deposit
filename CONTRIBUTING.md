# Contributing to go-deposit

Thank you for considering to help improve go-deposit! We welcome contributions from anyone on the internet.

## Development

Running tests:

```sh
make test
make lint
```

Running with test coverage:

```sh
make test-coverage
```

## Code Standards

- Write unit tests for any new functionality
- Aim for 100% test coverage on new code
- Test error conditions and edge cases

## Pull Requests

Before submitting:

- [ ] Tests pass (`make test`)
- [ ] Linter passes (`make lint`)
- [ ] New code includes tests
- [ ] Documentation updated if applicable
- [ ] Clear, descriptive commit messages

## Issues

### Bug Reports

When reporting bugs, please include:

- Go version (`go version`)
- Operating system and version
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- Relevant logs or error messages
- **Never include actual mnemonics or private keys**

### Feature Requests

When requesting features, please describe:

- Clearly describe the feature and its use case
- Explain why it would be valuable
- Consider backward compatibility
- Provide examples if possible

## License

By contributing to go-deposit, you agree that your contributions will be licensed under the [GNU General Public License v3.0](LICENSE.md).
