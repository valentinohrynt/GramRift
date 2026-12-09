package instagram

import "testing"

func TestProfilePostsIdentityAndPagination(t *testing.T){
 raw:=Object{"data":Object{"xdt_api__v1__feed__user_timeline_graphql_connection":Object{
  "edges":[]any{Object{"node":Object{"pk":"123","media_type":"1","user":Object{"pk":"456","username":"fixture"}}}},
  "page_info":Object{"has_next_page":true,"end_cursor":"next"},
 }}}
 out,e:=decodeProfilePosts(raw,"fixture","456","");if e!=nil||len(out["items"].([]any))!=1||out["next_max_id"]!="next"{t.Fatal(out,e)}
 if _,e=decodeProfilePosts(raw,"fixture","999","");e==nil{t.Fatal("wrong owner accepted")}
 if _,e=decodeProfilePosts(raw,"other","456","");e==nil{t.Fatal("wrong username accepted")}
 if _,e=decodeProfilePosts(raw,"fixture","456","next");e==nil{t.Fatal("repeated cursor accepted")}
 if _,e=decodeProfilePosts(Object{"data":Object{}},"fixture","456","");e==nil{t.Fatal("missing schema accepted")}
 if !adaptiveAllowed(profilePostsProfile.Name,profilePostsProfile.Path)||!captureOperation.MatchString(profilePostsProfile.Name){t.Fatal("profile posts contract not registered")}
}

func TestInitialProfilePostsContract(t *testing.T){
 v:=profileInitialPostsVariables("fixture")
 if len(v)!=2||v["username"]!="fixture"||Obj(v["data"])["count"]!=12{t.Fatal(v)}
 if !adaptiveAllowed(profileInitialPostsProfile.Name,profileInitialPostsProfile.Path){t.Fatal("missing read contract")}
}
