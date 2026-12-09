package main
import("testing";"time";"os";"path/filepath")
func TestMaintenanceConfig(t *testing.T){
 m,e:=openMaintenance(t.TempDir());if e!=nil{t.Fatal(e)}
 if e=m.update(maintenanceConfig{BackupHours:1,Keep:3});e==nil{t.Fatal("invalid interval")}
 if e=m.update(maintenanceConfig{AlertURL:"https://example.test/alerts",BackupHours:24,Keep:3});e!=nil{t.Fatal(e)}
 if len(m.get().AlertSecret)<32{t.Fatal("secret missing")};if _,ok:=m.public()["alert_secret"];ok{t.Fatal("secret disclosed")}
 if e=m.update(maintenanceConfig{AlertURL:"https://example.test/alerts,https://example.test/other",Keep:3});e==nil{t.Fatal("multiple URLs accepted")}
 name:=time.Now().UTC().Format("20060102T150405Z")+"-0123456789abcdef.db";if !snapshotName.MatchString(name)||snapshotName.MatchString("../"+name){t.Fatal("unsafe name")}
 dir:=m.backupDir("default");if e=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)};if e=os.WriteFile(filepath.Join(dir,name),[]byte("fixture"),0600);e!=nil{t.Fatal(e)};items,e:=m.list("default");if e!=nil||len(items)!=1{t.Fatal(items,e)}
}
