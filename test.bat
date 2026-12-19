@echo off
title Go Mock Signal Generator

set PORT=8080
set URL=http://localhost:%PORT%/api/items

:loop
echo ========================================
echo  Enter signal payload (name):
echo  - Press [Enter] : Send random signal
echo  - Type 'q'      : Quit
echo ========================================
set "INPUT="
set /p "INPUT=Input: "

if /i "%INPUT%"=="q" exit

if "%INPUT%"=="" (
    set /a VAL=%RANDOM% %% 100
    call set "PAYLOAD=Sensor_Signal_%%VAL%%"
) else (
    set "PAYLOAD=%INPUT%"
)

echo.
echo [%TIME%] POST to %URL%
echo Payload: {"name": "%PAYLOAD%"}

curl -s -X POST "%URL%" ^
  -H "Content-Type: application/json" ^
  -d "{\"name\": \"%PAYLOAD%\"}"

echo.
echo ----------------------------------------
echo.
goto loop