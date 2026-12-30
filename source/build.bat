@echo off
rem Membuat ulang smdr-monitor.exe. Butuh Go 1.24 atau lebih baru: https://go.dev/dl/
cd /d "%~dp0"
where go >nul 2>nul || (echo Go belum terpasang. Unduh di https://go.dev/dl/ & pause & exit /b 1)
go test . || (echo Pengujian gagal, exe tidak dibuat. & pause & exit /b 1)
go build -trimpath -ldflags "-s -w -H windowsgui" -o "..\smdr-monitor.exe" . || (echo Build gagal. Pastikan aplikasi sudah ditutup lewat tombol Tutup aplikasi. & pause & exit /b 1)
echo Selesai. smdr-monitor.exe sudah diperbarui.
pause
