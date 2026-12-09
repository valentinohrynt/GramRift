package instagram
import("errors";"math/big";"strings")
func shortcodeNumber(code string)(string,error){
 if code==""{return "",errors.New("empty shortcode")}
 const alphabet="ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
 n:=new(big.Int);base:=big.NewInt(64)
 for _,r:=range code{i:=strings.IndexRune(alphabet,r);if i<0{return "",errors.New("invalid shortcode")};n.Mul(n,base);n.Add(n,big.NewInt(int64(i)))}
 if n.Sign()<=0{return "",errors.New("invalid media ID")};return n.String(),nil
}
