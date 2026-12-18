package stringsx

import "testing"
func TestClip(t *testing.T) {
    cases:=[]struct{name,s string; max int; want string}{
        {"empty","",2,""},{"zero","hello",0,""},{"negative","hello",-1,""},
        {"equal","hello",5,"hello"},{"greater","hello",7,"hello"},{"shorten","hello",3,"hel"},
    }
    for _, c:=range cases { t.Run(c.name,func(t *testing.T) { if got:=Clip(c.s,c.max); got!=c.want { t.Errorf("got %q, want %q",got,c.want) } }) }
}
