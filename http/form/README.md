# 表单数据抽象与默认实现

<div align="left">

中文 | [English](README_EN.md)

</div>

`form` 定义查询字符串、URL 编码表单和 multipart 表单的读取契约，并提供默认 `Values`、`FileValues` 和 `File` 实现。

## 核心内容

- `IFormValues`：读取查询参数和表单字段，支持计数、查询、编码和重复解析。
- `IFormFileValues` / `IFormFile`：读取上传文件、文件名、Header 和内容。
- `Values`：合并查询字符串与表单 body，解析过程幂等。
- `FileValues` / `File`：默认文件集合与文件对象。
- `ErrBodyTooLarge`：请求体超过解析限制时返回的错误。

调用方应在读取表单前确认请求具有表单内容类型；具体 body 限制和流消费策略由实现遵循契约处理。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/form)
