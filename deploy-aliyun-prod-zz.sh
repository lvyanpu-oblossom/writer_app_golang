#!/bin/bash

# 确保脚本在出错时终止
set -e


# 创建构建目录
BUILD_DIR="./build-fc"
mkdir -p $BUILD_DIR

# 设置函数计算参数
FC_FUNCTION_NAME="zizhuan"
FC_SERVICE_NAME="zizhuan"
FC_REGION="cn-beijing"  # 根据需要修改区域
LISTENING_PORT=9000

# 1. 交叉编译适用于Linux的二进制文件
echo "正在为Linux环境交叉编译..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $BUILD_DIR/bootstrap ./cmd/lambda/writer.go

# 2. 复制配置文件到构建目录
echo "复制配置文件..."
mkdir -p $BUILD_DIR/etc
cp ./etc/zizhuan_prod/writer.yaml $BUILD_DIR/etc/

# 3. 创建ZIP包
echo "创建部署包..."
cd $BUILD_DIR
zip -r ../writer-function.zip ./* 
cd ..

echo "部署包已创建: $(pwd)/writer-function.zip"

# 4. 使用Funcraft工具部署 (如果已安装)
if command -v fun &> /dev/null; then
    echo "检测到Funcraft工具，创建template.yml..."
    
    # 创建Funcraft配置文件
    cat > template.yml << EOF
ROSTemplateFormatVersion: '2015-09-01'
Transform: 'Aliyun::Serverless-2018-04-03'
Resources:
  ${FC_SERVICE_NAME}:
    Type: 'Aliyun::Serverless::Service'
    Properties:
      Description: 'Writer App Service'
    ${FC_FUNCTION_NAME}:
      Type: 'Aliyun::Serverless::Function'
      Properties:
        Handler: bootstrap
        Runtime: custom
        CodeUri: ./writer-function.zip
        MemorySize: 512
        Timeout: 900
        EnvironmentVariables:
          MYSQL_HOST: "rm-0jl95t6a2922422io0o.mysql.rds.aliyuncs.com"
          MYSQL_PORT: "3306"
          MYSQL_USER: "ali_rds_panda_autobiography"
          MYSQL_PASSWORD: "J@W9rt_Wa7hMuiX"
          MYSQL_DATABASE: "pandawriter"
      Events:
        httpTrigger:
          Type: HTTP
          Properties:
            AuthType: ANONYMOUS
            Methods: ['GET', 'POST', 'PUT', 'DELETE', 'HEAD', 'PATCH']
EOF

    echo "使用Funcraft部署..."
    fun deploy
else
    echo "====== 部署指南 ======"
    echo "1. 登录阿里云函数计算控制台: https://fc.console.aliyun.com/"
    echo "2. 创建服务: ${FC_SERVICE_NAME}"
    echo "3. 创建函数: ${FC_FUNCTION_NAME}"
    echo "   - 运行环境: 自定义运行时"
    echo "   - 函数代码: 上传ZIP包 $(pwd)/writer-function.zip"
    echo "   - 启动命令: ./bootstrap"
    echo "   - 监听端口: ${LISTENING_PORT}"
    echo "   - 环境变量: 设置数据库连接信息"
    echo ""
    echo "提示: 安装Funcraft可简化部署流程 npm install @alicloud/fun -g"
fi

echo "===== 部署脚本执行完成 =====" 