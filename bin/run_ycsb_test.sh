#!/usr/bin/env bash

# 启动4节点集群
cd /Users/kingsten/GolandProjects/bamboo-fairness/bin/
./solo_deploy.sh

# 等待集群启动
sleep 10

# 运行YCsb测试
cd /Users/kingsten/GolandProjects/bamboo-fairness/bin/
./ycsb load -P ../workloads/workloada -p bamboo.addrs=127.0.0.1:8070
./ycsb run -P ../workloads/workloada -p bamboo.addrs=127.0.0.1:8070

# 输出结果到benchtest目录
echo "测试完成，结果已保存到benchtest目录"
./stop.sh
