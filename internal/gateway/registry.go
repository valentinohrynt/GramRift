package gateway
import("encoding/json";"errors";"os";"path/filepath";"github.com/valentinohrynt/GramRift/pkg/instagram")
func(g *Gateway) ProtocolRegistry()(instagram.Registry,error){
 b,e:=os.ReadFile(filepath.Join(g.dir,"protocol.json"));if os.IsNotExist(e){return instagram.DefaultProfile.Registry(),nil};if e!=nil{return instagram.Registry{},e}
 var r instagram.Registry;if e=json.Unmarshal(b,&r);e!=nil{return r,errors.New("invalid protocol registry JSON")};if _,e=r.Profile();e!=nil{return r,e};return r,nil
}
func(g *Gateway) SetRegistry(r *instagram.Registry)error{
 g.mu.Lock();defer g.mu.Unlock()
 if g.active||g.retired{return errors.New("disconnect active account before changing registry")}
 path:=filepath.Join(g.dir,"protocol.json")
 if r==nil{e:=os.Remove(path);if os.IsNotExist(e){return nil};return e}
 if _,e:=r.Profile();e!=nil{return e}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{return e}
 tmp,e:=os.CreateTemp(g.dir,".protocol-*");if e!=nil{return e};name:=tmp.Name();defer os.Remove(name)
 if _,e=tmp.Write(b);e!=nil{tmp.Close();return e};if e=tmp.Sync();e!=nil{tmp.Close();return e};if e=tmp.Close();e!=nil{return e};return os.Rename(name,path)
}
func(g *Gateway) protocolVersion()string{r,e:=g.ProtocolRegistry();if e!=nil{return "invalid-registry"};return r.Version}
func(g *Gateway) Retire()error{if !g.browserMu.TryLock(){return errors.New("browser in use; close native browser first")};defer g.browserMu.Unlock();g.mu.Lock();defer g.mu.Unlock();if g.active{return errors.New("disconnect profile first")};g.retired=true;return nil}
func(g *Gateway) Unretire(){g.mu.Lock();defer g.mu.Unlock();g.retired=false}
