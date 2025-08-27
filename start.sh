#!/bin/bash

# 博客系统启动脚本
# 使用方法: ./start.sh [option]
# 选项:
#   start     - 启动所有服务
#   stop      - 停止所有服务
#   restart   - 重启所有服务
#   status    - 查看服务状态
#   logs      - 查看服务日志
#   clean     - 清理所有数据

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 服务名称
SERVICES=("mysql" "redis" "etcd" "user-service" "blog-service" "gateway")

# 打印带颜色的消息
print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}    博客系统管理脚本${NC}"
    echo -e "${BLUE}================================${NC}"
}

# 检查Docker是否运行
check_docker() {
    if ! docker info > /dev/null 2>&1; then
        print_error "Docker未运行，请先启动Docker"
        exit 1
    fi
}

# 检查Docker Compose是否可用
check_docker_compose() {
    if ! command -v docker-compose > /dev/null 2>&1; then
        print_error "Docker Compose未安装，请先安装Docker Compose"
        exit 1
    fi
}

# 启动服务
start_services() {
    print_message "启动博客系统..."
    check_docker
    check_docker_compose
    
    # 创建必要的目录
    mkdir -p logs
    mkdir -p data
    
    # 启动服务
    docker-compose up -d
    
    print_message "等待服务启动..."
    sleep 10
    
    # 检查服务状态
    check_services_status
    
    print_message "博客系统启动完成！"
    print_message "访问地址: http://localhost:8080"
    print_message "查看状态: ./start.sh status"
}

# 停止服务
stop_services() {
    print_message "停止博客系统..."
    docker-compose down
    print_message "博客系统已停止"
}

# 重启服务
restart_services() {
    print_message "重启博客系统..."
    stop_services
    sleep 2
    start_services
}

# 查看服务状态
show_status() {
    print_message "服务状态:"
    echo ""
    
    if command -v docker-compose > /dev/null 2>&1; then
        docker-compose ps
    else
        print_error "Docker Compose不可用"
    fi
    
    echo ""
    print_message "运行中的容器:"
    docker ps --filter "name=blog_" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
}

# 查看服务日志
show_logs() {
    print_message "选择要查看日志的服务:"
    echo "1) 用户服务"
    echo "2) 博客服务"
    echo "3) 网关服务"
    echo "4) MySQL"
    echo "5) Redis"
    echo "6) ETCD"
    echo "7) 所有服务"
    
    read -p "请输入选择 (1-7): " choice
    
    case $choice in
        1) docker-compose logs -f user-service ;;
        2) docker-compose logs -f blog-service ;;
        3) docker-compose logs -f gateway ;;
        4) docker-compose logs -f mysql ;;
        5) docker-compose logs -f redis ;;
        6) docker-compose logs -f etcd ;;
        7) docker-compose logs -f ;;
        *) print_error "无效选择" ;;
    esac
}

# 清理数据
clean_data() {
    print_warning "这将删除所有数据，包括数据库、缓存等！"
    read -p "确定要继续吗？(y/N): " confirm
    
    if [[ $confirm =~ ^[Yy]$ ]]; then
        print_message "清理数据..."
        docker-compose down -v
        docker system prune -f
        rm -rf logs data
        print_message "数据清理完成"
    else
        print_message "取消清理操作"
    fi
}

# 检查服务状态
check_services_status() {
    print_message "检查服务状态..."
    
    for service in "${SERVICES[@]}"; do
        if docker-compose ps | grep -q "$service.*Up"; then
            print_message "$service: 运行中"
        else
            print_warning "$service: 未运行"
        fi
    done
}

# 显示帮助信息
show_help() {
    print_header
    echo "使用方法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  start    启动所有服务"
    echo "  stop     停止所有服务"
    echo "  restart  重启所有服务"
    echo "  status   查看服务状态"
    echo "  logs     查看服务日志"
    echo "  clean    清理所有数据"
    echo "  help     显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 start    # 启动系统"
    echo "  $0 status   # 查看状态"
    echo "  $0 logs     # 查看日志"
}

# 主函数
main() {
    case "${1:-help}" in
        start)
            start_services
            ;;
        stop)
            stop_services
            ;;
        restart)
            restart_services
            ;;
        status)
            show_status
            ;;
        logs)
            show_logs
            ;;
        clean)
            clean_data
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            print_error "未知选项: $1"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"
