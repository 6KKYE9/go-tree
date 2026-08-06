# go-tree

打印目录树，标准库实现，零依赖。目录在前、文件在后，按名称排序，目录可展开。

```powershell
go run . .
go run . C:\Users\ASUS\Projects -max 2
go run . . -ignore node_modules,.git,dist
```

参数：

- 位置参数或 `-dir` 要打印的目录（默认当前目录）
- `-max` 最大展开深度（0=不限制）
- `-ignore` 逗号分隔的忽略名称（如 `node_modules,.git`）

```powershell
go build ./...
```
