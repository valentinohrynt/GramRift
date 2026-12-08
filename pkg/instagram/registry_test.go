package instagram
import "testing"
func TestRegistryValidation(t *testing.T){r:=DefaultProfile.Registry();p,e:=r.Profile();if e!=nil||p!=DefaultProfile{t.Fatal("default roundtrip failed")};r.Documents["text"]="bad";if _,e=r.Profile();e==nil{t.Fatal("bad ID accepted")};r=DefaultProfile.Registry();delete(r.Documents,"text");if _,e=r.Profile();e==nil{t.Fatal("partial profile accepted")}}
