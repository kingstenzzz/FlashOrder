#!/bin/bash

# 公平排序算法性能对比实验脚本
# 测试不同节点数和算法的吞吐量和延迟
# tx_interval_ms 随 Throttle 自动计算: tx_interval_ms = 1000 / Throttle (整数，最小1)

# 节点数量配置
nodes=(8 )

# 排序算法配置
# Default:  默认排序 (无公平排序)
# Themis:   Themis 公平排序算法
# HyperG:   Hypergraph 超图排序算法
algorithms=( "HyperG" "Default" "Themis" )

# 延迟配置 (毫秒) - 应用于节点网络延迟
delays=(50)

# 客户端发送速率 (txs/s) - 固定值
THROTTLE=1000

# 排序模拟交易间隔 (ms) - 独立参数，控制冲突度
# 冲突度 = max_delay_ms / tx_interval_ms
# 推荐值：10-20ms，冲突度约 5-10
TX_INTERVAL=10

# 计算 tx_interval_ms (整数)
TX_INTERVAL_MS=$TX_INTERVAL

# 实验结果目录
RESULT_DIR="./result/$(date +%Y%m%d_%H%M%S)"
mkdir -p "$RESULT_DIR"

CONFIG_FILE="./config.json"

echo "=============================================="
echo "公平排序算法性能对比实验"
echo "=============================================="
echo "结果目录: $RESULT_DIR"
echo "节点数: ${nodes[@]}"
echo "算法: ${algorithms[@]}"
echo "网络延迟: ${delays[@]} ms"
echo "Throttle: ${THROTTLE} txs/s (固定)"
echo "tx_interval_ms: ${TX_INTERVAL_MS} ms"
echo "=============================================="

# 主实验循环
for n in "${nodes[@]}"; do
    for algorithm in "${algorithms[@]}"; do
        for delay in "${delays[@]}"; do
            echo ""
            echo ">>> 实验配置: 节点=$n, 算法=$algorithm, 网络延迟=${delay}ms, Throttle=${THROTTLE} txs/s"
            
            # 生成 IP 配置
            ./makeIp_local.sh "$n"
            
            # 更新配置文件
            if [ -f "$CONFIG_FILE" ]; then
                # 设置节点网络延迟
                jq --argjson d "$delay" '.delay = $d' "$CONFIG_FILE" > tmp.json && mv tmp.json "$CONFIG_FILE"
                
                # 设置交易排序延迟 (max_delay_ms) = 网络延迟
                jq --argjson d "$delay" '.fair_ordering.max_delay_ms = $d' "$CONFIG_FILE" > tmp.json && mv tmp.json "$CONFIG_FILE"
                
                # 设置交易间隔 (tx_interval_ms)
                jq --argjson ti "$TX_INTERVAL_MS" '.fair_ordering.tx_interval_ms = $ti' "$CONFIG_FILE" > tmp.json && mv tmp.json "$CONFIG_FILE"
                
                # 设置 Throttle
                jq --argjson t "$THROTTLE" '.benchmark.Throttle = $t' "$CONFIG_FILE" > tmp.json && mv tmp.json "$CONFIG_FILE"
                
                # 计算冲突度
                CONFLICT_RATIO=$((delay / TX_INTERVAL_MS))
                echo ">>> 配置已更新: network_delay=${delay}ms, max_delay_ms=${delay}ms, tx_interval_ms=${TX_INTERVAL_MS}ms, Throttle=${THROTTLE} txs/s"
                echo ">>> 冲突度: max_delay/tx_interval = ${delay}/${TX_INTERVAL_MS} = ${CONFLICT_RATIO}"
            fi
            
            # 运行基准测试
            ./solo-banchmark.sh "$algorithm" "$delay"
            
            # 保存结果 - solo-banchmark.sh 保存到 ./result/日期/ 目录
            BENCH_RESULT_DIR="./result/$(date +%m%d)"
            RESULT_FILE="${BENCH_RESULT_DIR}/${n}-${algorithm}-${delay}ms.txt"
            
            if [ -f "$RESULT_FILE" ]; then
                cp "$RESULT_FILE" "$RESULT_DIR/${n}nodes-${algorithm}-${delay}ms.txt"
                echo ">>> 结果已保存: $RESULT_DIR/${n}nodes-${algorithm}-${delay}ms.txt"
            else
                echo ">>> 警告: 未找到结果文件 $RESULT_FILE"
            fi
            
            # 等待系统稳定
            sleep 10
        done
    done
done

echo ""
echo "=============================================="
echo "实验完成！结果保存在: $RESULT_DIR"
echo "=============================================="

# 生成汇总报告
echo ">>> 生成汇总报告..."
SUMMARY_FILE="$RESULT_DIR/summary.csv"
echo "nodes,algorithm,network_delay_ms,throttle,tx_interval_ms,conflict_ratio,throughput,latency,ordering_time" > "$SUMMARY_FILE"

for file in "$RESULT_DIR"/*.txt; do
    if [ -f "$file" ]; then
        filename=$(basename "$file" .txt)
        # 解析文件名: 8nodes-Default-100ms
        IFS='-' read -r nodes_part algo delay_part <<< "$filename"
        nodes_num=$(echo "$nodes_part" | sed 's/nodes//')
        delay_num=$(echo "$delay_part" | sed 's/ms//')
        
        # 计算冲突度
        conflict_ratio=$((delay_num / TX_INTERVAL_MS))
        
        # 从结果文件中提取指标
        # 格式: "Committed rate is 1274.84 txs/s." -> 第4个字段
        # 格式: "Latency is 6.27 ms." -> 第3个字段  
        # 格式: "Ave. ordering time is 0.31 ms." -> 第5个字段
        throughput=$(grep "Committed rate" "$file" | tail -1 | awk '{print $4}')
        latency=$(grep "Latency is" "$file" | tail -1 | awk '{print $3}')
        ordering_time=$(grep "ordering time" "$file" | tail -1 | awk '{print $5}')
        
        echo "${nodes_num},${algo},${delay_num},${THROTTLE},${TX_INTERVAL_MS},${conflict_ratio},${throughput},${latency},${ordering_time}" >> "$SUMMARY_FILE"
    fi
done

echo ">>> 汇总报告: $SUMMARY_FILE"
echo ""
cat "$SUMMARY_FILE"
