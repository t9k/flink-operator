# Flink Operator API

This repository provides the **API definitions** of Flink Operator, extracted and published as a standalone Go module.
It is intended for projects that need to **import the Operator’s CRD types** without pulling in the entire controller codebase or dealing with dependency conflicts.

## Motivation

In many cases, importing an Operator project directly introduces **Go module conflicts** due to mismatched dependencies (e.g., `controller-runtime`, `k8s.io/*`, or other libraries).
To simplify integration, this repository:

* Contains **only the API types** (CRDs and related Go structs).
* Uses an **upgraded and cleaned Go module version** to avoid dependency clashes.
* Is versioned independently from the original Operator project.

## Usage

To use these API definitions in your project:

```go
import (
    operatorv1 "github.com/t9k/flink-operator/apis/flinkcluster/v1beta1"
)
```

Make sure your `go.mod` includes:

```go
require (
    github.com/t9k/flink-operator v0.5.5
)
```

## Versioning Policy

* This repository follows **semantic versioning** (`v0.5.5`).
* API compatibility is preserved across minor and patch versions.
* If the upstream Operator introduces breaking API changes, a **major version bump** will be made here.

## Upstream Source

These APIs are originally copied from:
[github.com/spotify/flink-on-k8s-operator](https://github.com/spotify/flink-on-k8s-operator)
