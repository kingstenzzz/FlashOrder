#!/bin/bash

echo "=== Bamboo Benchmark with High Load & CSV Output ==="
echo ""

# 设置路径
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 检查命令行参数
if [ $# -ge 1 ]; then
    TARGET=$1
    echo "目标吞吐量: $TARGET OPS"
else
    TARGET=0
    echo "无吞吐量限制 (使用系统最大吞吐量)"
fi

# 可配置参数
NODE_COUNT=4
THREAD_COUNT=8
TEST_DURATION=60
ALGORITHM="hypergraph"
OPERATION_COUNT=100000
RECORD_COUNT=100000

# CSV 输出文件
CSV_FILE="$SCRIPT_DIR/result/benchmark_$(date +%Y%m%d_%H%M%S).csv"
mkdir -p "$SCRIPT_DIR/result"

# CSV 表头
echo "timestamp,algorithm,thread_count,target_ops,operation,count,ops,avg_latency_us,min_latency_us,max_latency_us,p50_latency_us,p90_latency_us,p95_latency_us,p99_latency_us,p999_latency_us,error_count,error_ops" > "$CSV_FILE"

# 设置节点配置
echo "设置 $NODE_COUNT 节点配置..."
if [ "$NODE_COUNT" -eq 4 ]; then
    echo -e "127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1" > ips.txt
else
    echo -e "127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1\n127.0.0.1" > ips.txt
fi

# 修改配置
echo "配置算法: $ALGORITHM"
sed -i "s/\"algorithm\": \"[^\"]*\"/\"algorithm\": \"$ALGORITHM\"/" config.json
sed -i "s/\"T\": [0-9]*/\"T\": $TEST_DURATION/" config.json

# 停止旧服务
echo "停止旧服务..."
./stop.sh 2>/dev/null
sleep 2

# 启动新服务
echo "启动服务..."
rm -f server.pid
./solo_deploy.sh
sleep 5

# 检查服务状态
echo "检查服务状态..."
if ! pgrep -f "server.*-id" > /dev/null; then
    echo "错误: 服务启动失败"
    exit 1
fi

# 清理旧数据
echo "清理旧数据..."
rm -f "$SCRIPT_DIR/clientLog/"*.log 2>/dev/null

# Load 阶段
echo "--- Load Phase ---"
YCSB_LOAD_CMD="../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT -p recordcount=$RECORD_COUNT -p operationcount=$OPERATION_COUNT"

if [ "$TARGET" -gt 0 ]; then
    YCSB_RUN_CMD="../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT -p recordcount=$RECORD_COUNT -p operationcount=$OPERATION_COUNT -p target=$TARGET"
else
    YCSB_RUN_CMD="../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT -p recordcount=$RECORD_COUNT -p operationcount=$OPERATION_COUNT"
fi

# 执行 Load
$YCSB_LOAD_CMD > /dev/null 2>&1

# Run 阶段并捕获输出
echo "--- Run Phase (Target: $TARGET OPS, Threads: $THREAD_COUNT) ---"
YCSB_OUTPUT=$($YCSB_RUN_CMD 2>&1)

# 解析 YCSB 输出并转换为 CSV
parse_ycsb_output() {
    local output="$1"
    local operation="$2"
    local timestamp=$(date +%s)

    # 提取关键指标
    local count=$(echo "$output" | grep "^${operation}" | grep -oP 'Count: \K[0-9]+' | tail -1)
    local ops=$(echo "$output" | grep "^${operation}" | grep -oP 'OPS: \K[0-9.]+' | tail -1)
    local avg=$(echo "$output" | grep "^${operation}" | grep -oP 'Avg\(us\): \K[0-9]+' | tail -1)
    local min=$(echo "$output" | grep "^${operation}" | grep -oP 'Min\(us\): \K[0-9]+' | tail -1)
    local max=$(echo "$output" | grep "^${operation}" | grep -oP 'Max\(us\): \K[0-9]+' | tail -1)
    local p50=$(echo "$output" | grep "^${operation}" | grep -oP '50th\(us\): \K[0-9]+' | tail -1)
    local p90=$(echo "$output" | grep "^${operation}" | grep -oP '90th\(us\): \K[0-9]+' | tail -1)
    local p95=$(echo "$output" | grep "^${operation}" | grep -oP '95th\(us\): \K[0-9]+' | tail -1)
    local p99=$(echo "$output" | grep "^${operation}" | grep -oP '99th\(us\): \K[0-9]+' | tail -1)
    local p999=$(echo "$output" | grep "^${operation}" | grep -oP '99.9th\(us\): \K[0-9]+' | tail -1)
    local error_count=$(echo "$output" | grep "^${operation}_ERROR" | grep -oP 'Count: \K[0-9]+' | tail -1)
    local error_ops=$(echo "$output" | grep "^${operation}_ERROR" | grep -oP 'OPS: \K[0-9.]+' | tail -1)

    # 默认值
    count=${count:-0}
    ops=${ops:-0}
    avg=${avg:-0}
    min=${min:-0}
    max=${max:-0}
    p50=${p50:-0}
    p90=${p90:-0}
    p95=${p95:-0}
    p99=${p99:-0}
    p999=${p999:-0}
    error_count=${error_count:-0}
    error_ops=${error_ops:-0}

    echo "$timestamp,$ALGORITHM,$THREAD_COUNT,$TARGET,$operation,$count,$ops,$avg,$min,$max,$p50,$p90,$p95,$p99,$p999,$error_count,$error_ops"
}

# 解析并保存 READ 结果
READ_LINE=$(parse_ycsb_output "$YCSB_OUTPUT" "READ")
echo "$READ_LINE" >> "$CSV_FILE"

# 解析并保存 UPDATE 结果
UPDATE_LINE=$(parse_ycsb_output "$YCSB_OUTPUT" "UPDATE")
echo "$UPDATE_LINE" >> "$CSV_FILE"

# 解析并保存 TOTAL 结果
TOTAL_LINE=$(parse_ycsb_output "$YCSB_OUTPUT" "TOTAL")
echo "$TOTAL_LINE" >> "$CSV_FILE"

# 停止服务
echo "停止服务..."
./stop.sh 2>/dev/null
sleep 2

# 输出结果
echo ""
echo "=== 测试完成 ==="
echo "CSV 文件: $CSV_FILE"
echo ""
echo "CSV 内容:"
cat "$CSV_FILE"

echo ""
echo "关键指标摘要:"
echo "  READ  - OPS: $(echo $READ_LINE | cut -d',' -f8), 延迟: $(echo $READ_LINE | cut -d',' -f8)us (avg)"
echo "  UPDATE - OPS: $(echo $UPDATE_LINE | cut -d',' -f8), 延迟: $(echo $UPDATE_LINE | cut -d',' -f8)us (avg)"
