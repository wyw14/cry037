# Bug 复现

场地待处理队列错误包含 restricted 设备。

```bash
go test ./internal/domain -run '^TestPendingQueueExcludesRestrictedEquipmentRegression$' -count=20
```

稳定失败并显示 `pending queue polluted: [limited pending retest]`。
