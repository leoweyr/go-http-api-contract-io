# Changelog

All notable changes to this project will be documented in this file.

# [6.1.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v6.0.0...v6.1.0) (2026-12-22)
### Features

* **middleware:** add panic recoverer ([a1336db](https://github.com/leoweyr/go-http-api-contract-io/commit/a1336dbe981aa1a10c059393c1777993707a783d)) [@leoweyr](https://github.com/leoweyr)



# [6.0.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v5.0.0...v6.0.0) (2026-12-22)
### Refactor

* [**breaking**] reorganize library into client, server and validator top-level packages ([e6bd0da](https://github.com/leoweyr/go-http-api-contract-io/commit/e6bd0da678e6cb83bc1efb848693b328c15825f1)) [@leoweyr](https://github.com/leoweyr)



# [5.0.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v4.1.0...v5.0.0) (2026-10-14)
### Features

* [**breaking**] add built-in regexp and UTF-8 validation rules to the shared engine ([a4eaf1f](https://github.com/leoweyr/go-http-api-contract-io/commit/a4eaf1fed92f2ce955451113ac33450d183d8026)) [@leoweyr](https://github.com/leoweyr)



# [4.1.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v4.0.0...v4.1.0) (2026-10-14)
### Features

* add composable middleware chains for HTTP servers ([3ad33a6](https://github.com/leoweyr/go-http-api-contract-io/commit/3ad33a616a997476a46885a6579a15b83798c79c)) [@leoweyr](https://github.com/leoweyr)



# [4.0.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v3.3.0...v4.0.0) (2026-08-28)
### Features

* [**breaking**] allow error responses to carry arbitrary details ([675a7a6](https://github.com/leoweyr/go-http-api-contract-io/commit/675a7a6c8ec377c8156d5f50c5f53fcea29f18e1)) [@leoweyr](https://github.com/leoweyr)



# [3.3.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v3.2.0...v3.3.0) (2026-08-17)
### Features

* support http client ([8ecc51f](https://github.com/leoweyr/go-http-api-contract-io/commit/8ecc51fb7842e088f91834cbaa62844e09ab61b1)) [@leoweyr](https://github.com/leoweyr)


### DevOps

* upgrade release automation to leoweyr/github-release-workflow v2.1.0 ([5d470c3](https://github.com/leoweyr/go-http-api-contract-io/commit/5d470c34b76c6d3699e9d6833010b3b4a69091e6)) [@leoweyr](https://github.com/leoweyr)
* correct release workflow version references ([f8f1421](https://github.com/leoweyr/go-http-api-contract-io/commit/f8f14215c4ac41ecb640cd49ae66018db795b18a)) [@leoweyr](https://github.com/leoweyr)


### Documentation

* add go module badge ([8b186a2](https://github.com/leoweyr/go-http-api-contract-io/commit/8b186a23e8fe2f702416fbd8b6dd37f8f5c322ef)) [@leoweyr](https://github.com/leoweyr)



# [3.2.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v3.1.0...v3.2.0) (2026-06-13)
### Features

* add method to emit headers from a DTO ([87865c1](https://github.com/leoweyr/go-http-api-contract-io/commit/87865c1d665a9ef536dcf21f74be79fb10ecb896)) [@leoweyr](https://github.com/leoweyr)



# [3.1.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v3.0.0...v3.1.0) (2026-06-13)
### Features

* add header binding and 400-mapped header validation error ([9dffca8](https://github.com/leoweyr/go-http-api-contract-io/commit/9dffca8d46197d9e47d8508bc008274ce90ba38c)) [@leoweyr](https://github.com/leoweyr)



# [3.0.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v2.1.0...v3.0.0) (2026-06-08)
### Features

* [**breaking**] introduce respondable error contract ([563ad72](https://github.com/leoweyr/go-http-api-contract-io/commit/563ad72424dbedc02c7ef214b2702a803b9eda62)) [@leoweyr](https://github.com/leoweyr)



# [2.1.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v2.0.1...v2.1.0) (2026-05-11)
### Features

* allow generating generic error responses ([3825a44](https://github.com/leoweyr/go-http-api-contract-io/commit/3825a4409c3614a1759cc47b7113e0c0d8c88297)) [@leoweyr](https://github.com/leoweyr)



# [2.0.1](https://github.com/leoweyr/go-http-api-contract-io/compare/v2.0.0...v2.0.1) (2026-05-10)
### DevOps

* align module path with semantic version v2 ([f52ee16](https://github.com/leoweyr/go-http-api-contract-io/commit/f52ee16a8f1ddafe72733f42aeb62a4895ed0b06)) [@leoweyr](https://github.com/leoweyr)



# [2.0.0](https://github.com/leoweyr/go-http-api-contract-io/compare/v1.0.0...v2.0.0) (2026-05-10)
### Features

* add request reader and response writer ([8192e53](https://github.com/leoweyr/go-http-api-contract-io/commit/8192e53c3ff75685a0c276b71cdc05b7e1a99421)) [@leoweyr](https://github.com/leoweyr)


### Documentation

* add standardized error response schema ([9dcbc82](https://github.com/leoweyr/go-http-api-contract-io/commit/9dcbc8284c39537bb620a9d8ee984cb50d49ec32)) [@leoweyr](https://github.com/leoweyr)
* update project name and description ([4c2890b](https://github.com/leoweyr/go-http-api-contract-io/commit/4c2890b3c028b193765bf8e070429498062bd0c0)) [@leoweyr](https://github.com/leoweyr)


### Miscellaneous Tasks

* rename project to Go HTTP API Contract IO ([7b8831f](https://github.com/leoweyr/go-http-api-contract-io/commit/7b8831fb70cff2ba5951d23d53097d8a605b70a0)) [@leoweyr](https://github.com/leoweyr)



# [1.0.0] (2026-04-25)
### Features

* bootstrap standalone package from PostgreSQL outbox relay ([201dccc](https://github.com/leoweyr/go-http-request-validation-error-response/commit/201dcccacb701a4af406f5844143395fc96f01a4)) [@leoweyr](https://github.com/leoweyr)



<!-- Generated by git-cliff. -->
