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
