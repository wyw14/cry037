# Bug 复现

重新指派设备会清空既有维护起点。

```bash
go test ./internal/domain -run '^TestReassignmentKeepsMaintenanceAnchorRegression$' -count=1
```

失败信息显示 `maintenance anchor reset to 0001-01-01...`。
