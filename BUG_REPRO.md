# Bug 复现

关键安全检查失败没有阻断 available 状态转换。

```bash
go test ./internal/application -run '^TestAvailableRejectsSingleFailedCriticalCheckRegression$' -count=1
```

失败为 `available accepted failed critical check: <nil>`。
