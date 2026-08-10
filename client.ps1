# Client Menu - Run gRPC client operations
# Usage: .\client.ps1

param(
    [string]$ServerAddr = "localhost:8888"
)

$env:GRPC_CLIENT_ADDR = $ServerAddr

function Show-Menu {
    Clear-Host
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "       gRPC Client Menu" -ForegroundColor Cyan
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Server: $ServerAddr" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "1. Run Full CRUD Demo" -ForegroundColor Green
    Write-Host "2. Test Connection" -ForegroundColor Green
    Write-Host "3. Change Server Address" -ForegroundColor Yellow
    Write-Host "0. Exit" -ForegroundColor Red
    Write-Host ""
}

function Run-FullDemo {
    Write-Host "`nRunning Full CRUD Demo..." -ForegroundColor Cyan
    $env:GRPC_CLIENT_ADDR = $ServerAddr
    go run ./cmd/client
    Pause
}

function Test-Connection {
    Write-Host "`nTesting Connection to $ServerAddr..." -ForegroundColor Cyan
    $env:GRPC_CLIENT_ADDR = $ServerAddr
    
    Write-Host "`nAvailable services:" -ForegroundColor Yellow
    grpcurl -plaintext $ServerAddr list 2>$null
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "`nConnection successful!" -ForegroundColor Green
    } else {
        Write-Host "`nConnection failed! Make sure server is running." -ForegroundColor Red
        Write-Host "If server is in Docker, check: docker compose logs server" -ForegroundColor Yellow
    }
    Pause
}

do {
    Show-Menu
    $choice = Read-Host "Select an option"
    
    switch ($choice) {
        "1" { Run-FullDemo }
        "2" { Test-Connection }
        "3" { 
            $ServerAddr = Read-Host "Enter server address (e.g., localhost:8888)"
            $env:GRPC_CLIENT_ADDR = $ServerAddr
            Write-Host "Server address changed to: $ServerAddr" -ForegroundColor Green
            Start-Sleep -Seconds 1
        }
        "0" { Write-Host "Goodbye!" -ForegroundColor Cyan }
        default { 
            Write-Host "Invalid option" -ForegroundColor Red
            Start-Sleep -Seconds 1
        }
    }
} while ($choice -ne "0")
