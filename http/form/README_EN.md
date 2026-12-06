# Form Data Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`form` defines contracts for query strings, URL-encoded forms, and multipart forms and provides the default `Values`, `FileValues`, and `File` implementations.

## Contents

- `IFormValues` reads query and form fields and supports counts, lookup, encoding, and repeated parsing.
- `IFormFileValues` and `IFormFile` read uploaded files, names, headers, and contents.
- `Values` merges query values with the form body and makes parsing idempotent.
- `FileValues` and `File` are the default file collection and file object.
- `ErrBodyTooLarge` reports a body that exceeds the parsing limit.

Callers should verify that the request has a form content type. Implementations must honor the contract's body limits and stream-consumption rules.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/form)
