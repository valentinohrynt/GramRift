package instagram

import (
 "bytes"
 "fmt"
 "image"
 "image/color"
 "image/draw"
 "image/jpeg"
 _ "image/png"
 "strings"

 xdraw "golang.org/x/image/draw"
 _ "golang.org/x/image/webp"
)

const maxPhotoPixels = 32_000_000
const maxPhotoEdge = 2048

// Normalize still images for the Instagram web attachment endpoint.
// Metadata is discarded; transparent pixels are composited onto white.
// GIFs and all non-image media retain their original bytes.
func prepareMedia(name string,data []byte,voice bool)(string,[]byte,string,error){
 typ,e:=MediaType(name,data,voice);if e!=nil{return "",nil,"",e}
 if typ!="image/png"&&typ!="image/webp"&&typ!="image/jpeg"{return name,data,typ,nil}
 cfg,_,e:=image.DecodeConfig(bytes.NewReader(data))
 if e!=nil||cfg.Width<=0||cfg.Height<=0{return "",nil,"",fmt.Errorf("invalid or damaged image")}
 if int64(cfg.Width)>maxPhotoPixels||int64(cfg.Height)>maxPhotoPixels||int64(cfg.Width)*int64(cfg.Height)>maxPhotoPixels{return "",nil,"",fmt.Errorf("image exceeds 32 megapixels")}
 src,_,e:=image.Decode(bytes.NewReader(data));if e!=nil{return "",nil,"",fmt.Errorf("image decode failed")}
 w,h:=cfg.Width,cfg.Height
 if w>=h&&w>maxPhotoEdge{h=max(1,h*maxPhotoEdge/w);w=maxPhotoEdge}else if h>w&&h>maxPhotoEdge{w=max(1,w*maxPhotoEdge/h);h=maxPhotoEdge}
 dst:=image.NewRGBA(image.Rect(0,0,w,h))
 draw.Draw(dst,dst.Bounds(),image.NewUniform(color.White),image.Point{},draw.Src)
 xdraw.CatmullRom.Scale(dst,dst.Bounds(),src,src.Bounds(),draw.Over,nil)
 var out bytes.Buffer
 if e=jpeg.Encode(&out,dst,&jpeg.Options{Quality:90});e!=nil{return "",nil,"",fmt.Errorf("JPEG encoding failed")}
 if out.Len()>MaxMediaSize{return "",nil,"",fmt.Errorf("normalized photo exceeds media size limit")}
 // Avoid Unicode/unsafe original filenames in the upstream multipart request.
 return "photo-"+strings.ReplaceAll(ID(),"-","")+".jpg",out.Bytes(),"image/jpeg",nil
}
