//go:build unix

package main

import (
 "os"
 "path/filepath"
 "golang.org/x/sys/unix"
)
func lockDataDirectory(dir string)(*os.File,error){
 f,e:=os.OpenFile(filepath.Join(dir,".gramrift.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 if e=unix.Flock(int(f.Fd()),unix.LOCK_EX|unix.LOCK_NB);e!=nil{f.Close();return nil,e}
 return f,nil
}
