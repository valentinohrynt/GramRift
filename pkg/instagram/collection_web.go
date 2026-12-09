package instagram

import (
 "bytes"
 "context"
 "fmt"
 "mime/multipart"
 "strings"
 "unicode"
)

func validCollectionName(name string)bool{
 if name!=strings.TrimSpace(name)||len([]rune(name))<1||len([]rune(name))>100{return false}
 for _,r:=range name{if unicode.IsControl(r){return false}}
 return true
}

func(c *Client) collectionWrite(ctx context.Context,path string,fields map[string]string)(Object,error){
 var body bytes.Buffer
 w:=multipart.NewWriter(&body)
 for k,v:=range fields{if e:=w.WriteField(k,v);e!=nil{return nil,e}}
 if e:=w.Close();e!=nil{return nil,e}
 c.mu.Lock();defer c.mu.Unlock()
 s:=c.sessionLocked();if !s.Valid(){return nil,ErrAuth}
 b,e:=c.requestBody(ctx,"POST",path,&body,map[string]string{"Content-Type":w.FormDataContentType(),"Accept":"application/json","Origin":Origin,"Referer":Origin+"/","X-IG-App-ID":c.p.AppID,"X-CSRFToken":s.Cookies["csrftoken"],"X-Requested-With":"XMLHttpRequest","X-ASBD-ID":"359341"})
 if e!=nil{return nil,e}
 raw,e:=Decode(b);if e!=nil||Str(raw["status"])!="ok"||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil{return nil,&socialProtocolError{"COLLECTION_MUTATION_UNCONFIRMED"}}
 return raw,nil
}

// Collection mutations are restricted to the connected account's own library.
// Observed browser contracts: jackwener/opencli collection-create/delete.
func(c *Client) CreateSavedCollection(ctx context.Context,name string)(Object,error){
 if !validCollectionName(name){return nil,fmt.Errorf("valid collection name required")}
 before,e:=c.SavedCollections(ctx);if e!=nil{return nil,e}
 for _,item:=range before["items"].([]Object){if strings.EqualFold(Str(item["name"]),name){return nil,&socialProtocolError{"COLLECTION_NAME_ALREADY_OBSERVED"}}}
 raw,e:=c.collectionWrite(ctx,"/api/v1/collections/create/",map[string]string{"name":name,"module_name":"collection_create"})
 if e!=nil{return nil,mediaFailure("collection","create not confirmed; inspect saved collections before retry",true,e)}
 id:=Str(raw["collection_id"]);if !ValidThreadID(id){return nil,mediaFailure("collection","created collection ID missing; inspect Instagram",true,ErrDrift)}
 out:=Object{"status":"acknowledged","id":id,"name":name,"verification_required":true}
 after,e:=c.SavedCollections(ctx);if e==nil{for _,item:=range after["items"].([]Object){if item["id"]==id&&item["name"]==name&&item["automatic"]==false{out["status"]="verified";out["verification_required"]=false;break}}}
 return out,nil
}
func(c *Client) DeleteSavedCollection(ctx context.Context,id string)(Object,error){
 if !ValidThreadID(id){return nil,fmt.Errorf("numeric collection ID required")}
 before,e:=c.SavedCollections(ctx);if e!=nil{return nil,e}
 found:=false
 for _,item:=range before["items"].([]Object){if item["id"]==id&&item["automatic"]==false{found=true;break}}
 if !found{return nil,&socialProtocolError{"CUSTOM_COLLECTION_NOT_OBSERVED"}}
 _,e=c.collectionWrite(ctx,"/api/v1/collections/"+id+"/delete/",map[string]string{"module_name":"collection_settings"})
 if e!=nil{return nil,mediaFailure("collection","delete not confirmed; inspect saved collections before retry",true,e)}
 return Object{"status":"acknowledged","id":id,"verification_required":true},nil
}

// Search a bounded number of authorized collection pages. Absence is only
// confirmed when the server supplies no further cursor.
func(c *Client) collectionContains(ctx context.Context,collection,pk string)(bool,bool,error){
 cursor:="";seen:=map[string]bool{}
 for i:=0;i<5;i++{
  raw,e:=c.SavedPosts(ctx,collection,cursor);if e!=nil{return false,false,e}
  for _,v:=range raw["items"].([]any){m:=Obj(v);if strings.Split(messageString(m["pk"],m["id"]),"_")[0]==pk{return true,true,nil}}
  next:=Str(raw["next_max_id"]);if next==""{return false,true,nil};if seen[next]{return false,false,ErrDrift};seen[next]=true;cursor=next
 }
 return false,false,nil
}
// Candidate membership fields are documented by the historical collection API.
// Use only the authenticated first-party web transport; do not add mobile
// credentials, retry blindly, or unsave media from the entire library.
func(c *Client) ChangeSavedMembership(ctx context.Context,collection,media string,add bool)(Object,error){
 if !ValidThreadID(collection)||!ValidSocialID(media){return nil,fmt.Errorf("collection and media IDs required")}
 account:=c.Session().AccountID
 list,e:=c.SavedCollections(ctx);if e!=nil{return nil,e}
 custom:=false;for _,v:=range list["items"].([]Object){if v["id"]==collection&&v["automatic"]==false{custom=true;break}}
 if !custom{return nil,&socialProtocolError{"CUSTOM_COLLECTION_NOT_OBSERVED"}}
 raw,e:=c.postWeb(ctx,media);if e!=nil{return nil,e};m:=postActionItem(raw,media);if m==nil{return nil,ErrDrift}
 pk:=strings.Split(messageString(m["pk"],m["id"]),"_")[0];u:=Obj(m["user"]);if u==nil{u=Obj(m["owner"])};owner:=messageString(u["pk"],u["id"])
 if !ValidThreadID(pk)||!ValidThreadID(owner){return nil,ErrDrift}
 saved,known:=postActionState(m,"save");if !known||!saved{return nil,&socialProtocolError{"MEDIA_NOT_CONFIRMED_SAVED"}}
 present,complete,e:=c.collectionContains(ctx,collection,pk);if e!=nil{return nil,e}
 if !complete{return nil,&socialProtocolError{"COLLECTION_MEMBERSHIP_NOT_CONFIRMED"}}
 if present==add{return Object{"status":"verified","collection_id":collection,"media_id":pk,"member":present},nil}
 if c.Session().AccountID!=account{return nil,ErrAuth}
 full:=pk+"_"+owner
 var path string;var fields map[string]string
 if add{path="/api/v1/collections/"+collection+"/edit/";fields=map[string]string{"added_media_ids":JSON([]string{full}),"module_name":"feed_saved_add_to_collection"}}else{path="/api/v1/media/"+full+"/save/";fields=map[string]string{"removed_collection_ids":JSON([]string{collection}),"module_name":"feed_contextual_saved_collections"}}
 _,e=c.collectionWrite(ctx,path,fields);if e!=nil{return nil,mediaFailure("collection","membership change not confirmed; inspect Instagram before retry",true,e)}
 present,complete,e=c.collectionContains(ctx,collection,pk)
 if e!=nil||!complete||present!=add{return nil,mediaFailure("collection","membership readback did not confirm requested state",true,ErrDrift)}
 fresh,e:=c.postWeb(ctx,media);if e!=nil{return nil,mediaFailure("collection","library save state unavailable after membership change",true,e)}
 saved,known=postActionState(postActionItem(fresh,media),"save");if !known||!saved{return nil,mediaFailure("collection","library save state not preserved",true,ErrDrift)}
 return Object{"status":"verified","collection_id":collection,"media_id":pk,"member":present},nil
}
