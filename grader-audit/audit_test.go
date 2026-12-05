package challenge

import (
 "fmt"
 "math"
 "slices"
 "sort"
 "testing"
)

// Compute connected components of the overlap graph independently of the sweep.
func oracle(input [][2]int) [][2]int {
 points := slices.Clone(input)
 for i,p := range points { points[i] = [2]int{min(p[0],p[1]),max(p[0],p[1])} }
 seen := make([]bool,len(points))
 out := make([][2]int,0)
 for i,p := range points {
  if seen[i] {continue}
  seen[i]=true
  queue:=[]int{i}
  for len(queue)>0 {
   a:=points[queue[0]]
   queue=queue[1:]
   p=[2]int{min(p[0],a[0]),max(p[1],a[1])}
   for j,b:=range points {if !seen[j] && a[0]<=b[1] && b[0]<=a[1] {seen[j]=true; queue=append(queue,j)}}
  }
  out=append(out,p)
 }
 sort.Slice(out,func(i,j int)bool{return out[i][0]<out[j][0]})
 return out
}
func TestIndependent(t *testing.T) {
 n,bad:=0,0
 check:=func(x [][2]int){
  before:=slices.Clone(x); want:=oracle(x); got:=Merge(x); n++
  if got==nil || !slices.Equal(got,want) || !slices.Equal(before,x){
   bad++; if bad<=4 {t.Logf("input=%v got=%v want=%v",before,got,want)}
  }
 }
 var enumerate func([][2]int)
 enumerate=func(x [][2]int){check(slices.Clone(x)); if len(x)==3{return}; for a:=-2;a<=2;a++{for b:=-2;b<=2;b++{enumerate(append(x,[2]int{a,b}))}}}
 enumerate(nil)
 for _,pair:=range [][2]int{{math.MinInt,math.MaxInt},{math.MaxInt,math.MinInt},{math.MinInt,0},{0,math.MinInt}} {check([][2]int{{pair[0],pair[0]},{pair[1],pair[1]}})}
 fmt.Printf("checked=%d disagreements=%d\n",n,bad)
 if bad>0 {t.Fail()}
}
