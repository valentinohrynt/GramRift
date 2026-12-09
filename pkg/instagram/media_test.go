package instagram
import "testing"
func TestMediaType(t *testing.T){if _,e:=MediaType("x.txt",[]byte("hello"),false);e==nil{t.Fatal("accepted text")};if v,e:=MediaType("a.gif",[]byte("GIF89a"),false);e!=nil||v!="image/gif"{t.Fatalf("GIF: %s %v",v,e)};if _,e:=MediaType("a.gif",[]byte("GIF89a"),true);e==nil{t.Fatal("image accepted as voice")}}
