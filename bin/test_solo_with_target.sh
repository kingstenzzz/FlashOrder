#!/bin/bash

echo "=== 使用 solo_deploy.sh 測試三種排序算法 ==="
echo "支持設置目標吞吐量"
echo ""

/Users/kingsten/GolandProjects/bamboo-fairness/bin
# 檢查命令行參數
if [ $# -eq 1 ]; then
    TARGET=$1
    echo "目標吞吐量: $TARGET OPS"
else
    TARGET=0  # 0表示無限制
    echo "無吞吐量限制 (使用系統最大吞吐量)"
fi

# 設置8節點配置
echo "設置8節點配置..."
./makeIp_local.sh 4

ALGORITHMS=( "hypergraph")
THREAD_COUNT=4  # 使用4線程以更好地達到目標吞吐量

for ALG in "${ALGORITHMS[@]}"; do
    echo "=== Testing $ALG ==="
    
    # 修改配置
    echo "修改配置為算法: $ALG"
    sed -i "46s/\"algorithm\": \"[a-z]*\"/\"algorithm\": \"$ALG\"/" config.json
    
    # 停止舊服務
    ./stop.sh
    sleep 2
    
    # 啟動新服務
    rm -f server.pid
    ./solo_deploy.sh
    
    # 等 待启动
    sleep 5
    
    # 啓動服務器後檢查serverLog路徑的日誌是否正常
    echo "檢查serverLog日誌..."
    if ls serverLog/*.log 1> /dev/null 2>&1; then
        echo "日誌文件存在"
        # 顯示最後一個日誌文件的內容
        LATEST_LOG=$(ls -t serverLog/*.log | head -1)
        echo "最新日誌: $LATEST_LOG"
        echo "最後3行:"
        tail -3 "$LATEST_LOG"
    else
        echo "警告: 未找到日誌文件"
    fi
    
    # Load 測試 (通常不需要設置吞吐量限制)
    echo "--- Load Test ---"
    ../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT
    
    # Run 測試 (可選設置吞吐量)
    echo "--- Run Test ---"
    if [ "$TARGET" -gt 0 ]; then
        echo "使用目標吞吐量: $TARGET OPS"
        ../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT -p target=$TARGET
    else
        echo "無吞吐量限制"
        ../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT
    fi
    
    # 等待一下
    sleep 3
done

./stop.sh

echo "=== 測試完成 ==="