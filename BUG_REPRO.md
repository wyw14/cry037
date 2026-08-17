# Bug 复现

同键同摘要的验收重试再次调用仓储写入。

```bash
go test ./internal/application -run '^TestConfirmRetryDoesNotWriteBatchAgainRegression$' -count=20
```

稳定失败为 `idempotent retry inserted batch 2 times`。
