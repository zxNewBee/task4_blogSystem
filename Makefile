.PHONY: help build run-user run-blog run-gateway clean proto

# 默认目标
help:
	@echo "可用的命令:"
	@echo "  make build        - 构建所有服务"
	@echo "  make run-user     - 运行用户服务"
	@echo "  make run-blog     - 运行博客服务"
	@echo "  make run-gateway  - 运行网关服务"
	@echo "  make proto        - 生成protobuf代码"
	@echo "  make clean        - 清理构建文件"
	@echo "  make deps         - 安装依赖"

# 安装依赖
deps:
	go mod tidy
	go mod download

# 生成protobuf代码
proto:
	@echo "生成protobuf代码..."
	@if command -v protoc >/dev/null 2>&1; then \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			api/user/user.proto; \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			api/blog/blog.proto; \
		echo "protobuf代码生成完成"; \
	else \
		echo "错误: 未找到protoc命令，请先安装protobuf编译器"; \
		exit 1; \
	fi

# 构建所有服务
build: proto
	@echo "构建用户服务..."
	@cd internal/user && go build -o ../../bin/user .
	@echo "构建博客服务..."
	@cd internal/blog && go build -o ../../bin/blog .
	@echo "构建网关服务..."
	@cd internal/gateway && go build -o ../../bin/gateway .
	@echo "构建完成！"

# 运行用户服务
run-user:
	@echo "启动用户服务..."
	@cd internal/user && go run user.go -f etc/user.yaml

# 运行博客服务
run-blog:
	@echo "启动博客服务..."
	@cd internal/blog && go run blog.go -f etc/blog.yaml

# 运行网关服务
run-gateway:
	@echo "启动网关服务..."
	@cd internal/gateway && go run gateway.go -f etc/gateway.yaml

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@rm -f api/user/*.pb.go
	@rm -f api/blog/*.pb.go
	@echo "清理完成！"

# 创建必要的目录
setup:
	@echo "创建必要的目录..."
	@mkdir -p bin
	@mkdir -p logs
	@echo "目录创建完成！"

# 启动所有服务（后台运行）
start-all: setup
	@echo "启动所有服务..."
	@make run-user &
	@make run-blog &
	@make run-gateway &
	@echo "所有服务已启动，请查看日志文件"

# 停止所有服务
stop-all:
	@echo "停止所有服务..."
	@pkill -f "go run.*user.go" || true
	@pkill -f "go run.*blog.go" || true
	@pkill -f "go run.*gateway.go" || true
	@echo "所有服务已停止"

# 测试
test:
	@echo "运行测试..."
	@go test ./...

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "代码格式化完成！"

# 代码检查
lint:
	@echo "检查代码..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "未找到golangci-lint，跳过代码检查"; \
	fi
