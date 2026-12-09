package instagram

import "testing"

func TestSocialCarouselPreservesChildOrderAndVideoPoster(t *testing.T){
 image:="https://scontent.cdninstagram.com/v/image.jpg"
 video:="https://scontent.cdninstagram.com/v/clip.mp4"
 poster:="https://scontent.cdninstagram.com/v/poster.jpg"
 children:=[]any{
  Object{"pk":"101","media_type":1,"image_versions2":Object{"candidates":[]any{Object{"url":image}}}},
  Object{"pk":"102","media_type":2,"video_versions":[]any{Object{"url":"https://evil.example/v.mp4"},Object{"url":video}},"image_versions2":Object{"candidates":[]any{Object{"url":poster}}}},
  Object{"pk":"103","media_type":2,"is_view_once":true,"video_versions":[]any{Object{"url":video}}},
 }
 rows:=socialCarouselAttachments(children,"456")
 if len(rows)!=2||rows[0]["source_url"]!=image||rows[1]["source_url"]!=video||rows[1]["type"]!="video"||rows[1]["preview_url"]!=poster{t.Fatal(rows)}
}
