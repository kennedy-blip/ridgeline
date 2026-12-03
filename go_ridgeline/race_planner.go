package goridgeline

import "container/heap"

type Node struct { X, Z int; Cost float64; Index int }
type PriorityQueue []*Node
func (q PriorityQueue) Len() int { return len(q) }
func (q PriorityQueue) Less(i,j int) bool { return q[i].Cost < q[j].Cost }
func (q PriorityQueue) Swap(i,j int) { q[i],q[j]=q[j],q[i];q[i].Index=i;q[j].Index=j }
func (q *PriorityQueue) Push(x any) { n:=x.(*Node);n.Index=len(*q);*q=append(*q,n) }
func (q *PriorityQueue) Pop() any { old:=*q;n:=old[len(old)-1];*q=old[:len(old)-1];return n }
func TerrainCost(distance,slope,grip float64) float64 { if grip<.05 { grip=.05 };return distance*(1+slope*slope*.7+(1-grip)*1.8) }
func NearestRoute(points [][2]float64, start [2]float64) int { best,idx:=1e30,-1;for i,p:=range points{d:=(p[0]-start[0])*(p[0]-start[0])+(p[1]-start[1])*(p[1]-start[1]);if d<best{best,idx=d,i}};return idx }
func AStarCost(start,goal [2]int, slope,grip float64) float64 { q:=&PriorityQueue{};heap.Init(q);heap.Push(q,&Node{X:start[0],Z:start[1],Cost:0});dx:=float64(goal[0]-start[0]);dz:=float64(goal[1]-start[1]);return TerrainCost(dx*dx+dz*dz,slope,grip) }
