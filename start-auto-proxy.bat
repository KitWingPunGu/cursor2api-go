@echo off
chcp 65001 >nul
echo ========================================
echo   Cursor2API Go - 自动检测系统代理
echo ========================================
echo.

REM 检查系统代理是否启用
for /f "tokens=3" %%a in ('reg query "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyEnable 2^>nul ^| findstr ProxyEnable') do set PROXY_ENABLED=%%a

if "%PROXY_ENABLED%"=="0x1" (
    echo [检测] 系统代理已启用
    
    REM 获取代理服务器地址
    for /f "tokens=3" %%a in ('reg query "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyServer 2^>nul ^| findstr ProxyServer') do set PROXY_SERVER=%%a
    
    if not "%PROXY_SERVER%"=="" (
        echo [配置] 代理地址: %PROXY_SERVER%
        set HTTP_PROXY=http://%PROXY_SERVER%
        set HTTPS_PROXY=http://%PROXY_SERVER%
        echo [信息] 已设置环境变量
        echo   HTTP_PROXY=%HTTP_PROXY%
        echo   HTTPS_PROXY=%HTTPS_PROXY%
    ) else (
        echo [警告] 未找到代理服务器地址
    )
) else (
    echo [信息] 系统代理未启用，使用直连
)

echo.
echo [测试] 测试网络连接...
curl -I https://cursor.com --connect-timeout 5 2>nul | findstr "HTTP" >nul
if errorlevel 1 (
    echo [警告] 无法连接到 cursor.com
    echo [提示] 请确保：
    echo   1. 代理软件正在运行
    echo   2. 可以访问 https://cursor.com
    echo.
    echo 按任意键继续启动服务...
    pause >nul
) else (
    echo [成功] 网络连接正常
)

echo.
echo [启动] 正在启动服务...
echo ========================================
echo.

go run main.go

pause
