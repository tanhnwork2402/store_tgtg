@echo off
rem Dat lai mat khau tai khoan admin goc ve mat khau ghi trong config.json (muc bootstrap.admin_password).
cd /d "%~dp0"
echo ============================================================
echo  DAT LAI MAT KHAU ADMIN GOC
echo  Mat khau se tro ve gia tri "admin_password" trong file config.json.
echo  Dang nhap xong he thong se bat doi mat khau moi.
echo ============================================================
echo Nhan phim bat ky de tiep tuc, hoac dong cua so nay de huy.
pause >nul
tgtg-sales.exe --reset-admin
