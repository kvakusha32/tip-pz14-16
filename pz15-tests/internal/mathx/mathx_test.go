package mathx

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)
func TestSum_Table(t *testing.T) {
    for _, c := range []struct{ a,b,want int }{{2,3,5},{10,-5,5},{0,0,0},{-3,-4,-7}} {
        if got := Sum(c.a,c.b); got != c.want { t.Errorf("Sum(%d,%d)=%d; want %d",c.a,c.b,got,c.want) }
    }
}
func TestDivide_OkAndError(t *testing.T) {
    got,err:=Divide(10,2); require.NoError(t,err); assert.Equal(t,5,got)
    _,err=Divide(10,0); assert.Error(t,err)
}
func BenchmarkSum(b *testing.B) { for i:=0; i<b.N; i++ { _=Sum(123,456) } }
