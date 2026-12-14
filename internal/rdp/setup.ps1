param([string]$ParamsFile)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$p = Get-Content -Raw -LiteralPath $ParamsFile | ConvertFrom-Json
Remove-Item -LiteralPath $ParamsFile -Force
$script:reboot = $false

function Step($id, $state, $detail = '') {
  $line = @{ step = $id; state = $state; detail = "$detail" } | ConvertTo-Json -Compress
  Add-Content -LiteralPath $p.log -Value $line -Encoding UTF8
}

function Run($id, [scriptblock]$body) {
  Step $id 'running'
  try {
    $r = & $body | Select-Object -Last 1
    if ($r -eq 'skipped') { Step $id 'skipped' } else { Step $id 'done' }
  } catch {
    Step $id 'failed' $_.Exception.Message
    exit 1
  }
}

function Ensure-Key($path) {
  if (-not (Test-Path $path)) { New-Item -Path $path | Out-Null }
}

function Allow-Saved($list) {
  $base = 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\CredentialsDelegation'
  Ensure-Key $base
  New-ItemProperty -Path $base -Name $list -PropertyType DWord -Value 1 -Force | Out-Null
  $concat = if ($list -eq 'AllowSavedCredentials') { 'ConcatenateDefaults_AllowSaved' } else { 'ConcatenateDefaults_AllowSavedNTLMOnly' }
  New-ItemProperty -Path $base -Name $concat -PropertyType DWord -Value 1 -Force | Out-Null
  $key = "$base\$list"
  Ensure-Key $key
  $values = (Get-Item $key).Property | ForEach-Object { (Get-ItemProperty $key).$_ }
  if ($values -contains "TERMSRV/$($p.host)") { return $false }
  $n = 1
  while ((Get-Item $key).Property -contains "$n") { $n++ }
  New-ItemProperty -Path $key -Name "$n" -PropertyType String -Value "TERMSRV/$($p.host)" | Out-Null
  return $true
}

$termKey = 'HKLM:\SYSTEM\CurrentControlSet\Services\TermService\Parameters'
$umKey = 'HKLM:\SYSTEM\CurrentControlSet\Services\UmRdpService\Parameters'
$wrapDir = Join-Path $env:ProgramFiles 'RDP Wrapper'
$hook = Join-Path $env:ProgramData 'Microsoft\Windows\Start Menu\Programs\StartUp\Latte Remote Desktop.cmd'
$isHome = (Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion').EditionID -like 'Core*'

if ($p.mode -eq 'remove') {
  Run 'termwrap-remove' {
    New-ItemProperty -Path $termKey -Name ServiceDll -PropertyType ExpandString -Value '%SystemRoot%\System32\termsrv.dll' -Force | Out-Null
    if ((Get-ItemProperty $umKey).ServiceDll -like '*UmWrap.dll') {
      New-ItemProperty -Path $umKey -Name ServiceDll -PropertyType ExpandString -Value '%SystemRoot%\System32\umrdp.dll' -Force | Out-Null
    }
    if (Test-Path $hook) { Remove-Item -LiteralPath $hook -Force }
    $script:reboot = $true
  }
  Step 'finished' 'reboot'
  exit 0
}

Run 'windows' {
  if (-not [Environment]::Is64BitOperatingSystem) { throw "TermWrap needs 64-bit Windows." }
  'skipped'
}

Run 'vcredist' {
  $k = Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64' -ErrorAction SilentlyContinue
  if ($k -and $k.Installed -eq 1) { return 'skipped' }
  $exe = Join-Path $env:TEMP 'latte_vc_redist.x64.exe'
  Invoke-WebRequest -UseBasicParsing -Uri 'https://aka.ms/vs/17/release/vc_redist.x64.exe' -OutFile $exe
  $proc = Start-Process -FilePath $exe -ArgumentList '/install', '/quiet', '/norestart' -Wait -PassThru
  Remove-Item -LiteralPath $exe -Force -ErrorAction SilentlyContinue
  if ($proc.ExitCode -notin 0, 1638, 3010) { throw "The Visual C++ installer stopped with code $($proc.ExitCode)." }
  if ($proc.ExitCode -eq 3010) { $script:reboot = $true }
}

Run 'termwrap' {
  $need = @('TermWrap.dll', 'Zydis.dll')
  if ($isHome) { $need += 'UmWrap.dll' }
  $term = (Get-ItemProperty $termKey).ServiceDll
  if ($term -like '*\rdpwrap.dll') { return 'skipped' }
  $um = (Get-ItemProperty $umKey -ErrorAction SilentlyContinue).ServiceDll
  $installed = $term -like '*\RDP Wrapper\TermWrap.dll' -and (-not $isHome -or $um -like '*\RDP Wrapper\UmWrap.dll')
  $files = ($need | Where-Object { -not (Test-Path (Join-Path $wrapDir $_)) }).Count -eq 0
  if ($installed -and $files) { return 'skipped' }

  $zip = Join-Path $env:TEMP 'latte_TermWrap-0.7.zip'
  $out = Join-Path $env:TEMP 'latte_TermWrap'
  Invoke-WebRequest -UseBasicParsing -Uri 'https://github.com/llccd/TermWrap/releases/download/v0.7/TermWrap-0.7.zip' -OutFile $zip
  $hash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash
  if ($hash -ne '096CC075E4D2EBBF2587F19D5E9A3003181E1D3AE44C514E0532BA222F82AFC4') {
    Remove-Item -LiteralPath $zip -Force
    throw "The TermWrap download doesn't match the known release, so Latte didn't install it."
  }
  if (Test-Path $out) { Remove-Item -LiteralPath $out -Recurse -Force }
  Expand-Archive -LiteralPath $zip -DestinationPath $out
  Remove-Item -LiteralPath $zip -Force
  if (-not (Test-Path $wrapDir)) { New-Item -ItemType Directory -Path $wrapDir | Out-Null }
  foreach ($f in $need) {
    $dest = Join-Path $wrapDir $f
    if (-not (Test-Path $dest)) { Copy-Item -LiteralPath (Join-Path $out "x64\$f") -Destination $dest }
  }
  Remove-Item -LiteralPath $out -Recurse -Force
  Start-Sleep -Seconds 2
  foreach ($f in $need) {
    if (-not (Test-Path (Join-Path $wrapDir $f))) {
      throw "$f disappeared from $wrapDir right after copying. Windows Security or your antivirus probably removed it."
    }
  }
  New-ItemProperty -Path $termKey -Name ServiceDll -PropertyType ExpandString -Value '%ProgramFiles%\RDP Wrapper\TermWrap.dll' -Force | Out-Null
  if ($isHome) {
    New-ItemProperty -Path $umKey -Name ServiceDll -PropertyType ExpandString -Value '%ProgramFiles%\RDP Wrapper\UmWrap.dll' -Force | Out-Null
  }
  $script:reboot = $true
}

Run 'rdp' {
  $ts = 'HKLM:\SYSTEM\CurrentControlSet\Control\Terminal Server'
  if ((Get-ItemProperty $ts).fDenyTSConnections -eq 0) { return 'skipped' }
  New-ItemProperty -Path $ts -Name fDenyTSConnections -PropertyType DWord -Value 0 -Force | Out-Null
}

Run 'savedlogin' {
  $a = Allow-Saved 'AllowSavedCredentials'
  $b = Allow-Saved 'AllowSavedCredentialsWhenNTLMOnly'
  if (-not ($a -or $b)) { return 'skipped' }
}

Run 'account' {
  $name = $p.account
  if ($p.mode -eq 'new') {
    if (Get-LocalUser -Name $name -ErrorAction SilentlyContinue) {
      throw "There's already an account called $name. Pick another name, or choose 'Use an account I already have'."
    }
    $secure = ConvertTo-SecureString $p.password -AsPlainText -Force
    New-LocalUser -Name $name -Password $secure -PasswordNeverExpires -AccountNeverExpires -FullName 'Latte macro' -Description 'Runs Latte in Remote Desktop' | Out-Null
    Add-LocalGroupMember -SID 'S-1-5-32-545' -Member $name
  }
  if (-not (Get-LocalGroup -SID 'S-1-5-32-555' -ErrorAction SilentlyContinue)) { if ($p.mode -ne 'new') { return 'skipped' } else { return } }
  $rdpUsers = Get-LocalGroupMember -SID 'S-1-5-32-555' -ErrorAction SilentlyContinue | ForEach-Object { $_.Name.Split('\')[-1] }
  $admins = Get-LocalGroupMember -SID 'S-1-5-32-544' -ErrorAction SilentlyContinue | ForEach-Object { $_.Name.Split('\')[-1] }
  $short = $name.Split('\')[-1]
  if ($rdpUsers -contains $short -or $admins -contains $short) { if ($p.mode -ne 'new') { return 'skipped' } else { return } }
  try {
    Add-LocalGroupMember -SID 'S-1-5-32-555' -Member $name
  } catch [Microsoft.PowerShell.Commands.PrincipalNotFoundException] {
    throw "Windows has no account called $name on this PC."
  }
}

Run 'logon' {
  Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Security.Principal;
public static class LatteLsa {
  [StructLayout(LayoutKind.Sequential)] struct US { public ushort Length; public ushort MaximumLength; public IntPtr Buffer; }
  [StructLayout(LayoutKind.Sequential)] struct OA { public int Length; public IntPtr Root; public IntPtr Name; public int Attributes; public IntPtr Sd; public IntPtr Qos; }
  [DllImport("advapi32.dll")] static extern uint LsaOpenPolicy(IntPtr system, ref OA attr, int access, out IntPtr handle);
  [DllImport("advapi32.dll")] static extern uint LsaAddAccountRights(IntPtr h, byte[] sid, US[] rights, int count);
  [DllImport("advapi32.dll")] static extern uint LsaRemoveAccountRights(IntPtr h, byte[] sid, bool all, US[] rights, int count);
  [DllImport("advapi32.dll")] static extern uint LsaEnumerateAccountRights(IntPtr h, byte[] sid, out IntPtr rights, out int count);
  [DllImport("advapi32.dll")] static extern uint LsaEnumerateAccountsWithUserRight(IntPtr h, US[] right, out IntPtr buf, out int count);
  [DllImport("advapi32.dll")] static extern uint LsaFreeMemory(IntPtr p);
  [DllImport("advapi32.dll")] static extern uint LsaClose(IntPtr h);
  [DllImport("advapi32.dll")] static extern int LsaNtStatusToWinError(uint s);
  const uint NotFound = 0xC0000034;
  const uint NoMore = 0x8000001A;

  static US Str(string s) {
    return new US { Buffer = Marshal.StringToHGlobalUni(s), Length = (ushort)(s.Length * 2), MaximumLength = (ushort)(s.Length * 2 + 2) };
  }
  static void Check(uint st, string what) {
    if (st != 0) throw new Exception(what + " failed: " + new System.ComponentModel.Win32Exception(LsaNtStatusToWinError(st)).Message);
  }
  static IntPtr Open() {
    var oa = new OA(); oa.Length = Marshal.SizeOf(typeof(OA));
    IntPtr h; Check(LsaOpenPolicy(IntPtr.Zero, ref oa, 0x000F0FFF, out h), "Opening the security policy");
    return h;
  }
  static byte[] Bytes(SecurityIdentifier sid) { var b = new byte[sid.BinaryLength]; sid.GetBinaryForm(b, 0); return b; }

  public static bool Has(SecurityIdentifier sid, string right) {
    IntPtr h = Open();
    try {
      IntPtr buf; int n;
      uint st = LsaEnumerateAccountRights(h, Bytes(sid), out buf, out n);
      if (st == NotFound) return false;
      Check(st, "Reading the account's rights");
      try {
        int size = Marshal.SizeOf(typeof(US));
        for (int i = 0; i < n; i++) {
          var u = (US)Marshal.PtrToStructure(new IntPtr(buf.ToInt64() + i * size), typeof(US));
          if (Marshal.PtrToStringUni(u.Buffer, u.Length / 2) == right) return true;
        }
        return false;
      } finally { LsaFreeMemory(buf); }
    } finally { LsaClose(h); }
  }
  public static void Add(SecurityIdentifier sid, string right) {
    IntPtr h = Open();
    try { Check(LsaAddAccountRights(h, Bytes(sid), new[] { Str(right) }, 1), "Granting " + right); } finally { LsaClose(h); }
  }
  public static void Remove(SecurityIdentifier sid, string right) {
    IntPtr h = Open();
    try { Check(LsaRemoveAccountRights(h, Bytes(sid), false, new[] { Str(right) }, 1), "Removing " + right); } finally { LsaClose(h); }
  }
  public static List<SecurityIdentifier> Holders(string right) {
    var list = new List<SecurityIdentifier>();
    IntPtr h = Open();
    try {
      IntPtr buf; int n;
      uint st = LsaEnumerateAccountsWithUserRight(h, new[] { Str(right) }, out buf, out n);
      if (st == NoMore || st == NotFound) return list;
      Check(st, "Reading who has " + right);
      try {
        for (int i = 0; i < n; i++) list.Add(new SecurityIdentifier(Marshal.ReadIntPtr(buf, i * IntPtr.Size)));
      } finally { LsaFreeMemory(buf); }
    } finally { LsaClose(h); }
    return list;
  }
}
'@
  $sid = (New-Object Security.Principal.NTAccount($p.account)).Translate([Security.Principal.SecurityIdentifier])
  $changed = $false
  $deny = [LatteLsa]::Holders('SeDenyRemoteInteractiveLogonRight')
  if ($deny -contains $sid) {
    [LatteLsa]::Remove($sid, 'SeDenyRemoteInteractiveLogonRight')
    $changed = $true
  }
  $groups = @('S-1-1-0', 'S-1-5-11', 'S-1-5-113', 'S-1-5-32-545', 'S-1-5-32-555', 'S-1-2-0', 'S-1-5-4')
  $blocking = $deny | Where-Object { $groups -contains $_.Value } | ForEach-Object {
    $g = $_
    try { $g.Translate([Security.Principal.NTAccount]).Value } catch { $g.Value }
  }
  if ($blocking) {
    throw "Windows' security policy blocks Remote Desktop sign-in for $($blocking -join ', '), which includes $($p.account). Open Local Security Policy (secpol.msc) > Local Policies > User Rights Assignment > 'Deny log on through Remote Desktop Services', remove $($blocking -join ', '), then run setup again."
  }
  if (-not [LatteLsa]::Has($sid, 'SeRemoteInteractiveLogonRight')) {
    [LatteLsa]::Add($sid, 'SeRemoteInteractiveLogonRight')
    $changed = $true
  }
  if (-not $changed) { 'skipped' }
}

Run 'hook' {
  $dir = $p.latteDir
  $body = "@echo off`r`nif /i not `"%SESSIONNAME:~0,7%`"==`"RDP-Tcp`" exit /b`r`ncd /d `"$dir`"`r`nstart `"`" `"$dir\latte.exe`" --agent`r`n"
  Set-Content -LiteralPath $hook -Value $body -Encoding ASCII -NoNewline
  $who = $p.account
  & icacls.exe $dir /grant "${who}:(OI)(CI)RX" | Out-Null
  if ($LASTEXITCODE -ne 0) { Step 'folder' 'failed' "Couldn't let $who read the Latte folder. If Latte won't start in the session, move the Latte folder somewhere both accounts can read, like C:\Latte." }
}

if ($script:reboot) { Step 'finished' 'reboot' } else { Step 'finished' 'done' }
exit 0
