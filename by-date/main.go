package main

import (
	"flag"          // 命令行参数解析
	"fmt"           // 格式化输出
	"os"            // 文件系统操作
	"path/filepath" // 路径处理（跨平台）
	"sort"          // 月份排序
)

// movePlan 记录一个待执行的文件移动计划
type movePlan struct {
	Src  string // 源文件完整路径
	Dest string // 目标文件完整路径
	Cat  string // 目标子目录名：这里放的是月份，如 "2026-12"
}

// monthOf 取文件的修改月份，返回 "2026-12" 这样的字符串
func monthOf(entry os.DirEntry) (string, error) {
	info, err := entry.Info() // Info() 也是双返回值：文件信息 + 错误
	if err != nil {
		return "", err // 读不到时间就把错误交回去
	}
	return info.ModTime().Format("2006-01"), nil // Go 时间模板固定写 2006-01，不是 %Y-%m
}

// scan 扫描目录，按修改月份生成移动计划
func scan(dir string) ([]movePlan, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var plans []movePlan
	for _, entry := range entries {
		if entry.IsDir() { // 跳过已生成的月份文件夹，保证重复运行幂等
			continue
		}
		month, err := monthOf(entry) // 拿修改月份
		if err != nil {              // 单个文件读不到时间就跳过，不影响其余文件
			fmt.Fprintf(os.Stderr, "  [跳过] %s: %v\n", entry.Name(), err)
			continue
		}
		src := filepath.Join(dir, entry.Name())         // 源：dir/photo.png
		dest := filepath.Join(dir, month, entry.Name()) // 目标：dir/2026-12/photo.png
		plans = append(plans, movePlan{Src: src, Dest: dest, Cat: month})
	}
	return plans, nil
}

// execute 照单搬文件，返回（成功数，失败数）
func execute(plans []movePlan) (moved, failed int) {
	for _, p := range plans {
		if err := os.MkdirAll(filepath.Dir(p.Dest), 0755); err != nil { // 建月份目录，已存在也不报错
			fmt.Fprintf(os.Stderr, "  [失败] 建目录 %s: %v\n", filepath.Dir(p.Dest), err)
			failed++
			continue
		}
		if err := os.Rename(p.Src, p.Dest); err != nil { // 移动文件
			fmt.Fprintf(os.Stderr, "  [失败] 移动 %s: %v\n", filepath.Base(p.Src), err)
			failed++
			continue
		}
		moved++
	}
	return moved, failed
}

func main() {
	dir := flag.String("dir", ".", "要整理的目录路径")
	dryRun := flag.Bool("dry-run", false, "预览模式")
	flag.Parse()

	info, err := os.Stat(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法访问目录 %q: %v\n", *dir, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "错误：%q 不是目录\n", *dir)
		os.Exit(1)
	}

	plans, err := scan(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：扫描目录失败: %v\n", err)
		os.Exit(1)
	}
	if len(plans) == 0 {
		fmt.Println("没有需要整理的文件。")
		return
	}

	fmt.Printf("找到 %d 个文件待整理：\n", len(plans))
	counts := make(map[string]int)
	for _, p := range plans {
		counts[p.Cat]++
	}
	months := make([]string, 0, len(counts)) // 把 map 的 key 取出来准备排序
	for m := range counts {
		months = append(months, m)
	}
	sort.Strings(months) // "2026-10" < "2026-12"，字符串排序正好是时间顺序
	for _, m := range months {
		fmt.Printf("  %s: %d 个\n", m, counts[m])
	}

	if *dryRun {
		fmt.Println("\n[预览模式] 未实际移动文件。")
		fmt.Println("去掉 -dry-run 参数即可真正执行整理。")
		return
	}

	moved, failed := execute(plans)
	fmt.Printf("\n完成：成功 %d 个，失败 %d 个。\n", moved, failed)
}
