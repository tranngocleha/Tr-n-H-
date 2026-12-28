# Thu thập thông tin lỗi LanAdmin trên máy này. Chỉ đọc, không thay đổi gì.
$report = Join-Path $PSScriptRoot "ket-qua-kiem-tra.txt"
$out = New-Object System.Collections.Generic.List[string]

function Section($title, [scriptblock]$body) {
    $out.Add("")
    $out.Add("=== $title ===")
    try {
        $text = (& $body | Out-String -Width 160).Trim()
        if (-not $text) { $text = "(không có)" }
        $out.Add($text)
    } catch { $out.Add("Không kiểm tra được: $($_.Exception.Message)") }
}

Section "Máy" {
    $os = Get-CimInstance Win32_OperatingSystem
    "$($os.Caption) $($os.Version) $($os.OSArchitecture)"
    $admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole("Administrator")
    "Chạy bằng quyền Administrator: $admin"
}
Section "Smart App Control (1 = đang bật, sẽ chặn exe chưa ký số)" {
    (Get-ItemProperty "HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy" -ErrorAction Stop).VerifiedAndReputablePolicyState
}
Section "File exe cạnh công cụ này" {
    Get-ChildItem $PSScriptRoot -Filter "LanAdmin*.exe" | ForEach-Object {
        $blocked = [bool](Get-Item $_.FullName -Stream Zone.Identifier -ErrorAction SilentlyContinue)
        "$($_.Name)  $($_.Length) byte  bị đánh dấu tải từ mạng: $blocked"
    }
}
Section "Bản đã cài cố định" {
    Get-ChildItem "$env:ProgramFiles\LanAdmin" -ErrorAction SilentlyContinue | Select-Object Name, Length, LastWriteTime
}
Section "Tiến trình đang chạy" {
    Get-Process LanAdmin* -ErrorAction SilentlyContinue | Select-Object ProcessName, Id, SessionId, StartTime, Path
}
Section "Cổng đang mở (cần 47800 và 47802)" {
    Get-NetTCPConnection -State Listen -ErrorAction Stop | Where-Object { $_.LocalPort -in 47800, 47802 } |
        Select-Object LocalAddress, LocalPort, OwningProcess
}
Section "Tác vụ LanAdmin Blocker" { schtasks /query /tn "LanAdmin Blocker" /v /fo list 2>&1 }
Section "Mạng" {
    Get-NetConnectionProfile | Select-Object InterfaceAlias, NetworkCategory
    Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.IPAddress -notlike "127.*" } | Select-Object InterfaceAlias, IPAddress
}
Section "Luật tường lửa LanAdmin" {
    Get-NetFirewallRule -ErrorAction Stop | Where-Object { $_.DisplayName -like "*LanAdmin*" } |
        Select-Object DisplayName, Enabled, Direction, Action, Profile
}
Section "Lỗi chương trình trong 7 ngày" {
    Get-WinEvent -FilterHashtable @{ LogName = "Application"; ProviderName = ".NET Runtime", "Application Error"; StartTime = (Get-Date).AddDays(-7) } -ErrorAction SilentlyContinue |
        Where-Object { $_.Message -match "LanAdmin" } | Select-Object -First 5 |
        ForEach-Object { "$($_.TimeCreated) $($_.ProviderName)"; ($_.Message -split "`n" | Select-Object -First 15) -join "`n" }
}
Section "Phần mềm diệt virus" {
    Get-CimInstance -Namespace root/SecurityCenter2 -ClassName AntiVirusProduct -ErrorAction Stop | Select-Object displayName
    Get-MpThreatDetection -ErrorAction SilentlyContinue | Where-Object { "$($_.Resources)" -match "LanAdmin" } |
        Select-Object -First 5 InitialDetectionTime, Resources
}

# Không để tên tài khoản Windows lọt vào file gửi đi.
$text = ($out -join "`r`n") -replace '(?i)([A-Z]:\\Users\\)[^\\\r\n]+', '$1***'
[IO.File]::WriteAllText($report, $text, (New-Object Text.UTF8Encoding $true))
Write-Host "Đã ghi kết quả vào: $report"
