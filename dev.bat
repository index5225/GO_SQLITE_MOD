@echo off

chcp 65001 > nul

cd /d "C:\Users\index\OneDrive\文件\GitHub\GO_SQLITE_MOD"
go run main.go -dev

rem 程式執行完畢或報錯時暫停視窗，避免視窗瞬間閃退導致看不到結果。
pause