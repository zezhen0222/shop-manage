# Shop Manager

面向个人卖家和小工作室的轻量级后端管理系统。提供商品管理、库存审计、订单处理和经营统计功能。

## 技术栈

| 层级       | 技术                 |
| ---------- | -------------------- |
| HTTP 框架  | Gin v1.10+           |
| ORM        | GORM v2              |
| 数据库     | SQLite (WAL mode)    |
| 配置管理   | Viper + config.yaml  |
| 日志       | zerolog              |
| 数据库迁移 | GORM AutoMigrate       |
| API 文档   | Swaggo / gin-swagger |
| 热重载     | Air                  |
| 测试       | testify              |

## 快速开始

### 前置条件

- Go 1.23+
- [swag](https://github.com/swaggo/swag) CLI（用于生成 Swagger 文档）

### 安装步骤

```bash
# 1. 克隆项目
git clone <repo-url>
cd shop-manage

# 2. 安装依赖
go mod tidy

# 3. 安装 swag CLI（首次需要）
go install github.com/swaggo/swag/cmd/swag@latest

# 4. 复制配置文件
cp config.yaml.example config.yaml

# 5. 生成 Swagger 文档
swag init -g main.go -o docs --parseDependency --parseInternal

# 6. 启动服务
go run main.go
```

服务启动后访问 http://localhost:8080/swagger/index.html 查看 API 文档。

### 热重载开发

```bash
# 安装 Air
go install github.com/cosmtrek/air@latest

# 启动热重载
air
```

## 常用命令

```bash
# 运行测试
go test ./... -v -cover

# 代码检查
go vet ./...

# 编译
go build -o shop-manager .

# 运行
./shop-manager

# 生成 Swagger 文档（修改注释后重新执行）
swag init -g main.go -o docs --parseDependency --parseInternal
```

## API 概览

### 商品 `/api/products`

| 方法 | 路径                       | 说明                         |
| ---- | -------------------------- | ---------------------------- |
| POST | `/api/products`            | 创建商品                     |
| GET  | `/api/products`            | 商品列表（分页、按状态筛选） |
| GET  | `/api/products/:id`        | 商品详情                     |
| PUT  | `/api/products/:id`        | 更新商品（部分更新）         |
| PUT  | `/api/products/:id/status` | 更新商品状态（上架/下架）    |

### 库存 `/api/products/:id`

| 方法 | 路径                          | 说明                   |
| ---- | ----------------------------- | ---------------------- |
| POST | `/api/products/:id/stock-in`  | 入库（创建审计日志）   |
| POST | `/api/products/:id/stock-out` | 出库（库存不足时拒绝） |
| GET  | `/api/products/:id/logs`      | 库存变动日志（分页）   |

### 订单 `/api/orders`

| 方法 | 路径                     | 说明                                              |
| ---- | ------------------------ | ------------------------------------------------- |
| POST | `/api/orders`            | 创建订单（事务：扣库存→建订单→建明细→写审计日志） |
| GET  | `/api/orders`            | 订单列表（分页、按状态/时间筛选）                 |
| GET  | `/api/orders/:id`        | 订单详情（含商品明细）                            |
| PUT  | `/api/orders/:id/status` | 更新订单状态                                      |

### 统计 `/api/stats`

| 方法 | 路径                         | 说明                                  |
| ---- | ---------------------------- | ------------------------------------- |
| GET  | `/api/stats/revenue`         | 营收统计（排除 pending 和 cancelled） |
| GET  | `/api/stats/top-products`    | 热销商品排行                          |
| GET  | `/api/stats/inventory-alert` | 库存预警（stock <= threshold）        |

## 订单状态流转

```
pending ──→ paid ──→ shipped ──→ completed（终态）
   │           │
   └──→ cancelled（终态）
               │
paid ──→ cancelled（终态）
```

## 业务不变量（INV-1 ~ INV-12）

| 编号   | 不变量                 | 说明                                                               |
| ------ | ---------------------- | ------------------------------------------------------------------ |
| INV-1  | 库存永不小于 0         | 所有扣库存操作使用 `WHERE stock >= ?` 原子守卫                     |
| INV-2  | 库存变动必有日志       | 每次入库/出库都写入 `inventory_logs` 表                            |
| INV-3  | 订单创建失败时库存不变 | 商品不存在/下架/库存不足时事务回滚，库存与流水无任何副作用         |
| INV-4  | 订单创建成功时数据齐全 | 成功事务内同时落库订单、订单明细、库存扣减、出库流水（缺一即回滚） |
| INV-5  | 库存不足拒绝下单       | 预检查 + 原子 UPDATE 双重保障                                      |
| INV-6  | 已下架商品不可下单     | 商品 status 必须为 active                                          |
| INV-7  | 合并重复商品 ID        | 同一商品在订单中多次出现时自动合并数量                             |
| INV-8  | 取消订单恢复库存       | 取消 pending/paid 订单时回滚库存并写入日志                         |
| INV-9  | 禁止重复取消           | cancelled 是终态，不可再次取消                                     |
| INV-10 | 终态不可变更           | completed 和 cancelled 状态不允许任何状态转换                      |
| INV-11 | 并发不下超卖           | `WHERE stock >= ?` 条件确保高并发下不会超卖                        |
| INV-12 | 价格快照               | 订单使用下单时 DB 中的价格，不使用客户端传入的价格                 |

## 项目结构

```
shop-manage/
├── main.go                          # 入口：依赖注入 + 路由注册
├── config/
│   ├── config.go                    # Viper 配置加载
│   └── config.yaml.example          # 配置模板
├── database/
│   ├── db.go                        # SQLite 连接（WAL + busy_timeout）
│   └── migrate.go                   # GORM AutoMigrate 迁移入口
├── migrations/
│   ├── 000001_init_schema.up.sql     # 建表（products, orders, order_items, inventory_logs）
│   └── 000001_init_schema.down.sql  # 删表（逆序）
├── internal/
│   ├── model/                       # 数据模型 + DTO
│   ├── repository/                  # 数据访问层接口 + GORM 实现
│   ├── service/                     # 业务逻辑层
│   ├── handler/                     # HTTP 处理层（Gin handlers）
│   └── middleware/                  # Gin 中间件（recovery, logger）
├── pkg/
│   ├── errcode/                     # 业务错误码
│   ├── pagination/                  # 分页参数标准化
│   ├── response/                    # 统一 JSON 响应
│   └── logger/                      # zerolog 初始化
└── docs/                            # Swagger 生成的文档（gitignored）
```

## 配置

复制 `config.yaml.example` 为 `config.yaml`，按需修改：

```yaml
server:
  port: 8080
  mode: debug # debug / release / test
database:
  driver: sqlite
  dsn: data.db # SQLite 文件路径
log:
  level: debug # debug / info / warn / error
  format: console # console / json
```

支持环境变量覆盖，例如 `SHOP_MANAGER_SERVER_PORT=9090`。
