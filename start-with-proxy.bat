@echo off
chcp 65001 >nul
echo ========================================
echo   Cursor2API Go - 使用代理启动
echo ========================================
echo.

REM 配置代理（修改为你的代理地址）
REM 例如：set HTTP_PROXY=http://127.0.0.1:7890
REM 例如：set HTTPS_PROXY=http://127.0.0.1:7890

echo [配置] 请设置你的代理地址
echo.
echo 常见代理端口：
echo   - Clash: 7890
echo   - V2Ray: 10809
echo   - SSR: 1080
echo.

set /p PROXY_PORT="请输入代理端口 (例如 7890): "

if "%PROXY_PORT%"=="" (
    echo [错误] 未输入代理端口
    pause
    exit /b 1
)

set HTTP_PROXY=http://127.0.0.1:%PROXY_PORT%
set HTTPS_PROXY=http://127.0.0.1:%PROXY_PORT%

echo.
echo [信息] 代理配置:
echo   HTTP_PROXY=%HTTP_PROXY%
echo   HTTPS_PROXY=%HTTPS_PROXY%
echo.

echo [测试] 测试代理连接...
curl -I https://cursor.com --connect-timeout 5 --proxy %HTTP_PROXY% 2>nul | findstr "HTTP" >nul
if errorlevel 1 (
    echo [错误] 代理连接失败，请检查：
    echo   1. 代理软件是否运行
    echo   2. 代理端口是否正确
    echo   3. 代理是否允许访问 cursor.com
    echo.
    pause
    exit /b 1
) else (
    echo [成功] 代理连接正常
    echo.
)

echo [启动] 正在启动服务...
echo.

go run main.go

pause
