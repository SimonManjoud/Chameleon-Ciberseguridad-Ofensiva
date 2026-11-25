# diagnostico-vampi.ps1
$base = "http://127.0.0.1:5000"

Write-Host "`n=== DIAGNÓSTICO VAmPI ===" -ForegroundColor Cyan

# 1. Verificar que el contenedor responde
try {
    $r = Invoke-WebRequest -Uri "$base/" -Method GET -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] VAmPI responde: $($r.StatusCode)" -ForegroundColor Green
} catch {
    Write-Host "[ERROR] VAmPI no responde: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Ejecuta: docker compose up -d" -ForegroundColor Yellow
    exit 1
}

# 2. Verificar endpoint _debug (solo funciona en modo vulnerable)
try {
    $r = Invoke-WebRequest -Uri "$base/users/v1/_debug" -Method GET -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] /users/v1/_debug responde: $($r.StatusCode)" -ForegroundColor Green
    Write-Host "     Contenido: $($r.Content.Substring(0, [Math]::Min(100, $r.Content.Length)))..." -ForegroundColor Gray
} catch {
    Write-Host "[INFO] /users/v1/_debug devolvió: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Yellow
}

# 3. Verificar registro de usuario (PUT /users/v1/{username})
Write-Host "`n=== PROBANDO REGISTRO ===" -ForegroundColor Cyan
$testUser = "diag_$(Get-Random -Maximum 9999)"
$body = @{ password = "diagpass123"; email = "diag@test.com" } | ConvertTo-Json -Compress

try {
    $r = Invoke-WebRequest -Uri "$base/users/v1/$testUser" -Method PUT -Body $body -ContentType "application/json" -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] Usuario '$testUser' creado: $($r.StatusCode)" -ForegroundColor Green
    Write-Host "     Respuesta: $($r.Content)" -ForegroundColor Gray
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    Write-Host "[INFO] Registro devolvió: $statusCode" -ForegroundColor Yellow
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $errBody = $reader.ReadToEnd()
        Write-Host "     Cuerpo: $errBody" -ForegroundColor Gray
    }
}

Write-Host "`n=== DIAGNÓSTICO COMPLETADO ===" -ForegroundColor Cyan