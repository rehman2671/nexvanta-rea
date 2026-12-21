//go:build windows

package thermal

import (
 "bytes"
 "context"
 "errors"
 "os/exec"
 "path/filepath"
 "syscall"
 "time"
 "unsafe"
)

const query = `$ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; [Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); function Temp($v){if($null -ne $v -and $v -ge 2332 -and $v -le 4232){return [uint32]$v}; return $null}; $zs=@(CimCmdlets\Get-CimInstance -Namespace 'root/wmi' -ClassName MSAcpi_ThermalZoneTemperature -Property Active,CurrentTemperature,PassiveTripPoint,CriticalTripPoint | Microsoft.PowerShell.Utility\Select-Object -First 17); $rows=@(); foreach($z in $zs){$a=$null; if($null -ne $z.Active){$a=[bool]$z.Active}; $rows+=@{active=$a;current_deci_k=(Temp $z.CurrentTemperature);passive_deci_k=(Temp $z.PassiveTripPoint);critical_deci_k=(Temp $z.CriticalTripPoint)}}; Microsoft.PowerShell.Utility\ConvertTo-Json -InputObject @($rows) -Compress`

type boundedOutput struct{b bytes.Buffer}
func(o *boundedOutput)Write(p []byte)(int,error){if len(p)>MaxBytes-o.b.Len(){return 0,errors.New("thermal output exceeds limit")};return o.b.Write(p)}

// Collect uses only a fixed read-only query and does not emit instance names.
func Collect()([]Reading,bool,error){
 p:=syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")
 b:=make([]uint16,32768)
 n,_,_:=p.Call(uintptr(unsafe.Pointer(&b[0])),uintptr(len(b)))
 if n==0||n>=uintptr(len(b)){return nil,false,errors.New("system directory unavailable")}
 dir:=syscall.UTF16ToString(b[:n])
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,filepath.Join(dir,"WindowsPowerShell","v1.0","powershell.exe"),"-NoLogo","-NoProfile","-NonInteractive","-Command",query)
 var output boundedOutput;cmd.Stdout=&output
 if cmd.Run()!=nil{return nil,false,errors.New("ACPI thermal provider unavailable")}
 return Parse(output.b.Bytes())
}
