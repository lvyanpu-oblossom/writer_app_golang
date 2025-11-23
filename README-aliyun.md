# 阿里云函数计算(FC)部署指南

本文档介绍如何将Writer应用部署到阿里云函数计算服务(Function Compute)的Web函数上。

## 准备工作

1. 安装必要的工具:
   ```bash
   # 安装Funcraft工具(推荐)
   npm install @alicloud/fun -g

   # 验证安装
   fun --version
   ```

2. 设置阿里云访问凭证:
   ```bash
   export ALIBABA_ACCESS_KEY_ID=your_access_key_id
   export ALIBABA_ACCESS_KEY_SECRET=your_access_key_secret
   
   # 数据库连接信息(部署时使用)
   export MYSQL_HOST=your_mysql_host
   export MYSQL_PORT=your_mysql_port
   export MYSQL_USER=your_mysql_user
   export MYSQL_PASSWORD=your_mysql_password
   export MYSQL_DATABASE=your_mysql_database
   ```

## 部署方式

### 方式一: 使用提供的部署脚本(推荐)

```bash
# 赋予脚本执行权限
chmod +x deploy-aliyun.sh

# 运行部署脚本
./deploy-aliyun.sh
```

脚本将自动执行以下操作:
1. 为Linux环境交叉编译应用（使用cmd/lambda/writer.go作为入口文件）
2. 创建部署所需的ZIP包
3. 如果安装了Funcraft工具，自动部署到阿里云函数计算
4. 如果未安装Funcraft，提供手动部署的详细步骤

## 更多资源

- [阿里云函数计算文档](https://help.aliyun.com/product/50980.html)
- [Funcraft文档](https://github.com/aliyun/fun) 