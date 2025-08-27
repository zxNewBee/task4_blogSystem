# 博客系统 - Go-Zero 微服务架构

基于 Go-Zero 框架构建的博客系统，采用微服务架构，包含用户管理、文章管理、评论管理等功能。

## 🏗️ 系统架构

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Gateway   │    │ User Service│    │ Blog Service│
│   (HTTP)    │◄──►│   (gRPC)    │◄──►│   (gRPC)    │
│   Port:8080 │    │  Port:8081  │    │  Port:8082  │
└─────────────┘    └─────────────┘    └─────────────┘
       │                   │                   │
       └───────────────────┼───────────────────┘
                           │
                    ┌─────────────┐
                    │    ETCD     │
                    │  Port:2379  │
                    └─────────────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
        ┌─────────┐  ┌─────────┐  ┌─────────┐
        │  MySQL  │  │  Redis  │  │  ETCD   │
        │ Port:3306│  │Port:6379│  │Port:2379│
        └─────────┘  └─────────┘  └─────────┘
```

## 🚀 快速开始

### 1. 启动依赖服务
```powershell
docker-compose -f docker-compose-deps.yml up -d
```

### 2. 启动应用服务
```powershell
.\start_services.ps1 start
```

### 3. 测试 API
```powershell
.\test_api.ps1
```

## 📋 服务状态

✅ **用户服务** - 已编译成功 (Port: 8081)
✅ **博客服务** - 已编译成功 (Port: 8082)  
✅ **网关服务** - 已编译成功 (Port: 8080)

## 🎯 下一步工作

1. **配置服务注册与发现** - 已完成
2. **测试所有服务的运行** - 待进行
3. **性能优化和监控** - 待进行
4. **部署到生产环境** - 待进行

## 🚀 快速开始

### 1. 环境要求

- Go 1.21+
- Docker & Docker Compose
- PowerShell (Windows)

### 2. 启动依赖服务

```powershell
# 启动 MySQL、Redis、ETCD
docker-compose -f docker-compose-deps.yml up -d
```

### 3. 编译服务

```powershell
# 编译所有服务
go build -o internal/user/user.exe ./internal/user
go build -o internal/blog/blog.exe ./internal/blog
go build -o internal/gateway/gateway.exe ./internal/gateway
```

### 4. 启动服务

```powershell
# 启动所有服务
.\start_services.ps1 start

# 查看服务状态
.\start_services.ps1 status

# 停止所有服务
.\start_services.ps1 stop

# 重启所有服务
.\start_services.ps1 restart
```

### 5. 测试 API

```powershell
# 运行 API 测试
.\test_api.ps1
```

## 📋 API 接口

### 用户相关

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/user/register` | 用户注册 |
| POST | `/api/user/login` | 用户登录 |
| GET | `/api/user/info` | 获取用户信息 |
| PUT | `/api/user/info` | 更新用户信息 |

### 文章相关

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/article` | 创建文章 |
| GET | `/api/article/:id` | 获取文章详情 |
| GET | `/api/articles` | 获取文章列表 |
| PUT | `/api/article/:id` | 更新文章 |
| DELETE | `/api/article/:id` | 删除文章 |

### 评论相关

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/comment` | 创建评论 |
| GET | `/api/article/:id/comments` | 获取文章评论列表 |
| DELETE | `/api/comment/:id` | 删除评论 |

## 🗄️ 数据库设计

### 用户表 (users)
```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    nickname VARCHAR(50),
    avatar VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### 文章表 (articles)
```sql
CREATE TABLE articles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    summary VARCHAR(500),
    tags VARCHAR(255),
    view_count BIGINT DEFAULT 0,
    like_count BIGINT DEFAULT 0,
    comment_count BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### 评论表 (comments)
```sql
CREATE TABLE comments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    article_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    parent_id BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (article_id) REFERENCES articles(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

## 🔧 配置说明

### 用户服务配置 (internal/user/etc/user.yaml)
```yaml
Name: user
Host: 0.0.0.0
Port: 8081

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: user.rpc

MySQL:
  DataSource: root:password@tcp(localhost:3306)/blog_system?charset=utf8mb4&parseTime=True&loc=Local

Redis:
  Host: 127.0.0.1:6379
  Type: node

Salt: blog_system_salt_2024
JwtSecret: blog_system_jwt_secret_2024
```

### 博客服务配置 (internal/blog/etc/blog.yaml)
```yaml
Name: blog
Host: 0.0.0.0
Port: 8082

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: blog.rpc

MySQL:
  DataSource: root:password@tcp(localhost:3306)/blog_system?charset=utf8mb4&parseTime=True&loc=Local

Redis:
  Host: 127.0.0.1:6379
  Type: node

UserRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: user.rpc
```

### 网关服务配置 (internal/gateway/etc/gateway.yaml)
```yaml
Name: gateway
Host: 0.0.0.0
Port: 8080

Etcd:
  Hosts:
    - 127.0.0.1:2379

UserRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: user.rpc

BlogRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: blog.rpc

Auth:
  AccessSecret: blog_system_jwt_secret_2024
  AccessExpire: 7200
```

## 🛠️ 开发指南

### 项目结构
```
task4_blogSysytem_go-zero_study2/
├── api/                    # API 定义
│   ├── user/              # 用户服务 API
│   └── blog/              # 博客服务 API
├── internal/              # 内部服务
│   ├── user/              # 用户服务
│   ├── blog/              # 博客服务
│   └── gateway/           # 网关服务
├── sql/                   # 数据库脚本
├── docker-compose-deps.yml # 依赖服务配置
├── start_services.ps1     # 服务启动脚本
├── test_api.ps1          # API 测试脚本
└── README.md             # 项目文档
```

### 添加新功能

1. **添加新的 API 接口**：
   - 在 `api/` 目录下定义 protobuf 文件
   - 生成对应的 Go 代码
   - 在对应的服务中实现逻辑

2. **添加新的数据模型**：
   - 在 `internal/*/internal/model/` 目录下创建模型文件
   - 实现数据库操作接口
   - 在服务上下文中注册模型

3. **添加新的业务逻辑**：
   - 在 `internal/*/internal/logic/` 目录下创建逻辑文件
   - 实现具体的业务逻辑
   - 在服务器中注册处理器

## 🐛 故障排除

### 常见问题

1. **服务启动失败**：
   - 检查依赖服务（MySQL、Redis、ETCD）是否正常运行
   - 检查配置文件中的连接信息是否正确
   - 查看服务日志获取详细错误信息

2. **API 调用失败**：
   - 检查网关服务是否正常运行
   - 检查微服务是否正常注册到 ETCD
   - 检查网络连接和防火墙设置

3. **数据库连接失败**：
   - 检查 MySQL 服务是否正常运行
   - 检查数据库连接字符串是否正确
   - 检查数据库用户权限

### 日志查看

```powershell
# 查看服务状态
.\start_services.ps1 status

# 查看端口占用
netstat -ano | findstr :8080
netstat -ano | findstr :8081
netstat -ano | findstr :8082
```

## 📝 更新日志

### v1.0.0 (2024-08-23)
- ✅ 完成基础微服务架构搭建
- ✅ 实现用户管理功能
- ✅ 实现文章管理功能
- ✅ 实现评论管理功能
- ✅ 完成服务注册与发现
- ✅ 完成 API 网关
- ✅ 完成自动化部署脚本

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 项目地址：https://github.com/your-username/task4_blogSysytem_go-zero_study2
- 邮箱：your-email@example.com

---

**注意**：这是一个学习项目，用于演示 Go-Zero 微服务架构的使用。在生产环境中使用时，请根据实际需求进行安全性和性能优化。
