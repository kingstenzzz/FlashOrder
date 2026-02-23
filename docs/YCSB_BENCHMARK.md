# YCSB Benchmark for Bamboo

## 环境准备

### 1. 编译 YCSB
```bash
cd /Users/kingsten/GolandProjects/bamboo-fairness/db/go-ycsb
go build -o bin/go-ycsb cmd/go-ycsb/*.go
```

### 2. 编译 Server
```bash
cd /Users/kingsten/GolandProjects/bamboo-fairness
go build -o bin/server ./server
```

## 测试步骤

### 1. 配置排序算法
编辑 `bin/config.json`，修改 `fair_ordering.algorithm`:
- `none` - Default (HotStuff without fair ordering)
- `themis` - Themis fair ordering
- `hypergraph` - Hypergraph fair ordering

### 2. 启动服务器
```bash
cd /Users/kingsten/GolandProjects/bamboo-fairness/bin

# 停止旧服务
./stop.sh

# 启动 8 个节点
rm -f server.pid
for i in {1..8}; do 
    ./server -id $i -log_level=info -algorithm=hotstuff > /dev/null 2>&1 & 
    echo $! >> server.pid
done

# 等待启动
sleep 5
```

### 3. 运行 YCSB 测试

#### 单线程测试
```bash
# Load 测试
../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada

# Run 测试
../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada
```

#### 多线程测试
```bash
# 2 线程
../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada -p threadcount=2
../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=2

# 4 线程
../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada -p threadcount=4
../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=4
```

### 4. 查看服务器状态
```bash
curl http://127.0.0.1:8070/query
```

### 5. 停止服务
```bash
./stop.sh
```

## 一键测试脚本

### 测试 3 种排序算法
```bash
#!/bin/bash
cd /Users/kingsten/GolandProjects/bamboo-fairness/bin

ALGORITHMS=("none" "themis" "hypergraph")
THREAD_COUNT=1  # 或 2, 4

for ALG in "${ALGORITHMS[@]}"; do
    echo "=== Testing $ALG ==="
    
    # 修改配置
    # 使用 sed 或手动修改 config.json
    
    # 停止旧服务
    ./stop.sh
    sleep 2
    
    # 启动新服务
    rm -f server.pid
    for i in {1..8}; do
        ./server -id $i -log_level=info -algorithm=hotstuff > /dev/null 2>&1 &
        echo $! >> server.pid
    done
    sleep 5
    
    # Load 测试
    echo "--- Load Test ---"
    ../db/go-ycsb/bin/go-ycsb load bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT
    
    # Run 测试
    echo "--- Run Test ---"
    ../db/go-ycsb/bin/go-ycsb run bamboo -P ../workloads/workloada -p threadcount=$THREAD_COUNT
done

./stop.sh
```

## 测试结果

### 单线程测试结果

#### Load 测试 (INSERT 100,000 条记录)

| 算法 | 吞吐量 (OPS) | 平均延迟 | P99 延迟 |
|------|-------------|----------|----------|
| Default | 2,327 | 414μs | 2,225μs |
| Themis | 2,102 | 459μs | 2,563μs |
| HyperG | 1,732 | 558μs | 3,427μs |

#### Run 测试 (READ/UPDATE 各 50%)

| 算法 | 吞吐量 (OPS) | READ 延迟 | UPDATE 延迟 | P99 延迟 |
|------|-------------|-----------|-------------|----------|
| Default | 3,537 | 101μs | 454μs | 1,966μs |
| Themis | 3,171 | 114μs | 508μs | 2,225μs |
| HyperG | 3,493 | 102μs | 461μs | 1,867μs |

### 2线程测试结果

#### Load 测试

| 算法 | 吞吐量 (OPS) | 平均延迟 | P99 延迟 |
|------|-------------|----------|----------|
| Default | 2,755 | 691μs | 5,199μs |
| Themis | 2,614 | 716μs | 5,215μs |
| HyperG | 2,435 | 783μs | 5,363μs |

#### Run 测试

| 算法 | 吞吐量 (OPS) | READ 延迟 | UPDATE 延迟 | P99 延迟 |
|------|-------------|-----------|-------------|----------|
| Default | 4,121 | 201μs | 756μs | 4,191μs |
| Themis | 5,475 | 150μs | 564μs | 2,657μs |
| HyperG | 4,612 | 176μs | 672μs | 3,323μs |

## 注意事项

1. **YCSB 延迟测量**：仅包含 HTTP 往返时间，不包含共识延迟
2. **真实延迟**：需查看 Bamboo server 的 `/query` 端点
3. **多线程问题**：超过 4 线程会导致错误率上升，建议使用 1-2 线程
4. **节点配置**：确保 `ips.txt` 和 `config.json` 节点数量一致

## Workload 配置

文件: `workloads/workloada`
```properties
recordcount=100000
operationcount=100000
workload=core
readallfields=true
readproportion=0.5
updateproportion=0.5
scanproportion=0
insertproportion=0
requestdistribution=uniform
```
