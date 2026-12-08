<a name="unreleased"></a>
## [Unreleased]


<a name="v3.5.0"></a>
## [v3.5.0] - 2026-12-08
### Features

- Add parent profile support, inheritance-aware rule sync, and active rules paging

### Bug Fixes

- Re-reconcile descendant profiles when parent profile is deleted
- Send qualityProfile when deleting a quality profile
- Retry signature and Rekor lookups in the release workflow
- Bump golang.org/x/net to v0.62.0

### Routine

- Cache CI tools by version
- Bump Go to 1.27.3
- Bump to Go 1.26.9
- Update current development version


<a name="v3.4.0"></a>
## [v3.4.0] - 2026-08-11
### Features

- Introduce SonarProject CRD ([#51](https://github.com/epam/edp-sonar-operator/issues/51))

### Routine

- Update Operator SDK from v1.39.2 to v1.42.0 ([#57](https://github.com/epam/edp-sonar-operator/issues/57))
- Update KubeRocketAI ([#55](https://github.com/epam/edp-sonar-operator/issues/55))
- Setup KubeRocketAI ([#54](https://github.com/epam/edp-sonar-operator/issues/54))
- Update codeql and codecov scan gh actions ([#48](https://github.com/epam/edp-sonar-operator/issues/48))
- Allow overriding securityContext ([#46](https://github.com/epam/edp-sonar-operator/issues/46))
- Add multi-architecture build support ([#44](https://github.com/epam/edp-sonar-operator/issues/44))
- Publish on the OperatorHub ([#38](https://github.com/epam/edp-sonar-operator/issues/38))
- Bump GitHub Actions runner image to 22.04([#40](https://github.com/epam/edp-sonar-operator/issues/40))
- Update current development version ([#38](https://github.com/epam/edp-sonar-operator/issues/38))

### Documentation

- add CLAUDE.md with repository guidance


<a name="v3.3.0"></a>
## [v3.3.0] - 2025-04-02
### Routine

- Add ImagePullSecrets field support ([#34](https://github.com/epam/edp-sonar-operator/issues/34))
- Update current development version ([#30](https://github.com/epam/edp-sonar-operator/issues/30))


<a name="v3.2.0"></a>
## [v3.2.0] - 2025-01-20
### Features

- Add possibility to securely set Sonar settings ([#28](https://github.com/epam/edp-sonar-operator/issues/28))
- Automate rekor uuid in release tag ([#15](https://github.com/epam/edp-sonar-operator/issues/15))

### Routine

- Update Pull Request Template ([#12](https://github.com/epam/edp-sonar-operator/issues/12))
- Update KubeRocketCI names and documentation links ([#25](https://github.com/epam/edp-sonar-operator/issues/25))
- Bump to Go 1.22 ([#23](https://github.com/epam/edp-sonar-operator/issues/23))
- Add codeowners file to the repo ([#19](https://github.com/epam/edp-sonar-operator/issues/19))
- Migrate from gerrit to github pipelines ([#17](https://github.com/epam/edp-sonar-operator/issues/17))
- Setup setup-envtest version instead latest ([#16](https://github.com/epam/edp-sonar-operator/issues/16))
- Bump golang.org/x/net from 0.8.0 to 0.17.0 ([#14](https://github.com/epam/edp-sonar-operator/issues/14))
- Upgrade pull request template ([#12](https://github.com/epam/edp-sonar-operator/issues/12))
- Upgrade Go to 1.20 ([#10](https://github.com/epam/edp-sonar-operator/issues/10))
- Update dependencies ([#9](https://github.com/epam/edp-sonar-operator/issues/9))
- Release version 3.1.0 on OperatorHub ([#7](https://github.com/epam/edp-sonar-operator/issues/7))
- Update current development version ([#7](https://github.com/epam/edp-sonar-operator/issues/7))

### Documentation

- Add the Quick Start section to the README ([#16](https://github.com/epam/edp-sonar-operator/issues/16))
- Align README.md for new version of sonar-operator ([#3](https://github.com/epam/edp-sonar-operator/issues/3))


<a name="v3.1.1"></a>
## [v3.1.1] - 2023-09-25
### Routine

- Upgrade Go to 1.20 ([#10](https://github.com/epam/edp-sonar-operator/issues/10))


<a name="v3.1.0"></a>
## [v3.1.0] - 2023-09-08
### Features

- Add groupsPermissions property to SonarPermissionTemplate ([#3](https://github.com/epam/edp-sonar-operator/issues/3))

### Routine

- Publish operator on OperatorHub ([#6](https://github.com/epam/edp-sonar-operator/issues/6))
- Update current development version ([#6](https://github.com/epam/edp-sonar-operator/issues/6))


<a name="v3.0.0"></a>
## [v3.0.0] - 2023-09-05
### Features

- Add e2e tests ([#3](https://github.com/epam/edp-sonar-operator/issues/3))
- Add operator deployment configs ([#3](https://github.com/epam/edp-sonar-operator/issues/3))
- Add SonarPermissionTemplate custom resource ([#3](https://github.com/epam/edp-sonar-operator/issues/3))
- Add SonarGroup custom resource ([#3](https://github.com/epam/edp-sonar-operator/issues/3))
- Add SonarQualityProfile custom resource ([#3](https://github.com/epam/edp-sonar-operator/issues/3))
- Add SonarQualityGate custom resource ([#3](https://github.com/epam/edp-sonar-operator/issues/3))

### Routine

- Update current development version ([#5](https://github.com/epam/edp-sonar-operator/issues/5))


<a name="v2.14.1"></a>
## [v2.14.1] - 2023-08-17

[Unreleased]: https://github.com/epam/edp-sonar-operator/compare/v3.5.0...HEAD
[v3.5.0]: https://github.com/epam/edp-sonar-operator/compare/v3.4.0...v3.5.0
[v3.4.0]: https://github.com/epam/edp-sonar-operator/compare/v3.3.0...v3.4.0
[v3.3.0]: https://github.com/epam/edp-sonar-operator/compare/v3.2.0...v3.3.0
[v3.2.0]: https://github.com/epam/edp-sonar-operator/compare/v3.1.1...v3.2.0
[v3.1.1]: https://github.com/epam/edp-sonar-operator/compare/v3.1.0...v3.1.1
[v3.1.0]: https://github.com/epam/edp-sonar-operator/compare/v3.0.0...v3.1.0
[v3.0.0]: https://github.com/epam/edp-sonar-operator/compare/v2.14.1...v3.0.0
[v2.14.1]: https://github.com/epam/edp-sonar-operator/compare/v2.14.0...v2.14.1
