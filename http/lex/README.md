# HTTP Token 校验

<div align="left">

中文 | [English](README_EN.md)

</div>

`lex` 提供 HTTP Token 和 Host Token 的字符校验表与辅助函数，用于 Header 名称、Cookie 名称及类似语法元素的合法性检查。

## 核心内容

- `Tokens` / `IsToken` / `IsTokenRune`：判断字符串或 rune 是否符合 HTTP Token 规则。
- `HostTokens` / `IsHostToken`：判断 Host 相关字符是否合法。

这些函数只做语法校验，不负责规范化或安全策略判断。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/lex)
