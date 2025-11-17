package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"github.com/openGemini/openGemini/lib/util/lifted/vm/mergeset"
	"golang.org/x/text/encoding/charmap"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: version-tools <command> [options]")
		os.Exit(1)
	}
	flag.Set("loggerLevel", "ERROR")
	flag.Parse()
	command := os.Args[1]
	args := os.Args[2:]
	switch command {
	case "read":
		flagSet := flag.NewFlagSet("read", flag.ExitOnError)
		path := flagSet.String("path", "", "要读取版本的mergeset路径(必填参数)")
		err := flagSet.Parse(args)
		if err != nil {
			fmt.Printf("解析参数失败: %v\n", err)
			os.Exit(1)
		}
		// 手动检查 path 是否为空
		if *path == "" {
			fmt.Fprintln(os.Stderr, "错误: --path 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}
		readVersion(*path)
	case "replace":
		flagSet := flag.NewFlagSet("replace", flag.ExitOnError)
		src := flagSet.String("src", "", "要替换版本的mergeset路径(必填参数)")
		target := flagSet.String("target", "", "替换版本后的mergeset保存路径(必填参数)")
		old := flagSet.String("old", "", "src的mergeset现在的version(必填参数)")
		new := flagSet.String("new", "", "要替换为的version(必填参数)")
		err := flagSet.Parse(args)
		if err != nil {
			fmt.Printf("解析参数失败: %v\n", err)
			os.Exit(1)
		}

		// 手动检查 src 是否为空
		if *src == "" {
			fmt.Fprintln(os.Stderr, "错误: --src 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 target 是否为空
		if *target == "" {
			fmt.Fprintln(os.Stderr, "错误: --target 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 old 是否为空
		if *old == "" {
			fmt.Fprintln(os.Stderr, "错误: --old 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 new 是否为空
		if *new == "" {
			fmt.Fprintln(os.Stderr, "错误: --new 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}
		replaceVersion(*src, *target, *old, *new)
	case "replaceBefore":
		flagSet := flag.NewFlagSet("replace", flag.ExitOnError)
		src := flagSet.String("src", "", "要替换版本的index目录(必填参数)")
		target := flagSet.String("target", "", "替换版本后的index目录(必填参数)")
		old := flagSet.String("old", "", "src的mergeset现在的version(必填参数)")
		new := flagSet.String("new", "", "要替换为的version(必填参数)")
		before := flagSet.Int64("before", 0, "要替换的分片的截至时间(必填参数)")
		err := flagSet.Parse(args)
		if err != nil {
			fmt.Printf("解析参数失败: %v\n", err)
			os.Exit(1)
		}

		// 手动检查 src 是否为空
		if *src == "" {
			fmt.Fprintln(os.Stderr, "错误: --src 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 target 是否为空
		if *target == "" {
			fmt.Fprintln(os.Stderr, "错误: --target 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 old 是否为空
		if *old == "" {
			fmt.Fprintln(os.Stderr, "错误: --old 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 new 是否为空
		if *new == "" {
			fmt.Fprintln(os.Stderr, "错误: --new 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}

		// 手动检查 before 是否为空
		if *before == 0 {
			fmt.Fprintln(os.Stderr, "错误: --before 是必需参数")
			// 打印用法
			flagSet.Usage()
			os.Exit(1)
		}
		replaceVersionBefore(*src, *target, *old, *new, *before)
	}

}

// 读取index的版本信息
func readVersion(mergesetPath string) {
	lockPath := ""
	tb, err := mergeset.OpenTable(mergesetPath, nil, nil, &lockPath)
	if err != nil {
		log.Fatalf("cannot open table: %s", err)
	}
	defer tb.MustClose()

	var ts mergeset.TableSearch
	ts.Init(tb)
	ts.Seek([]byte(""))
	for {
		if !ts.NextItem() {
			break
		}
		decoder := charmap.ISO8859_1.NewDecoder()
		utf8Bytes, _ := decoder.Bytes(ts.Item)
		fmt.Println(string(utf8Bytes))
	}
}

// 替换index的版本信息（为了安全，并不会动原始mergeset，而是新生成mergeset）
func replaceVersion(src, target, old, new string) {
	lockPath := ""
	tb, err := mergeset.OpenTable(src, nil, nil, &lockPath)
	if err != nil {
		log.Fatalf("cannot open src table: %s", err)
	}
	defer tb.MustClose()
	targetTb, err := mergeset.OpenTable(target, nil, nil, &lockPath)
	if err != nil {
		log.Fatalf("cannot open target table: %s", err)
	}
	defer targetTb.MustClose()

	var ts mergeset.TableSearch
	ts.Init(tb)
	ts.Seek([]byte(""))
	for {
		if !ts.NextItem() {
			break
		}
		// 替换版本
		item := strings.ReplaceAll(*(*string)(unsafe.Pointer(&ts.Item)), old, new)
		// 将完成版本替换的item添加到新的index
		targetTb.AddItems([][]byte{[]byte(item)})
	}
	targetTb.DebugFlush()
}

// 替换index中早于指定时间的版本信息（为了安全，并不会动原始mergeset，而是新生成mergeset）
func replaceVersionBefore(src, target, old, new string, before int64) {
	lockPath := ""
	entries, err := os.ReadDir(src)
	if err != nil {
		log.Fatalf("读取src目录失败: %s", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			indexDirName := entry.Name()
			namePart := strings.Split(indexDirName, "_")
			if len(namePart) != 3 {
				continue
			}
			indexEndTimeStr := namePart[2]
			indexEndTime, err := strconv.ParseInt(indexEndTimeStr, 10, 64)
			if err != nil {
				fmt.Printf("解析index目录%s的截至时间失败: %s \n", indexDirName, err)
				continue
			}
			if indexEndTime > before {
				continue
			}
			srcIndexPath := filepath.Join(src, indexDirName, "mergeset")
			tb, err := mergeset.OpenTable(srcIndexPath, nil, nil, &lockPath)
			if err != nil {
				log.Fatalf("cannot open src table: %s", err)
			}
			defer tb.MustClose()
			targetIndexPath := filepath.Join(target, indexDirName, "mergeset")
			targetTb, err := mergeset.OpenTable(targetIndexPath, nil, nil, &lockPath)
			if err != nil {
				log.Fatalf("cannot open target table: %s", err)
			}
			defer targetTb.MustClose()

			var ts mergeset.TableSearch
			ts.Init(tb)
			ts.Seek([]byte(""))
			for {
				if !ts.NextItem() {
					break
				}
				// 替换版本
				item := strings.ReplaceAll(*(*string)(unsafe.Pointer(&ts.Item)), old, new)
				// 将完成版本替换的item添加到新的index
				targetTb.AddItems([][]byte{[]byte(item)})
			}
			targetTb.DebugFlush()
		}
	}
}
