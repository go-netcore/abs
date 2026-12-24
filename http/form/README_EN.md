# Form Data Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`form` defines contracts for query strings, URL-encoded forms, and multipart forms and provides the default `Values`, `FileValues`, and `File` implementations.

## Contents

- `IFormValues` reads query and form fields and supports counts, lookup, encoding, and repeated parsing.
- `IFormFileValues` and `IFormFile` read uploaded files, names, headers, and contents.
- `Values` merges query values with the form body and makes parsing idempotent.
- `FileValues` and `File` are the default file collection and file object; an already opened handle is reused for the same upload part.
- `ErrBodyTooLarge` reports a body that exceeds the parsing limit.

Callers should verify that the request has a form content type. Implementations must honor the contract's body limits and stream-consumption rules.

`GetFile` and `GetFiles` reuse an opened handle until it is closed. Calling `IFormFile.File().Close()` closes the handle and removes it from the cache. Call `IFormFileValues.RemoveAll()` when request processing finishes to close all opened handles and remove temporary files; it is idempotent, and later lookups return an error.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/form)
