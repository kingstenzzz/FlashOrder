package main

import (
	"os"

	_ "github.com/gitferry/bamboo/db"
	"github.com/pingcap/go-ycsb/pkg/client"
	"github.com/pingcap/go-ycsb/pkg/measurement"
	"github.com/pingcap/go-ycsb/pkg/prop"
	"github.com/pingcap/go-ycsb/pkg/workload"
)

func main() {
	if len(os.Args) < 2 {
		println("Usage: ycsb <load|run> -P <workload> -p bamboo.addrs=<addr>")
		os.Exit(1)
	}

	action := os.Args[1]
	props := prop.NewProperties()

	// 解析参数
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		if args[i] == "-P" && i+1 < len(args) {
			if err := props.Load(args[i+1]); err != nil {
				println("Failed to load workload file:", err.Error())
				os.Exit(1)
			}
			i++
		} else if args[i] == "-p" && i+1 < len(args) {
			// 解析 -p key=value
			kv := args[i+1]
			for j := 0; j < len(kv); j++ {
				if kv[j] == '=' {
					props.Set(kv[:j], kv[j+1:])
					break
				}
			}
			i++
		}
	}

	// 创建 workload
	w, err := workload.Create(props.GetString(prop.Workload, "core"), props)
	if err != nil {
		println("Failed to create workload:", err.Error())
		os.Exit(1)
	}

	// 创建 client
	c := client.NewClient(props, w)

	// 执行操作
	if action == "load" {
		if err := c.DoLoad(props.GetInt(prop.ThreadCount, 1), props.GetInt(prop.Target, 0)); err != nil {
			println("Load failed:", err.Error())
			os.Exit(1)
		}
	} else if action == "run" {
		if err := c.DoTransaction(props.GetInt(prop.ThreadCount, 1), props.GetInt(prop.Target, 0)); err != nil {
			println("Run failed:", err.Error())
			os.Exit(1)
		}
	} else {
		println("Unknown action:", action)
		os.Exit(1)
	}

	// 输出结果
	measurement.GetMeasure().Summary()
}
