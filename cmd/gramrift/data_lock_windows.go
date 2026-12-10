//go:build windows

package main

import (
 "os"
 "path/filepath"
 "golang.org/x/sys/windows"
)
func lockDataDirectory(dir string)(*os.File,error){
 f,e:=os.OpenFile(filepath.Join(dir,".gramrift.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 var overlapped windows.Overlapped
 if e=windows.LockFileEx(windows.Handle(f.Fd()),windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,0,1,0,&overlapped);e!=nil{f.Close();return nil,e}
 return f,nil
}
