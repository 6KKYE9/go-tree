// go-tree：打印目录树（标准库实现）。
// 用法：go run . [目录] [-max N] [-ignore name1,name2]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := "."
	flag.StringVar(&root, "dir", ".", "要打印的目录")
	maxDepth := flag.Int("max", 0, "最大深度（0=不限制）")
	ignore := flag.String("ignore", "", "逗号分隔的忽略名称（目录或文件）")
	flag.Parse()
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	ignores := make(map[string]bool)
	for _, s := range strings.Split(*ignore, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			ignores[s] = true
		}
	}

	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "无法访问:", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "不是目录:", root)
		os.Exit(1)
	}

	fmt.Println(root)
	out := make([]string, 0)
	walkTree(root, 0, ignores, *maxDepth, &out)
	for _, line := range out {
		fmt.Println(line)
	}
}

// walkTree 递归收集目录树中的条目名称（忽略 ignores 中的名称），写入 out。
// maxDepth>0 时限制最大深度；目录在前、文件在后，按名称排序。
func walkTree(path string, depth int, ignores map[string]bool, maxDepth int, out *[]string) {
	if maxDepth > 0 && depth >= maxDepth {
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}
	dirs, files := make([]string, 0), make([]string, 0)
	for _, e := range entries {
		if ignores[e.Name()] {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		} else {
			files = append(files, e.Name())
		}
	}
	all := append(dirs, files...)
	for i, name := range all {
		last := i == len(all)-1
		branch := "├── "
		if last {
			branch = "└── "
		}
		*out = append(*out, branch+name)
		if i < len(dirs) {
			walkTree(filepath.Join(path, name), depth+1, ignores, maxDepth, out)
		}
	}
}
