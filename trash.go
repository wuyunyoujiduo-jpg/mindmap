package main

import (
	"os"
	"path/filepath"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A map put in the trash from the left column goes at once, says so, and
// comes back on 撤销 (0.118.4). It was asked first, in a window over the
// page: the user found "左侧点击删除 弹出确认框 整个过程很慢呢", and the
// app's rule is that what puts a thing away says so and gives the way
// back, not that it asks. A folder, which takes its maps with it, is
// still asked.

// mapSide are the app's own files of a map: its analysis and the sets
// drawn of its topics, which go with it and come back with it.
func (a *app) mapSide(path string) []string {
	key := a.mapKey(path)
	side := []string{filepath.Join(a.mapMetaDir(), mapMetaName(key))}
	a.loadDias()
	for id, f := range a.dias {
		if f.Path == key {
			side = append(side, filepath.Join(a.diaDir(), diaName(id)))
		}
	}
	return side
}

// keepAside reads the files paths, those there, to be written back.
func (a *app) keepAside(paths []string) map[string][]byte {
	kept := map[string][]byte{}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			kept[p] = data
		}
	}
	return kept
}

// untrashMap takes the map at path out of the trash, where it landed (at),
// with its pictures' folder (assets, "" for none) and its own files kept
// aside, and opens it again when it was open.
func (a *app) untrashMap(path, at, assets string, kept map[string][]byte, open bool) {
	defer wrote(inMaps | inDia)
	if _, err := os.Stat(path); err == nil { // a map made there since: not over it
		a.tell("没能放回「" + mapName(path) + "」：那里已经有同名的导图了，它还在" + trashWord() + "里")
		return
	}
	if err := os.Rename(at, path); err != nil {
		a.tell("没能放回「" + mapName(path) + "」：" + err.Error())
		return
	}
	if assets != "" {
		_ = os.Rename(assets, model.AssetsDir(path))
	}
	for p, data := range kept {
		if _, err := os.Stat(p); err != nil {
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			_ = atomicfile.Write(p, data, 0o644)
		}
	}
	a.mapMetas, a.dias = nil, nil // read again, with those put back
	a.refreshFiles()
	if open {
		_ = a.open(path)
	}
	a.tell("已放回「" + mapName(path) + "」")
}
