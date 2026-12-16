


// 项目1：小程序资源整理助手
// 功能：扫描目录，按文件类型分类到子文件夹，支持 --dry-run 预览模式
// 练习点：flag 参数解析、filepath 操作、错误处理、结构体设计

package main

import (
	"flag"      // 命令行参数解析
	"fmt"       // 格式化输出
	"os"        // 文件系统操作
	"path/filepath" // 路径处理（跨平台）
	"strings"   // 字符串处理
)

// Category 定义一个文件分类规则
type Category struct {
	Name       string   // 分类名，如"图片"
	Extensions []string // 该分类包含的扩展名列表
}

// categories 分类规则表
// 按此顺序匹配，都不匹配则归入"其他"
var categories = []Category{
	{"图片", []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg", ".ico", ".heic"}},
	{"配置", []string{".json", ".yaml", ".yml", ".toml", ".ini", ".conf", ".env", ".xml", ".properties"}},
	{"代码", []string{".go", ".js", ".ts", ".py", ".java", ".c", ".cpp", ".h", ".html", ".css",
		".vue", ".jsx", ".tsx", ".sh", ".sql", ".wxml", ".wxss"}},
	{"文档", []string{".md", ".txt", ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx"}},
	{"压缩包", []string{".zip", ".tar", ".gz", ".rar", ".7z"}},
}

// categoryOf 根据文件扩展名返回分类名
func categoryOf(ext string) string {
	ext = strings.ToLower(ext) // 统一转小写，兼容 .JPG 这种大写扩展名
	for _, c := range categories {
		for _, e := range c.Extensions {
			if e == ext {
				return c.Name
			}
		}
	}
	return "其他"
}

// movePlan 记录一个待执行的文件移动计划
type movePlan struct {
	Src  string // 源文件完整路径
	Dest string // 目标文件完整路径
	Cat  string // 分类名
}

// scan 扫描目录（仅顶层文件），生成移动计划
// 注意：跳过子目录，避免把已分类的文件夹也搬走
func scan(dir string) ([]movePlan, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var plans []movePlan
	for _, entry := range entries {
		if entry.IsDir() {
			continue // 跳过子目录
		}
		ext := filepath.Ext(entry.Name()) // 取扩展名，如 ".png"
		cat := categoryOf(ext)
		src := filepath.Join(dir, entry.Name())
		dest := filepath.Join(dir, cat, entry.Name()) // 目标：dir/分类/文件名
		plans = append(plans, movePlan{Src: src, Dest: dest, Cat: cat})
	}
	return plans, nil
}

// execute 执行移动计划，返回（成功数，失败数）
func execute(plans []movePlan) (moved, failed int) {
	for _, p := range plans {
		// 确保分类目录存在，MkdirAll 会自动创建多级目录
		if err := os.MkdirAll(filepath.Dir(p.Dest), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "  [失败] 创建目录 %s: %v\n", filepath.Dir(p.Dest), err)
			failed++
			continue
		}
		// 移动文件（同一磁盘下是原子重命名，很快）
		if err := os.Rename(p.Src, p.Dest); err != nil {
			fmt.Fprintf(os.Stderr, "  [失败] 移动 %s: %v\n", filepath.Base(p.Src), err)
			failed++
			continue
		}
		moved++
	}
	return moved, failed
}

func main() {
	// 1. 解析命令行参数
	dir := flag.String("dir", ".", "要整理的目录路径（默认当前目录）")
	dryRun := flag.Bool("dry-run", false, "预览模式：只显示计划，不实际移动文件")
	flag.Parse()

	// 2. 校验目录
	info, err := os.Stat(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法访问目录 %q: %v\n", *dir, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "错误：%q 不是目录\n", *dir)
		os.Exit(1)
	}

	// 3. 生成移动计划
	plans, err := scan(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：扫描目录失败: %v\n", err)
		os.Exit(1)
	}
	if len(plans) == 0 {
		fmt.Println("没有需要整理的文件。")
		return
	}

	// 4. 打印计划（按分类统计）
	fmt.Printf("找到 %d 个文件待整理：\n", len(plans))
	counts := make(map[string]int)
	for _, p := range plans {
		counts[p.Cat]++
	}
	for _, c := range categories {
		if n := counts[c.Name]; n > 0 {
			fmt.Printf("  %s: %d 个\n", c.Name, n)
		}
	}
	if n := counts["其他"]; n > 0 {
		fmt.Printf("  其他: %d 个\n", n)
	}

	// 5. 预览 or 执行
	if *dryRun {
		fmt.Println("\n[预览模式] 未实际移动文件。")
		fmt.Println("去掉 -dry-run 参数即可真正执行整理。")
		return
	}

	moved, failed := execute(plans)
	fmt.Printf("\n完成：成功 %d 个，失败 %d 个。\n", moved, failed)
}
