# 开发者指南

## 环境搭建

### 系统要求

- Go 1.21 或更高版本
- Node.js 20 或更高版本
- Docker 和 Docker Compose
- PostgreSQL 15+
- RabbitMQ 3.12+
- Redis 7+

### 本地开发环境

#### 1. 克隆项目

```bash
git clone <repository-url>
cd video-transcoding-system
```

#### 2. 配置文件

复制示例配置文件并根据需要修改：

```bash
cp configs/manager.example.yaml configs/manager.yaml
cp configs/worker.example.yaml configs/worker.yaml
```

#### 3. 初始化数据库

```bash
psql -U postgres -d video_transcoding -f scripts/init.sql
```

#### 4. 启动基础设施服务

```bash
docker-compose up -d postgres rabbitmq redis
```

#### 5. 启动管理节点

```bash
go run ./cmd/manager/main.go
```

#### 6. 启动转码节点

```bash
go run ./cmd/worker/main.go
```

#### 7. 启动前端

```bash
cd web
npm install
npm run dev
```

访问 http://localhost:3000 查看管理界面。

## 代码结构

```
video-transcoding-system/
├── cmd/                        # 主程序入口
│   ├── manager/main.go         # 管理节点入口
│   └── worker/main.go          # 转码节点入口
├── internal/
│   ├── manager/                # 管理节点组件
│   │   ├── api/               # API 网关
│   │   ├── scheduler/         # 任务调度器
│   │   ├── nodemgr/           # 节点管理器
│   │   ├── streammgr/         # 流管理器
│   │   ├── configmgr/         # 配置管理器
│   │   └── monitor/           # 监控服务
│   ├── worker/                 # 转码节点组件
│   │   ├── task/              # 任务执行器
│   │   ├── parser/            # FFmpeg 解析器
│   │   ├── reporter/          # 状态上报器
│   │   └── ffmpeg/            # FFmpeg 进程管理
│   ├── common/                 # 公共组件
│   │   ├── config/            # 配置管理
│   │   ├── models/            # 数据模型
│   │   └── rabbitmq/          # RabbitMQ 客户端
│   └── pkg/                    # 工具包
├── web/                       # 前端代码
│   ├── src/
│   │   ├── components/        # Vue 组件
│   │   ├── views/            # 页面视图
│   │   ├── stores/           # Pinia 状态管理
│   │   ├── api/              # API 客户端
│   │   └── router/           # 路由配置
│   ├── package.json
│   └── vite.config.js
├── configs/                   # 配置文件
├── scripts/                   # 部署脚本
├── docker/                    # Docker 配置
└── docs/                      # 项目文档
```

## 代码规范

### Go 代码规范

#### 包命名

- 包名使用小写单词
- 避免使用下划线
- 使用简短、有意义的名称

```go
// 好的示例
package scheduler
package nodemgr
package api

// 不好的示例
package scheduler_service
package NodeManager
```

#### 结构体命名

- 使用首字母大写的驼峰命名
- 缩写字段如 HTTP、JSON 保持全大写

```go
type TaskAssignment struct {
    TaskID   string
    StreamID string
    Profiles []ProfileInfo
}
```

#### 接口命名

- 使用首字母大写的驼峰命名
- 接口名通常以 'er' 结尾

```go
type TaskExecutor interface {
    ExecuteTask(taskID, streamID string) error
    StopTask(taskID string) error
}
```

#### 函数命名

- 导出函数使用首字母大写的驼峰命名
- 内部函数使用首字母小写的驼峰命名

```go
// 导出函数
func NewScheduler(ctx context.Context) *Scheduler
func (s *Scheduler) Start()
func (s *Scheduler) AssignTask(task *Task) error

// 内部函数
func calculateNodeScore(node *Node) float64
func buildFFmpegArgs(profile *Profile) []string
```

#### 错误处理

- 使用 errors.New 或 fmt.Errorf 创建错误
- 错误信息使用小写字母开头
- 在包装错误时保留原始错误信息

```go
if err := someFunction(); err != nil {
    return fmt.Errorf("failed to load config: %w", err)
}
```

#### 日志记录

- 使用 zerolog 进行结构化日志
- 使用适当的日志级别
- 包含上下文信息

```go
log.Info().
    Str("taskId", taskID).
    Str("nodeId", nodeID).
    Msg("Task assigned to node")

log.Error().
    Err(err).
    Str("taskId", taskID).
    Msg("Failed to execute task")
```

### Vue 代码规范

#### 组件命名

- 使用首字母大写的驼峰命名
- 组件文件名使用 PascalCase

```
components/StreamPlayer.vue
components/StatsChart.vue
```

#### 组合式 API 风格

- 使用 `<script setup>` 语法
- 使用 ref 和 reactive 定义响应式数据
- 使用 onMounted/onUnmounted 处理生命周期

```vue
<script setup>
import { ref, onMounted } from 'vue'

const loading = ref(false)
const data = ref([])

onMounted(async () => {
  loading.value = true
  data.value = await fetchData()
  loading.value = false
})
</script>
```

#### 样式编写

- 使用 scoped CSS 避免样式污染
- 使用语义化的 class 名称
- 避免深层选择器

```vue
<style scoped>
.stream-card {
  display: flex;
  gap: 1rem;
}
.stream-info {
  flex: 1;
}
</style>
```

## 测试

### 单元测试

测试文件应与源文件放在同一目录下，命名为 `*_test.go`。

```bash
# 运行所有测试
go test ./...

# 运行指定包的测试
go test ./internal/manager/scheduler

# 运行并显示覆盖率
go test -cover ./...
```

### 集成测试

```bash
# 启动测试基础设施
docker-compose -f docker-compose.test.yml up -d

# 运行集成测试
go test ./tests/integration/...

# 清理
docker-compose -f docker-compose.test.yml down
```

## Git 工作流

### 分支策略

- `master` - 主分支，始终保持稳定可运行状态
- `develop` - 开发分支
- `feature/*` - 功能分支
- `fix/*` - 修复分支

### 提交信息格式

```
<type>: <subject>

<body>
```

**类型**:

- `feat`: 新功能
- `fix`: Bug 修复
- `refactor`: 代码重构
- `docs`: 文档更新
- `test`: 测试相关
- `chore`: 构建/工具链相关

**示例**:

```
feat: add HLS output support

Implement HLS output format support for transcoded streams.
Include segment duration and playlist size configuration.

Co-Authored-By: Claude <noreply@anthropic.com>
```

## 调试技巧

### Go 调试

```bash
# 使用 delve 调试器
dlv debug ./cmd/manager/main.go

# 打印 FFmpeg 命令
export FFMPEG_DEBUG=1
./manager
```

### 前端调试

```bash
# 启动开发模式
npm run dev

# 使用 Vue DevTools 浏览器扩展
```

### 日志查看

```bash
# 查看 API 日志
docker-compose logs -f manager

# 查看转码节点日志
docker-compose logs -f worker-1

# 查看 FFmpeg 输出
docker-compose logs -f worker-1 | grep ffmpeg
```

## 性能优化

### 后端优化

1. **数据库查询优化**
   - 为常用查询字段添加索引
   - 使用批量查询代替循环查询
   - 使用预编译语句

2. **并发处理**
   - 使用 goroutine 处理独立任务
   - 使用 sync.Wait 等待任务完成
   - 避免竞态条件

3. **缓存策略**
   - 使用 Redis 缓存热点数据
   - 设置合理的过期时间
   - 缓存失效策略

### 前端优化

1. **组件懒加载**
   - 使用异步组件
   - 路由级别代码分割

2. **状态管理**
   - 使用 Pinia 进行全局状态管理
   - 避免不必要的响应式数据

3. **资源优化**
   - 图片懒加载
   - 使用 CDN 加速资源加载
   - 压缩静态资源

## 常见问题

### Q: 管理节点启动失败

A: 检查 RabbitMQ 和 PostgreSQL 连接配置，确保基础设施服务已启动。

### Q: 转码节点无法注册

A: 检查 RabbitMQ 连接配置和防火墙设置。

### Q: FFmpeg 命令执行失败

A: 检查 FFmpeg 是否已安装，使用 `which ffmpeg` 验证。

### Q: 前端无法连接 API

A: 检查 Vite 代理配置，确保代理目标地址正确。

## 贡献指南

1. Fork 项目仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request
