//go:build windows

package main

import (
 "syscall"
 "unsafe"
)

var kernelMetrics=syscall.NewLazyDLL("kernel32.dll")
var diskFreeProc=kernelMetrics.NewProc("GetDiskFreeSpaceExW")
var memoryProc=kernelMetrics.NewProc("GlobalMemoryStatusEx")
type memoryStatus struct{
 Length uint32
 Load uint32
 TotalPhysical uint64
 AvailablePhysical uint64
 TotalPageFile uint64
 AvailablePageFile uint64
 TotalVirtual uint64
 AvailableVirtual uint64
 AvailableExtendedVirtual uint64
}
func platformMetrics(dir string)map[string]any{
 out:=map[string]any{}
 if p,e:=syscall.UTF16PtrFromString(dir);e==nil&&diskFreeProc.Find()==nil{
  var available,total,free uint64
  ok,_,_:=diskFreeProc.Call(uintptr(unsafe.Pointer(p)),uintptr(unsafe.Pointer(&available)),uintptr(unsafe.Pointer(&total)),uintptr(unsafe.Pointer(&free)))
  if ok!=0{out["disk_total_bytes"]=total;out["disk_available_bytes"]=available}
 }
 if memoryProc.Find()==nil{
  v:=memoryStatus{Length:uint32(unsafe.Sizeof(memoryStatus{}))}
  ok,_,_:=memoryProc.Call(uintptr(unsafe.Pointer(&v)))
  if ok!=0{out["system_memory_bytes"]=v.TotalPhysical;out["system_memory_available_bytes"]=v.AvailablePhysical}
 }
 return out
}
