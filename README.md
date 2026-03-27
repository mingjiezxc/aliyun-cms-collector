# Aliyun CMS Collector

`aliyun-cms-collector` 是一个基于 Go 语言编写的指标采集工具，专门用于从阿里云云监控（Cloud Monitor Service, CMS）收集监控数据，并将数据导出至时间序列数据库（如 InfluxDB 或 VictoriaMetrics），同时提供 Prometheus metrics 接口供采集。

## 功能特性

- **多产品支持**：支持阿里云多种云产品的指标采集（如 OpenSearch, WAF, SLB 等）。
- **灵活配置**：通过 `config.yml` 自定义需要采集的命名空间（Namespace）和指标列表（MetricName）。
- **数据导出**：支持将采集的指标直接推送到 InfluxDB 或 VictoriaMetrics。
- **Prometheus 集成**：内置 HTTP Server 提供 Prometheus 格式的 `/metrics` 接口。
- **并发采集**：支持配置并发任务数（`AliCmsJobLine`）提升采集效率。

## 依赖环境

- [Go](https://golang.org/) 1.17+
- Docker (可选，用于构建和运行容器)

## 配置文件说明

程序启动前需要配置 `config.yml`，参考项目中的 `config.yml` 模板：

```yaml
# InfluxDB/VictoriaMetrics 写入地址
InfluxdbUrl: http://victoriametrics:8428

# InfluxDB 配置 (若使用 VictoriaMetrics 可忽略)
InfluxdbBucket: aliyun
InfluxdbOrg: ops  
InfluxdbToken: your-token-here

# 阿里云 AccessKey 配置 (建议分配仅有云监控读取权限的 RAM 子账号)
AccessKeyId: your-access-key-id
AccessKeySecret: your-access-key-secret

# 采集配置
AliCmsTimeRange: "-60m"        # 采集时间范围
AliCmsJobLine: 5               # 并发执行的采集任务数
AliCmsCron: 60                 # 采集周期（秒）
AliCmsEndpoint: metrics.cn-hangzhou.aliyuncs.com
AliCmsFinds: [ "Minimum", "Maximum" , "Average", "Sum", "Value"] # 需要提取的聚合数据类型

# 需要采集的指标列表
AliCmsDescribeMetricList:
  - Namespace: acs_opensearch
    MetricName:
      - DocSizebyApp
      - QPSbyApp
      # ...
  - Namespace: waf
    MetricName:
      - qps
      # ...
```

## 编译与运行

使用 `make` 命令可以快速进行编译和构建：

### 1. 本地直接运行

```bash
# 编译并运行
make run

# 或手动编译后运行
make runBuild
./aliyun-collection
```

### 2. 构建二进制文件 (适用于 Alpine/Linux)

```bash
make build
```

### 3. 构建 Docker 镜像

```bash
make docker
```

## 测试

执行单元测试：

```bash
make test
```

## 贡献指南

1. Fork 本仓库
2. 创建您的特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交您的更改 (`git commit -m 'Add some AmazingFeature'`)
4. 将您的修改推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启一个 Pull Request
