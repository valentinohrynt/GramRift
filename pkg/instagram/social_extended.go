package instagram

import (
 "context"
 "fmt"
 "net/url"
 "strings"
)

// Saved collection query observed in kept's authenticated Instagram web client.
var savedCollectionsProfile = socialReadProfile{"27584326974521636","PolarisProfileSavedTabContentQuery","/api/graphql"}

func savedCollectionVariables()Object{return Object{"collection_types":[]string{"ALL_MEDIA_AUTO_COLLECTION","PLAYLIST_AUTO_COLLECTION","MEDIA","AUDIO_AUTO_COLLECTION"},"first":100}}
func (c *Client) SavedCollections(ctx context.Context) (Object,error) {
 raw,e:=c.socialQuery(ctx,savedCollectionsProfile,savedCollectionVariables(),Origin+"/")
 if e!=nil{return nil,e}
 out,e:=decodeSavedCollections(raw);c.observeReadDecode(savedCollectionsProfile.Name,savedCollectionsProfile.Path,e);return out,e
}

func decodeSavedCollections(raw Object)(Object,error){
 conn:=Obj(Obj(Obj(raw["data"])["viewer"])["collections_unified_with_auto_collections"])
 edges,ok:=conn["edges"].([]any);if !ok{return nil,fmt.Errorf("%w: saved collection list missing",ErrDrift)}
 out:=[]Object{};seen:=map[string]bool{}
 for _,v:=range edges{
  n:=Obj(Obj(v)["node"]);id:=Str(n["collection_id"])
  if !ValidThreadID(id)||seen[id]{continue};seen[id]=true
  item:=Object{"id":id,"name":Str(n["collection_name"]),"automatic":Str(n["__typename"])!="MediaCollection"}
  if n["collection_media_count"]!=nil{item["count"]=Int(n["collection_media_count"])}
  out=append(out,item);if len(out)>=100{break}
 }
 return Object{"items":out},nil
}

// SavedPosts returns one page from the authenticated account's saved library.
// The numeric collection identifier must be one observed in that account.
func (c *Client) SavedPosts(ctx context.Context,id,cursor string)(Object,error){
 if len(cursor)>2048{return nil,fmt.Errorf("invalid cursor")}
 path:="/api/v1/feed/saved/posts/"
 if id!=""&&id!="all"{
  if !ValidThreadID(id){return nil,fmt.Errorf("invalid collection ID")}
  collections,e:=c.SavedCollections(ctx);if e!=nil{return nil,e}
  found:=false
  for _,item:=range collections["items"].([]Object){if item["id"]==id{found=true;break}}
  if !found{return nil,&socialProtocolError{"COLLECTION_NOT_OBSERVED"}}
  path="/api/v1/feed/collection/"+id+"/posts/"
 }
 if cursor!=""{path+="?"+url.Values{"max_id":{cursor}}.Encode()}
 raw,e:=c.socialReadJSON(ctx,path,"saved-posts");if e!=nil{return nil,e}
 items,ok:=raw["items"].([]any);if !ok{return nil,fmt.Errorf("%w: saved items missing",ErrDrift)}
 out:=[]any{}
 for _,item:=range items{if m:=Obj(Obj(item)["media"]);m!=nil{out=append(out,m)}}
 next:="";if raw["more_available"]==true{next=messageString(raw["next_max_id"],raw["max_id"]);if next==""||next==cursor{return nil,fmt.Errorf("%w: collection pagination cursor unavailable",ErrDrift)}}
 return Object{"items":out,"next_max_id":next},nil
}

// ObservedStoryComments exposes only comments actually embedded in an accessible
// active Story; it is not a complete comment listing or a write operation.
func(c *Client) ObservedStoryComments(ctx context.Context,id string)(Object,error){
 p:=strings.Split(id,"_");if len(p)!=2||!ValidSocialID(id){return nil,fmt.Errorf("story media and owner ID required")}
 raw,e:=c.storyWeb(ctx,p[1]);if e!=nil{return nil,e}
 for _,item:=range SocialContent(raw,c.Session().AccountID){
  if item["story_action_id"]!=id{continue}
  comments,ok:=item["story_comments"].([]Object)
  if !ok{return Object{"items":[]Object{},"available":false,"complete":false},nil}
  return Object{"items":comments,"available":true,"complete":false},nil
 }
 return nil,&socialProtocolError{"STORY_UNAVAILABLE"}
}
