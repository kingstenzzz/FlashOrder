#!/usr/bin/env bash

N=$(awk 'END {print NR}' ips.txt)
set -e   # 任一命令失败即退出
Z=$(echo "scale=2; sqrt($N)" | bc)

CONSENSUS=${1:-Default}       # 默认使用默认 HotStuff 排序
DELAY=${2:-5}                 # 默认 5ms 延迟
CONFIG_JSON="./config.json"

CLIENT_COUNTS=(2 4 6 8)

# ---------- 选择共识和排序方法 ----------
case "$CONSENSUS" in
    Themis)
        echo ">>> 启用 Themis 公平排序算法"
        START_SCRIPT="bash ./solo_deploy.sh"
        # 设置 fair_ordering.algorithm 为 themis
        jq '.fair_ordering.algorithm = "themis"' config.json > tmp.json && mv tmp.json config.json
        ;;
    HyperG)
        echo ">>> 启用 Hypergraph 超图排序算法"
        START_SCRIPT="bash ./solo_deploy.sh"
        # 设置 fair_ordering.algorithm 为 hypergraph
        jq '.fair_ordering.algorithm = "hypergraph"' config.json > tmp.json && mv tmp.json config.json
        ;;
    Default)
        echo ">>> 使用默认 HotStuff 排序"
        START_SCRIPT="bash ./solo_deploy.sh"
        # 设置 fair_ordering.algorithm 为 none
        jq '.fair_ordering.algorithm = "none"' config.json > tmp.json && mv tmp.json config.json
        ;;
    Kauri)
        echo ">>> Kauri 共识算法"
        START_SCRIPT="bash ./solo_deploy_kauri.sh"
        ;;
    *)
        echo "Unknown sorting method: $CONSENSUS"
        echo "Available options: Themis, HyperG, Default, Kauri"
        exit 1
        ;;
esac

# 可用的排序方法:
# Themis:      启用 Themis 公平排序算法
# HyperG:      启用 Hypergraph 超图排序算法  
# Default:     使用默认排序 (不启用公平排序)
# Kauri:       Kauri 共识算法

# ---------- 初始化 ----------
echo ">>> Start."
$START_SCRIPT
echo ">>> Environment ready."
sleep 5

# ---------- 按 delay 设置 ----------
echo ">>> Setting delay $DELAY ..."
#./dockerDelay.sh "$DELAY"
echo "Number of IPs in ips.txt: $N"

# 读取 config.json 文件中的 benchmark.T 字段
T=$(jq '.benchmark.T' config.json)
C=$((T / 10))

# 检查 T 是否为有效数字
if ! [[ "$T" =~ ^[0-9]+$ ]]; then
    echo "Error: T is not a valid number in config.json."
    exit 1
fi

$START_SCRIPT
PID_FILE=client.pid
C=10
j=1

if [ -z "${PID}" ]; then
    echo "Process id for clients is written to location: ${PID_FILE}"
    while (( $j<=$C ))
    do
        echo "run ${j} client"
        ./client -log_level=info -log_dir=./clientLog &
        echo $! >> ${PID_FILE}
        let j=j+1
        echo "$j"
        
        echo "get data"
        sleep 10
        curl "http://127.0.0.1:8070/query" | sed "1s/^/client:$j /" >> tmp.txt
        sleep 10
        curl "http://127.0.0.1:8071/query" | sed "1s/^/client:$j/" >> tmp.txt
    done
else
    echo "Clients are already started in this folder."
fi

REMOTE_DIR1="./result/$(date +%m%d)"
REMOTE_DIR2="./tmp/$(date +%m%d)"

mkdir -p "$REMOTE_DIR1"
mkdir -p "$REMOTE_DIR2"

# 提取关键指标
sed -n "$(grep -n '^client:' tmp.txt | tail -2 | head -1 | cut -d: -f1),\$p" tmp.txt > "$REMOTE_DIR1/${N}-${CONSENSUS}-${DELAY}ms.txt"
cp tmp.txt $REMOTE_DIR2/${N}-${CONSENSUS}-${DELAY}ms-tmp.txt
rm tmp.txt
./stop.sh

echo ">>> Benchmark completed. Results saved to $REMOTE_DIR1/${N}-${CONSENSUS}-${DELAY}ms.txt"
