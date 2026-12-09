package instagram
import("bytes";"image";"image/color";"image/png";"image/jpeg";"testing";"strings")
func TestPrepareTransparentPNG(t *testing.T){
 src:=image.NewNRGBA(image.Rect(0,0,2200,100));src.SetNRGBA(0,0,color.NRGBA{R:255,A:0})
 var b bytes.Buffer;if e:=png.Encode(&b,src);e!=nil{t.Fatal(e)}
 name,data,typ,e:=prepareMedia("example.png",b.Bytes(),false);if e!=nil||typ!="image/jpeg"||!strings.HasSuffix(name,".jpg"){t.Fatal(name,typ,e)}
 dst,e:=jpeg.Decode(bytes.NewReader(data));if e!=nil{t.Fatal(e)};if dst.Bounds().Dx()!=2048||dst.Bounds().Dy()!=93{t.Fatal(dst.Bounds())}
 r,g,bl,_:=dst.At(20,20).RGBA();if r<64000||g<64000||bl<64000{t.Fatal("transparency not flattened to white")}
}
func TestPrepareGIFUnchanged(t *testing.T){b:=[]byte("GIF89a");name,data,typ,e:=prepareMedia("a.gif",b,false);if e!=nil||name!="a.gif"||typ!="image/gif"||!bytes.Equal(data,b){t.Fatal(name,typ,e)}}
func TestPrepareInvalidImage(t *testing.T){if _,_,_,e:=prepareMedia("a.png",[]byte{137,80,78,71,13,10,26,10},false);e==nil{t.Fatal("invalid image accepted")}}
