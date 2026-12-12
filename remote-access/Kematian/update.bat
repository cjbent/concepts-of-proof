::its worth noting this script can be used to ONLY pull new updates from the repo, only when you use it in the cli as 'update.bat "mycommitmessage"' does it post changes aswell.

@echo off
setlocal enabledelayedexpansion

if "%~1" == "" (
    echo [INFO] No commit message provided. Running a quick sync pull...
    echo [1/1] Pulling latest remote changes to stay synced...
    git pull
    if !errorlevel! neq 0 (
        echo [FAIL] Pull encountered an issue. Resolve manually.
        pause
        exit /b !errorlevel!
    )
    echo [SUCCESS] Pulled latest updates successfully!
    pause
    exit /b 0
)

set "COMMIT_MSG=%~1"

::add directory as update target
echo [1/4] Staging changes...
git add .
if %errorlevel% neq 0 (
    echo [FAIL] Failed to stage files.
    pause
    exit /b %errorlevel%
)

::commit message (update logs)
echo [2/4] Committing changes with message: "!COMMIT_MSG!"
git commit -m "!COMMIT_MSG!"
if %errorlevel% neq 0 (
    echo [INFO] Nothing to commit or commit failed. Moving to sync phase...
)

::make sure the files you didnt update are synced so you dont reset the other contributors progress
echo [3/4] Pulling latest remote changes to stay synced...
git pull
if %errorlevel% neq 0 (
    echo [WARN] Pull encountered an issue or conflict. Resolve manually before pushing.
    pause
    exit /b %errorlevel%
)

::push the update obviously
echo [4/4] Pushing your updates to GitHub...
git push
if %errorlevel% neq 0 (
    echo [FAIL] Push failed.
    pause
    exit /b %errorlevel%
)

echo [SUCCESS] Workspace folder successfully synced with GitHub!
pause