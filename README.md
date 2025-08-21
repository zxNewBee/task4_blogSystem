# 博客系统 - 用户认证与授权

这是一个基于Go语言和Gin框架的博客系统，实现了完整的用户认证与授权功能。

## 功能特性

- ✅ 用户注册（密码加密存储）
- ✅ 用户登录（JWT认证）
- ✅ JWT Token验证
- ✅ 受保护的API接口
- ✅ 用户信息获取

## 技术栈

- **后端框架**: Gin
- **数据库**: SQLite + GORM
- **认证**: JWT (JSON Web Token)
- **密码加密**: bcrypt
- **语言**: Go 1.24.5

## 项目结构

```
blogSystem/
├── auth/                 # 认证相关功能
│   └── auth.go          # JWT生成和验证
├── controllers/          # 控制器层
│   └── user_controller.go # 用户控制器
├── dataLib/             # 数据模型
│   └── blog.go          # 用户、文章、评论模型
├── database/            # 数据库相关
│   └── database.go      # 数据库连接和初始化
├── middleware/          # 中间件
│   └── auth_middleware.go # JWT认证中间件
├── routes/              # 路由配置
│   └── routes.go        # API路由设置
├── services/            # 业务逻辑层
│   └── user_service.go  # 用户服务
├── main.go              # 主程序入口
├── go.mod               # Go模块文件
└── README.md            # 项目说明
```

## 安装和运行

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd blogSystem
   ```

2. **安装依赖**
   ```bash
   go mod tidy
   ```

3. **运行项目**
   ```bash
   go run main.go
   ```

4. **访问服务**
   服务器将在 `http://localhost:8080` 启动

## API接口

### 公开接口

#### 1. 用户注册
- **URL**: `POST /api/register`
- **请求体**:
  ```json
  {
    "username": "testuser",
    "password": "123456",
    "email": "test@example.com"
  }
  ```
- **响应**:
  ```json
  {
    "message": "注册成功"
  }
  ```

#### 2. 用户登录
- **URL**: `POST /api/login`
- **请求体**:
  ```json
  {
    "username": "testuser",
    "password": "123456"
  }
  ```
- **响应**:
  ```json
  {
    "message": "登录成功",
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```

### 需要认证的接口

#### 3. 获取用户信息
- **URL**: `GET /api/profile`
- **请求头**: `Authorization: Bearer <token>`
- **响应**:
  ```json
  {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
  ```

## 使用示例

### 使用curl测试API

1. **注册用户**
   ```bash
   curl -X POST http://localhost:8080/api/register \
     -H "Content-Type: application/json" \
     -d '{
       "username": "testuser",
       "password": "123456",
       "email": "test@example.com"
     }'
   ```

2. **用户登录**
   ```bash
   curl -X POST http://localhost:8080/api/login \
     -H "Content-Type: application/json" \
     -d '{
       "username": "testuser",
       "password": "123456"
     }'
   ```

3. **获取用户信息（需要token）**
   ```bash
   curl -X GET http://localhost:8080/api/profile \
     -H "Authorization: Bearer YOUR_TOKEN_HERE"
   ```

## 安全特性

1. **密码加密**: 使用bcrypt算法对密码进行加密存储
2. **JWT认证**: 使用JWT进行无状态认证
3. **Token过期**: JWT token有效期为24小时
4. **输入验证**: 对用户输入进行验证和清理
5. **错误处理**: 统一的错误处理和响应格式

## 配置说明

- **JWT密钥**: 在 `auth/auth.go` 中的 `jwtSecret` 变量，生产环境请修改为安全的密钥
- **数据库**: 使用SQLite数据库，数据文件为 `blog.db`
- **服务器端口**: 默认8080端口，可在 `main.go` 中修改

## 扩展功能

可以基于此认证系统扩展以下功能：
- 用户角色和权限管理
- 密码重置功能
- 邮箱验证
- 第三方登录（OAuth）
- 用户头像上传
- 用户设置管理

## 注意事项

1. 生产环境部署时请修改JWT密钥
2. 建议使用HTTPS协议
3. 定期备份数据库文件
4. 监控服务器日志
5. 实施速率限制防止暴力破解
