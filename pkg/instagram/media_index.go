package instagram

import (
 "encoding/json"
 "net/url"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "sync"
 "time"
)

// Persistent own-media identity hints only. No raw response, caption,
// attachment URLs, credentials, or other users' media are stored. A hint
// never authorizes a mutation; destructive operations still read live.
type mediaIndexEntry struct{Media MediaIdentity;At time.Time}
type mediaIdentityIndex struct{
 mu sync.Mutex
 path,account string
 rows map[string]mediaIndexEntry
}
const mediaIndexLimit=2000
func openMediaIdentityIndex(dir,account string)*mediaIdentityIndex{
 if !ValidThreadID(account){return nil}
 m:=&mediaIdentityIndex{path:filepath.Join(dir,"media-identity-"+account+".json"),account:account,rows:map[string]mediaIndexEntry{}}
 f,e:=os.Open(m.path);if e!=nil{return m};defer f.Close()
 info,e:=f.Stat();if e!=nil||info.Size()>2<<20{return m}
 var rows map[string]mediaIndexEntry
 if json.NewDecoder(f).Decode(&rows)!=nil||len(rows)>mediaIndexLimit{return m}
 for k,v:=range rows{if k==v.Media.PK&&m.valid(v.Media)&&time.Since(v.At)>=0&&time.Since(v.At)<7*24*time.Hour{m.rows[k]=v}}
 return m
}
func(m *mediaIdentityIndex) valid(v MediaIdentity)bool{
 if v.Owner!=m.account||!ValidThreadID(v.PK)||!ValidSocialID(v.ID)||!validationPostToken.MatchString(v.Code){return false}
 parts:=strings.Split(v.ID,"_")
 return parts[0]==v.PK&&(len(parts)==1||parts[1]==m.account)&&(v.Kind=="feed"||v.Kind=="carousel"||v.Kind=="reel")
}
func(m *mediaIdentityIndex) lookup(pk string)(MediaIdentity,bool){
 m.mu.Lock();defer m.mu.Unlock();v,ok:=m.rows[pk]
 return v.Media,ok&&m.valid(v.Media)&&time.Since(v.At)>=0&&time.Since(v.At)<7*24*time.Hour
}
func(m *mediaIdentityIndex) remember(rows []any)error{
 m.mu.Lock();defer m.mu.Unlock()
 changed:=false;now:=time.Now().UTC()
 for _,r:=range rows{
  raw:=Obj(r);if raw==nil||mediaRestricted(raw){continue}
  v,e:=mediaIdentity(raw);if e!=nil||!m.valid(v){continue}
  old,ok:=m.rows[v.PK];if ok&&old.Media==v&&now.Sub(old.At)<time.Hour{continue}
  m.rows[v.PK]=mediaIndexEntry{v,now};changed=true
 }
 if !changed{return nil}
 keys:=[]string{};for k,v:=range m.rows{if now.Sub(v.At)>=7*24*time.Hour{delete(m.rows,k)}else{keys=append(keys,k)}}
 sort.Slice(keys,func(i,j int)bool{return m.rows[keys[i]].At.After(m.rows[keys[j]].At)})
 for _,k:=range keys[min(mediaIndexLimit,len(keys)):]{delete(m.rows,k)}
 f,e:=os.CreateTemp(filepath.Dir(m.path),".media-identity-*");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if e=json.NewEncoder(f).Encode(m.rows);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 return os.Rename(name,m.path)
}
func(c *Client) rememberMedia(raw Object,account string){
 if c.mediaIndex==nil||c.mediaIndex.account!=account||c.Session().AccountID!=account{return}
 rows,_:=raw["items"].([]any);_ = c.mediaIndex.remember(rows)
}
// Parse only direct HTTPS Instagram content links, retaining the exact token.
// Does not convert a long opaque token to a number or accept redirect URLs.
func SocialPostCode(input string)(string,error){
 u,e:=url.Parse(strings.TrimSpace(input))
 if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||(u.Host!="www.instagram.com"&&u.Host!="instagram.com"){return "",ErrValidationPostReference}
 p:=strings.Split(strings.Trim(u.Path,"/"),"/")
 if len(p)!=2||(p[0]!="p"&&p[0]!="reel"&&p[0]!="tv")||!validationPostToken.MatchString(p[1]){return "",ErrValidationPostReference}
 return p[1],nil
}
