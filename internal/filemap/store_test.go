package filemap

import "testing"

func TestFromInputRejectsInvalidBackend(t *testing.T){
	_,err:=fromInput(Input{Name:"bad",PathPrefix:"/bad/",SourceType:"http",BackendURL:"file:///etc/passwd"},Model{})
	if err==nil{t.Fatal("expected invalid backend URL")}
}
func TestFromInputNormalizesPath(t *testing.T){
	m,err:=fromInput(Input{Name:"images",PathPrefix:"images",SourceType:"http",BackendURL:"http://localhost:9000",AuthMode:"none"},Model{})
	if err!=nil{t.Fatal(err)}
	if m.PathPrefix!="/images/"{t.Fatalf("unexpected prefix: %s",m.PathPrefix)}
}
