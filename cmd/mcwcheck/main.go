// mcwcheck 读一个 .mcworld 并打印方块统计，用于验证导出结果。
//
// 用法：mcwcheck <文件.mcworld> [抽样数]
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"nc/internal/mcworld"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: mcwcheck <文件.mcworld> [抽样数]")
		os.Exit(2)
	}
	path := os.Args[1]
	sample := 8
	if len(os.Args) >= 3 {
		if n, err := strconv.Atoi(os.Args[2]); err == nil && n > 0 {
			sample = n
		}
	}
	blocks, skipped, err := mcworld.Read(path, mcworld.Block{}, mcworld.ReadOptions{})
	if err != nil {
		fmt.Println("读取失败:", err)
		os.Exit(1)
	}
	nameCount := map[string]int{}
	minX, minY, minZ := 1<<31-1, 1<<31-1, 1<<31-1
	maxX, maxY, maxZ := -1<<31, -1<<31, -1<<31
	for _, b := range blocks {
		nameCount[b.Name]++
		if b.X < minX {
			minX = b.X
		}
		if b.Y < minY {
			minY = b.Y
		}
		if b.Z < minZ {
			minZ = b.Z
		}
		if b.X > maxX {
			maxX = b.X
		}
		if b.Y > maxY {
			maxY = b.Y
		}
		if b.Z > maxZ {
			maxZ = b.Z
		}
	}
	fmt.Printf("方块总数 %d（跳过 %d）\n", len(blocks), skipped)
	fmt.Printf("包围盒 (%d,%d,%d) ~ (%d,%d,%d)\n", minX, minY, minZ, maxX, maxY, maxZ)
	type kv struct {
		k string
		v int
	}
	var list []kv
	for k, v := range nameCount {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
	fmt.Println("方块种类:")
	for i, e := range list {
		if i >= sample {
			fmt.Printf("  ... 共 %d 种\n", len(list))
			break
		}
		fmt.Printf("  %-32s %d\n", e.k, e.v)
	}
	fmt.Println("抽样坐标:")
	for i, b := range blocks {
		if i >= sample {
			break
		}
		fmt.Printf("  (%d,%d,%d) %s %s\n", b.X, b.Y, b.Z, b.Name, b.States)
	}
}
