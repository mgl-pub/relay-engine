package config

import (
	"sort"
	"strings"
	"sync/atomic"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)

type RuntimeConfig struct{Maps []filemap.Model;Version uint64}
type Snapshot struct{current atomic.Pointer[RuntimeConfig];version atomic.Uint64}
func NewSnapshot()*Snapshot{s:=&Snapshot{};s.current.Store(&RuntimeConfig{});return s}
func(s *Snapshot)Reload(store *filemap.Store)error{
	rows,err:=store.List();if err!=nil{return err}
	sort.Slice(rows,func(i,j int)bool{return len(rows[i].PathPrefix)>len(rows[j].PathPrefix)})
	v:=s.version.Add(1);s.current.Store(&RuntimeConfig{Maps:rows,Version:v});return nil
}
func(s *Snapshot)Current()*RuntimeConfig{return s.current.Load()}
func(s *Snapshot)Version()uint64{return s.current.Load().Version}
func(s *Snapshot)Match(requestPath string)(filemap.Model,bool){
	for _,m:=range s.current.Load().Maps{if !m.Enabled{continue};prefix:=m.PathPrefix;if strings.HasPrefix(requestPath,prefix)||strings.TrimSuffix(prefix,"/")==requestPath{return m,true}}
	return filemap.Model{},false
}
