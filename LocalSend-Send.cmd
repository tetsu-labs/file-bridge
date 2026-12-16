@echo off
cd /d "%~dp0"
echo HTTPS is the default. Verify receiver fingerprint separately.
echo Example: iPhoneFileBridge.exe -localsend-send 192.168.1.20:53317 -localsend-pin 123456 -localsend-fingerprint SHA256_HEX "C:\Users\YourName\test.txt"
echo Legacy HTTP requires explicit -localsend-http. No automatic fallback.
pause
