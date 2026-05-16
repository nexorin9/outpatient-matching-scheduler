#!/bin/bash
# 数据库初始化脚本 (Linux/Mac)
# 使用方法: ./init_db.sh [db_path]

DB_PATH="${1:-../data/matching.db}"

echo "开始初始化数据库..."

# 删除已存在的数据库文件
if [ -f "$DB_PATH" ]; then
    rm "$DB_PATH"
    echo "已删除旧数据库文件"
fi

# 执行 init.sql 创建表结构
echo "创建表结构..."
sqlite3 "$DB_PATH" < ../db/init.sql

if [ $? -eq 0 ]; then
    echo "数据库初始化成功: $DB_PATH"
else
    echo "数据库初始化失败!"
    exit 1
fi

# 执行 seed_data.sql 填充示例数据
SEED_FILE="./seed_data.sql"
if [ -f "$SEED_FILE" ]; then
    echo "填充示例数据..."
    sqlite3 "$DB_PATH" < "$SEED_FILE"
    if [ $? -eq 0 ]; then
        echo "示例数据填充成功"
    fi
fi

echo "数据库初始化完成!"