# 数据库初始化脚本 (Windows PowerShell)
# 使用方法: .\init_db.ps1

param(
    [string]$DBPath = "..\data\matching.db"
)

Write-Host "开始初始化数据库..." -ForegroundColor Green

# 删除已存在的数据库文件
if (Test-Path $DBPath) {
    Remove-Item $DBPath
    Write-Host "已删除旧数据库文件" -ForegroundColor Yellow
}

# 执行 init.sql 创建表结构
Write-Host "创建表结构..." -ForegroundColor Cyan
sqlite3 $DBPath < ..\db\init.sql

if ($LASTEXITCODE -eq 0) {
    Write-Host "数据库初始化成功: $DBPath" -ForegroundColor Green
} else {
    Write-Host "数据库初始化失败!" -ForegroundColor Red
    exit 1
}

# 执行 seed_data.sql 填充示例数据
$seedFile = ".\seed_data.sql"
if (Test-Path $seedFile) {
    Write-Host "填充示例数据..." -ForegroundColor Cyan
    sqlite3 $DBPath < $seedFile
    if ($LASTEXITCODE -eq 0) {
        Write-Host "示例数据填充成功" -ForegroundColor Green
    }
}

Write-Host "数据库初始化完成!" -ForegroundColor Green