# jsonptr

RFC 6901 只读 JSON Pointer。支持对象键、数组下标，以及 `~1` / `~0` 转义。

```go
raw, err := jsonptr.Get([]byte(`{"a":[{"b":1}]}`), "/a/0/b")
```

演示命令：

```bash
echo '{"a":[{"b":1}]}' | go run ./cmd/jsonptr /a/0/b
```
