//go:build windows

package main

import (
 "context"
 "errors"
 "os/exec"
 "path/filepath"
 "time"
)

// Fixed, read-only Storage module query. Never serialize disk objects,
// identifiers or exception messages. Null counters mean unavailable.
const storageHealthQuery = `$ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; [Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); $ds=@(Storage\Get-PhysicalDisk | Microsoft.PowerShell.Utility\Select-Object -First 17); $rows=@(); foreach($d in $ds){$h='unknown'; switch([string]$d.HealthStatus){'Healthy'{$h='healthy'} '0'{$h='healthy'} 'Warning'{$h='warning'} '1'{$h='warning'} 'Unhealthy'{$h='unhealthy'} '2'{$h='unhealthy'}}; $t=$null; $w=$null; $r=$null; $x=$null; try{$cs=@($d | Storage\Get-StorageReliabilityCounter -ErrorAction Stop); if($cs.Count -eq 1){$c=$cs[0]; if($null -ne $c.Temperature -and $c.Temperature -ge 1 -and $c.Temperature -le 125){$t=[int]$c.Temperature}; if($null -ne $c.Wear -and $c.Wear -ge 0 -and $c.Wear -le 100){$w=[int]$c.Wear}; if($null -ne $c.ReadErrorsUncorrected -and $c.ReadErrorsUncorrected -ne [uint64]::MaxValue){$r=[uint64]$c.ReadErrorsUncorrected}; if($null -ne $c.WriteErrorsUncorrected -and $c.WriteErrorsUncorrected -ne [uint64]::MaxValue){$x=[uint64]$c.WriteErrorsUncorrected}}}catch{$t=$null;$w=$null;$r=$null;$x=$null}; $rows+=@{health=$h;temperature_c=$t;wear_percent=$w;read_errors_uncorrected=$r;write_errors_uncorrected=$x}}; Microsoft.PowerShell.Utility\ConvertTo-Json -InputObject @($rows) -Compress`
func collectStorageHealth()(StorageHealthSnapshot,error){
 var out StorageHealthSnapshot
 dir,e:=systemDirectory();if e!=nil{return out,e}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,filepath.Join(dir,"WindowsPowerShell","v1.0","powershell.exe"),"-NoLogo","-NoProfile","-NonInteractive","-Command",storageHealthQuery)
 var b cappedOutput;cmd.Stdout=&b
 if cmd.Run()!=nil{return out,errors.New("storage provider query unavailable")}
 out.Disks,out.Truncated,e=parseStorageReadings(b.buf.Bytes())
 if e!=nil{return StorageHealthSnapshot{},e}
 out.CollectedAt=time.Now().UTC()
 return out,nil
}
