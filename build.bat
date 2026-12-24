@echo off
rem Build the cobc compiler and compile all example programs.
setlocal
cd /d "%~dp0"

echo == Building cobc.exe ==
go build -o cobc.exe ./cmd/cobc || exit /b 1

echo.
echo == Compiling examples ==
for %%f in (examples\*.cob) do (
    echo   %%f
    cobc.exe "%%f" || exit /b 1
)

echo.
echo Done. Executables written next to the sources in examples\
endlocal
