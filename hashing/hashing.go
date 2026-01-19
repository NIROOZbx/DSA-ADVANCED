package hashing


func Hashing(s string) uint64{
const base uint64=131
var h uint64=0

for i:=0;i<len(s);i++{
	h=h*base+uint64(s[i])
}
	return h

}