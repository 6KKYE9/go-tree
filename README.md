# go-tree

别为了看个文件大小、生成个 uuid 去下 App，一条命令的事。

打印目录树，目录排在文件前面，各自按名称排序，目录可以展开。

```powershell
go run . .
go run . C:\Users\ASUS\Projects -max 2
go run . . -ignore node_modules,.git,dist
```

参数：

- 位置参数或 `-dir` 要打印的目录（默认当前目录）
- `-max` 最大展开深度（0 表示不限制）
- `-ignore` 逗号分隔的忽略名称，如 `node_modules,.git`
