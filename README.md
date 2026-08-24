# go-assert
[![Build Status](https://github.com/robtimus/go-assert/actions/workflows/build.yml/badge.svg)](https://github.com/robtimus/go-assert/actions/workflows/build.yml)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=robtimus%3Ago-assert&metric=alert_status)](https://sonarcloud.io/summary/overall?id=robtimus%3Ago-assert)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=robtimus%3Ago-assert&metric=coverage)](https://sonarcloud.io/summary/overall?id=robtimus%3Ago-assert)

Simple assertions for Go testing.

This project is a simple alternative to [testify](https://github.com/stretchr/testify). Unlike testify, this project should not be added as dependency to your project. That either means that testify is transitively added to projects that use your project, or you need a separate test project. The latter means that coverage reports 
Instead, file [`assert.go`](https://github.com/robtimus/go-assert/blob/master/assert.go) should be copied to your repository in an `internal/assert` folder. It can then be imported using `<base-package>/internal/assert`, and assertions can be called as `assert.Equals`, etc.
