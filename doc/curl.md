# curl 测试

本文档提供了 writer 应用的 API 测试示例，使用 curl 命令进行测试。

## 环境准备

首先设置服务器地址变量：

```bash
# 设置服务器地址 (根据需要选择环境)
export APPBASE_HOST=http://localhost:8888
export HOST=http://localhost:9000
export HOST=https://writer-app-writer-service-wuktcumpxf.cn-shanghai.fcapp.run
BOOK_ID=465
export TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NDUyNDMwMjAsImlhdCI6MTc0NTI0MzAyMCwibmFtZSI6IlVzZXJfOFhLVHM5Iiwic3ViIjoiMTkxNDMxNDA5MDUyNDcwODg2NCJ9.-RBX_PbFMh2tkGLGZCiPmdfqAf1Qdd0gqo7ILVSpyvc"

# 其他可用环境
# export APPBASE_HOST=https://um8c1xb3eg.execute-api.us-east-2.amazonaws.com/default
# export HOST=https://writer-app-writer-service-wuktcumpxf.cn-shanghai.fcapp.run
prod = https://zizhuan-zizhuan-yeesofrpvm.cn-beijing.fcapp.run
```

## 认证准备

所有接口都需要认证，请先登录获取 token：

```bash
# 访客登录
  curl -v -X POST $APPBASE_HOST/account/visitor/login \
		-H "Content-Type: application/json" \
  -d '{"app":"writer", "device_name":"test_device_name"}'

# 邮箱注册 (需要先获取 token)
  curl -v -X POST $APPBASE_HOST/account/email/register \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
  -d '{ 
    "app":"writer",
    "email": "test@example.com",
    "password": "aaaaaa",
    "name": "TestUser"
  }'

# 邮箱登录
  curl -v -X POST $APPBASE_HOST/account/email/login \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
  -d '{ 
    "app":"writer",
    "email": "test@example.com",
    "password": "aaaaaa"
  }'

# 将获取到的 token 设置为环境变量 (登录成功后会返回 token，请替换为实际值)
export TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NDUyNDMwMjAsImlhdCI6MTc0NTI0MzAyMCwibmFtZSI6IlVzZXJfOFhLVHM5Iiwic3ViIjoiMTkxNDMxNDA5MDUyNDcwODg2NCJ9.-RBX_PbFMh2tkGLGZCiPmdfqAf1Qdd0gqo7ILVSpyvc"
```

## 作品管理

### 1. 获取作品列表

```bash
# 获取全部作品列表
curl -X GET "$HOST/writer/books" \
  -H "Authorization: Bearer $TOKEN"

# 分页查询
curl -X GET "$HOST/writer/books?next=0&page_size=10" \
  -H "Authorization: Bearer $TOKEN"

curl -X GET "$HOST/writer/books?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN"

# 按类型筛选
curl -X GET "$HOST/writer/books?type=short" \
  -H "Authorization: Bearer $TOKEN"
```

**注意**：如果有空的 description 字段导致错误 `sql: Scan error on column index 6, name "description": converting NULL to string is unsupported`，请联系开发者修复数据库查询，或确保所有书籍都有至少一个章节。

### 2. 创建作品

```bash
# 创建新作品
curl -X POST "$HOST/writer/book/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "我的小说", 
    "type": "short"
  }'
```

### 3. 获取作品信息

```bash
# 获取作品详情 (替换 $BOOK_ID 为实际的书籍ID)
curl -X GET "$HOST/writer/book/$BOOK_ID" \
  -H "Authorization: Bearer $TOKEN"

# 包含章节信息
curl -X GET "$HOST/writer/book/$BOOK_ID?with_chapters=true" \
  -H "Authorization: Bearer $TOKEN"
```

### 4. 修改作品信息

```bash
# 替换 $BOOK_ID 为实际的书籍ID
curl -X PATCH "$HOST/writer/book/$BOOK_ID" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "新标题"
  }'
```

### 5. 删除作品

```bash
# 替换 $BOOK_ID 为实际的书籍ID
curl -X DELETE "$HOST/writer/book/$BOOK_ID" \
  -H "Authorization: Bearer $TOKEN"
```

## 章节管理

### 1. 获取章节列表

```bash
# 获取章节列表，不包含内容 (替换 $BOOK_ID 为实际的书籍ID)
curl -X GET "$HOST/writer/book/$BOOK_ID/chapters" \
  -H "Authorization: Bearer $TOKEN"

# 获取章节列表，包含内容
curl -X GET "$HOST/writer/book/$BOOK_ID/chapters?with_content=true" \
  -H "Authorization: Bearer $TOKEN"
```

### 2. 调整章节顺序

```bash
# 替换 $BOOK_ID 为实际的书籍ID，并使用实际的章节ID
curl -X POST "$HOST/writer/book/$BOOK_ID/chapters/order" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "chapter_ids": [3, 1, 2]
  }'
```

### 3. 创建章节

```bash
# 替换 $BOOK_ID 为实际的书籍ID
curl -X POST "$HOST/writer/book/$BOOK_ID/chapter/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "第一章", 
    "content": "这是第一章的内容..."
  }'
```

### 4. 获取章节信息

```bash
# 替换 {chapter_id} 为实际的章节ID
curl -X GET "$HOST/writer/chapter/{chapter_id}" \
  -H "Authorization: Bearer $TOKEN"
```

### 5. 修改章节信息

```bash
# 替换 {chapter_id} 为实际的章节ID
curl -X PATCH "$HOST/writer/chapter/{chapter_id}" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "新章节标题", 
    "content": "更新的章节内容"
  }'

# 仅更新富文本内容
curl -X PATCH "$HOST/writer/chapter/{chapter_id}" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "rich_content": "<p>富文本格式的内容</p>"
  }'
```

### 6. 删除章节

```bash
# 替换 {chapter_id} 为实际的章节ID
curl -X DELETE "$HOST/writer/chapter/{chapter_id}" \
  -H "Authorization: Bearer $TOKEN"
```

## AI 功能

### 1. AI 续写

#### 普通请求（非流式）

```bash
# 替换 $BOOK_ID 为实际的书籍ID，{chapter_id} 为实际的章节ID
curl -X POST "$HOST/writer/book/$BOOK_ID/ai/continuation/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "chapter_id": {chapter_id},
    "chapter_content": "这是现有的章节内容...",
    "continuation_position": 20,
    "next_story": "主角将面临挑战",
    "write_request": "请写一个紧张刺激的剧情",
    "length": 2,
    "stream": false
  }'
```

#### 流式请求（Server-Sent Events）

```bash
# 注意：这个命令会持续运行并打印接收到的事件，直到请求完成或手动中断
# 替换 $BOOK_ID 为实际的书籍ID，{chapter_id} 为实际的章节ID
curl -N -X POST "$HOST/writer/book/$BOOK_ID/ai/continuation/inspiration" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "chapter_id": {chapter_id},
    "chapter_content": "这是现有的章节内容...",
    "continuation_position": 20,
    "next_story": "主角将面临挑战",
    "write_request": "请写一个紧张刺激的剧情",
    "length": 2,
    "stream": true
  }'

# 验证流式输出: 你应该会看到类似下面的输出格式
# data: {"content":"第一部分内容"}
# 
# data: {"content":"第二部分内容"}
# ...
```

### 2. AI 润色

#### 普通请求（非流式）

```bash
# 替换 $BOOK_ID 为实际的书籍ID
curl -X POST "$HOST/writer/book/$BOOK_ID/ai/polish/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "content": "需要润色的文本内容，可能有一些语法错误或表达不畅的地方...",
    "rewrite_type": "灵异悬疑",
    "stream": false
  }'

# 使用自定义润色指令
curl -X POST "$HOST/writer/book/$BOOK_ID/ai/polish/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "content": "需要润色的文本内容...",
    "prompt": "使用更优美的语言描述场景，增加一些细节描写",
    "stream": false
  }'
```

#### 流式请求（Server-Sent Events）

```bash
# 替换 $BOOK_ID 为实际的书籍ID
curl -N -X POST "$HOST/writer/book/$BOOK_ID/ai/polish/inspiration" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "content": "需要润色的文本内容...",
    "rewrite_type": "灵异悬疑",
    "stream": true
  }'
```

### 3. AI 历史查询

```bash
# 查询续写历史 (替换 $BOOK_ID 为实际的书籍ID)
curl -X GET "$HOST/writer/book/$BOOK_ID/ai/history/continuation" \
  -H "Authorization: Bearer $TOKEN"

# 查询润色历史
curl -X GET "$HOST/writer/book/$BOOK_ID/ai/history/polish" \
  -H "Authorization: Bearer $TOKEN"

# 带分页参数的查询
curl -X GET "$HOST/writer/book/$BOOK_ID/ai/history/continuation?next=0&page_size=10" \
  -H "Authorization: Bearer $TOKEN"
```

### 4. AI 内容点赞/踩

```bash
# 点赞 (like=1) (替换 {ai_content_id} 为实际的AI内容ID)
curl -X POST "$HOST/writer/book/ai/{ai_content_id}/like/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "like": 1
  }'

# 踩 (like=2)
curl -X POST "$HOST/writer/book/ai/{ai_content_id}/like/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "like": 2
  }'

# 取消评价 (like=0)
curl -X POST "$HOST/writer/book/ai/{ai_content_id}/like/inspiration" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "like": 0
  }'
```

## 自动化测试脚本

以下是一个简单的测试脚本，可以自动运行多个API测试：

```bash
#!/bin/bash

# 设置服务器地址和认证token
HOST="http://localhost:9000"
TOKEN="your-token-here"

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 测试函数
run_test() {
  description=$1
  command=$2
  
  echo -e "\n${GREEN}Running test: ${description}${NC}"
  echo "Command: $command"
  
  # 执行命令并捕获输出
  output=$(eval $command)
  status=$?
  
  if [ $status -eq 0 ]; then
    echo -e "${GREEN}✓ Test passed${NC}"
    echo "Response: $output" | head -n 20
    if [ $(echo "$output" | wc -l) -gt 20 ]; then
      echo "... (output truncated)"
    fi
  else
    echo -e "${RED}✗ Test failed${NC}"
    echo "Error: $output"
  fi
}

# 测试用例
echo "Starting API tests..."

# 创建作品
run_test "Create a new book" "curl -s -X POST \"$HOST/writer/book/create\" -H \"Content-Type: application/json\" -H \"Authorization: Bearer $TOKEN\" -d '{\"name\": \"测试小说\", \"type\": \"short\"}'"

# 获取作品列表
run_test "Get books list" "curl -s -X GET \"$HOST/writer/books\" -H \"Authorization: Bearer $TOKEN\""

# 从响应中提取第一本书的ID (如果你的环境支持jq)
# BOOK_ID=$(echo "$output" | jq -r '.data.books[0].id')
# 简化版本:
BOOK_ID=1
echo "Using book ID: $BOOK_ID"

# 创建章节
run_test "Create a chapter" "curl -s -X POST \"$HOST/writer/book/$BOOK_ID/chapter/create\" -H \"Content-Type: application/json\" -H \"Authorization: Bearer $TOKEN\" -d '{\"title\": \"测试章节\", \"content\": \"这是一个测试章节的内容...\"}'"

# 获取章节列表
run_test "Get chapters" "curl -s -X GET \"$HOST/writer/book/$BOOK_ID/chapters\" -H \"Authorization: Bearer $TOKEN\""

# 从响应中提取第一个章节的ID (如果你的环境支持jq)
# CHAPTER_ID=$(echo "$output" | jq -r '.data.chapters[0].id')
# 简化版本:
CHAPTER_ID=1
echo "Using chapter ID: $CHAPTER_ID"

# AI续写测试
run_test "AI Continuation" "curl -s -X POST \"$HOST/writer/book/$BOOK_ID/ai/continuation/inspiration\" -H \"Content-Type: application/json\" -H \"Authorization: Bearer $TOKEN\" -d '{\"chapter_id\": $CHAPTER_ID, \"chapter_content\": \"这是测试内容...\", \"continuation_position\": 10, \"next_story\": \"测试续写\", \"write_request\": \"简单测试\", \"length\": 1, \"stream\": false}'"

echo -e "\n${GREEN}All tests completed!${NC}"
```

保存以上脚本为 `test_api.sh`，并赋予执行权限 `chmod +x test_api.sh`，然后运行 `./test_api.sh` 来执行测试。

## 章纲

```
curl -X POST "$HOST/writer/book/$BOOK_ID/ai/chapter_outline" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "outline": "女主与男二自幼定亲，却在男二高中状元当日被退婚。心灰意冷的女主离京学医，两年后以医师身份归来，与桀骜不驯的少年将军因伤结缘。男主对女主展开热烈追求，而男二逐渐意识到自己对女主的亏欠与未了情愫。朝堂风云突变，男主遭人构陷通敌，女主冒险收集证据为其平反。最终男主洗清冤屈，与女主互通心意，而男二在权力斗争中自食恶果。故事以男主视角的战场回忆收尾，暗藏他对女主的初遇心动。"
  }'
```

## 生成正文

```bash
curl -X POST "$HOST/writer/book/$BOOK_ID/ai/main_text" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "chapter": [{"Number": "1", "Title": "第一章", "Summary": "第一章的章纲"}],
    "Number": 1,
    "book_type": "autobiography"
  }'

```

## 批量生成正文

```bash
# 创建新作品
curl -X POST "$HOST/writer/book/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "我的自传", 
    "type": "autobiography"
  }'

BOOK_ID=465

curl -X POST "$HOST/writer/book/$BOOK_ID/ai/main_text_batch" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "book_type": "autobiography",
    "stories": [
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      },
      {
        "story":
        {
          "title":"神奇记忆法让种子生根发芽",
          "time_keywords":["1986年高考","三个月复习期","中越自卫战争时期"], 
          "write demand":"",
          "perspective":"first",
          "protagonist":"张娜"
        }
      }
    ]
  }
  '

```

## 导出作品


```bash
# 创建新作品
curl -X GET "$HOST/writer/book/${BOOK_ID}/content" -H "Authorization: Bearer $TOKEN"
```