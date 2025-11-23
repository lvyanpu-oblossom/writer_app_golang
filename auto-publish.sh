#!/bin/bash
set -eo pipefail

# 书籍列表
book_names=(
    "寄燕北故人"
)

# 循环执行
for book_name in "${book_names[@]}"; do
    echo "$(date '+%Y-%m-%d %H:%M:%S') 开始处理《${book_name}》..."
    
    # 执行发布请求
    response=$(curl -X POST "https://writer-view-app-writer-service-nvrxggutvo.cn-shanghai.fcapp.run/writer/book/auto_publish" \
         -H "Content-Type: application/json" \
         -d "{
               \"book_name\": \"${book_name}\",
               \"auto_key\": \"5dbce40f-7f86-4f40-a36f-6e\"
             }" \
         -s -w "\nHTTP_STATUS:%{http_code}")
    
    # 解析响应
    http_status=$(echo "$response" | grep 'HTTP_STATUS' | sed 's/HTTP_STATUS://')
    body=$(echo "$response" | sed '/HTTP_STATUS/,$d')

    # 调试输出原始响应
    echo "原始响应: $body"

    # 错误处理
    if [ "$http_status" -lt 200 ] || [ "$http_status" -ge 300 ]; then
        echo "❌《${book_name}》处理失败"
        echo "$body" | jq . 2>/dev/null || echo "非JSON响应: $body"
        continue
    fi

     # 提取 origin_book_id（添加错误处理）
    origin_id=$(echo "$body" | jq -r '.origin_book_id // empty')
    if [ -z "$origin_id" ]; then
        echo "❌ 无法获取 origin_book_id"
        echo "$body" | jq . 2>/dev/null || echo "非JSON响应: $body"
        continue
    fi

    echo "请求URL: https://zhizhi-app-zhizhi-service-affrmgecaz.cn-zhangjiakou.fcapp.run/api/stories/publish/${origin_id}/review"
    
    # 新增第二个接口调用
    echo "调用第二个接口..."
    zhizhi_response=$(curl -X POST "https://zhizhi-admin-zhizhi-service-zveyadnbji.cn-beijing.fcapp.run/api/stories/publish/${origin_id}/review" \
         -H "Content-Type: application/json" \
         -d "{
               \"status\": 3,
               \"book_type\": \"short\",
               \"tags\": []
             }" \
         -s -w "\nHTTP_STATUS:%{http_code}")
    
    # 解析第二个接口响应
    zhizhi_http_status=$(echo "$zhizhi_response" | grep 'HTTP_STATUS' | sed 's/HTTP_STATUS://')
    zhizhi_body=$(echo "$zhizhi_response" | sed '/HTTP_STATUS/,$d')

    if [ "$zhizhi_http_status" -lt 200 ] || [ "$zhizhi_http_status" -ge 300 ]; then
        echo "❌ 第二个接口调用失败"
        echo "$zhizhi_body" | jq .
        continue
    fi
    
    echo "✅《${book_name}》全部处理完成"
    
    # 间隔等待
    echo "等待10分钟..."
    sleep 120
done