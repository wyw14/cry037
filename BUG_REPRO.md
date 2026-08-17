# Bug 复现

规范化序列号没有移除内部空白，`CAM-001` 与 ` cam- 001 ` 被当成两台设备。执行：

```bash
go test ./internal/application -run '^TestConfirmRejectsCanonicalExistingSerialRegression$' -count=20
```

稳定报告 `n=1 issues=[] stored=2`。
