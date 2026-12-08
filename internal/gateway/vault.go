package gateway

import (
 "crypto/aes"
 "crypto/cipher"
 "crypto/rand"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// The local key protects the exported session file, not a compromised OS user
// or a complete copy of the data directory. Chromium retains its own profile.
func sessionKey(dir string)([]byte,error){
 p:=filepath.Join(dir,"session.key")
 b,e:=os.ReadFile(p);if e==nil{if len(b)!=32{return nil,errors.New("invalid local session key")};return b,nil}
 if !os.IsNotExist(e){return nil,e}
 b=make([]byte,32);if _,e=rand.Read(b);e!=nil{return nil,e}
 file,e:=os.OpenFile(p,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return nil,e}
 if _,e=file.Write(b);e!=nil{file.Close();return nil,e};if e=file.Sync();e!=nil{file.Close();return nil,e};return b,file.Close()
}
func seal(dir string,s instagram.Session)error{
 key,e:=sessionKey(dir);if e!=nil{return e}
 block,e:=aes.NewCipher(key);if e!=nil{return e}
 a,e:=cipher.NewGCM(block);if e!=nil{return e}
 b,e:=json.Marshal(s);if e!=nil{return e}
 nonce:=make([]byte,a.NonceSize());if _,e=rand.Read(nonce);e!=nil{return e}
 data:=a.Seal(nonce,nonce,b,[]byte("GramRift session v1"))
 tmp,e:=os.CreateTemp(dir,".session-*");if e!=nil{return e}
 name:=tmp.Name();defer os.Remove(name)
 if _,e=tmp.Write(data);e!=nil{tmp.Close();return e};if e=tmp.Sync();e!=nil{tmp.Close();return e};if e=tmp.Close();e!=nil{return e}
 if e=os.Rename(name,filepath.Join(dir,"session.enc"));e!=nil{return e}
 // Only remove legacy plaintext after the encrypted copy is durable.
 if e=os.Remove(filepath.Join(dir,"session.json"));e!=nil&&!os.IsNotExist(e){return e}
 return nil
}
func unseal(dir string)(instagram.Session,error){
 var s instagram.Session
 b,e:=os.ReadFile(filepath.Join(dir,"session.enc"))
 if os.IsNotExist(e){b,e=os.ReadFile(filepath.Join(dir,"session.json"));if e!=nil{return s,e};e=json.Unmarshal(b,&s);return s,e}
 if e!=nil{return s,e}
 key,e:=os.ReadFile(filepath.Join(dir,"session.key"));if e!=nil{return s,e}
 block,e:=aes.NewCipher(key);if e!=nil{return s,e};a,e:=cipher.NewGCM(block);if e!=nil{return s,e}
 if len(b)<a.NonceSize(){return s,errors.New("invalid encrypted session")}
 plain,e:=a.Open(nil,b[:a.NonceSize()],b[a.NonceSize():],[]byte("GramRift session v1"));if e!=nil{return s,errors.New("cannot decrypt saved session")}
 e=json.Unmarshal(plain,&s);return s,e
}
