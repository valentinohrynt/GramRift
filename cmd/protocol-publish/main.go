// Prepare a reviewed registry change; never writes to GitHub.
package main
import(
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)
func main(){
 proposal:=flag.String("proposal","","path to the reviewed JSON proposal")
 registry:=flag.String("registry",autopilot.SharedRegistryPath,"path to the checked-out registry")
 approved:=flag.Bool("approved",false,"confirm independent live validation and maintainer review")
 flag.Parse()
 if !*approved||*proposal==""{fmt.Fprintln(os.Stderr,"Review and independently test the proposal first; then supply -proposal and -approved.");os.Exit(2)}
 read:=func(path string)([]byte,error){info,e:=os.Stat(path);if e!=nil{return nil,e};if info.Size()>32*1024{return nil,fmt.Errorf("file too large")};return os.ReadFile(path)}
 a,e:=read(*registry);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 b,e:=read(*proposal);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 out,e:=autopilot.PrepareRegistryUpdate(a,b);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 tmp,e:=os.CreateTemp(filepath.Dir(*registry),".registry-*");if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 name:=tmp.Name()
 if _,e=tmp.Write(out);e==nil{e=tmp.Sync()};if closeErr:=tmp.Close();e==nil{e=closeErr}
 if e==nil{e=os.Rename(name,*registry)};_ =os.Remove(name)
 if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 fmt.Println("Registry change prepared locally. Review the diff, run tests and submit it through GitHub. Nothing was pushed.")
}
