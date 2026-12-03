package model

import (
	"encoding/json"
	"fmt"
	"testing"
)

func keepFile() *File {
	f := NewFile("大图")
	root := f.Sheets[0].Root
	for i := range 40 {
		b := NewNode(fmt.Sprintf("分支 %d", i))
		root.Children = append(root.Children, b)
		for j := range 25 {
			c := NewNode(fmt.Sprintf("主题 %d %d", i, j))
			c.Note = "一段备注，写了一些字。"
			c.Task = &Task{Status: StatusTodo}
			b.Children = append(b.Children, c)
			for k := range 4 {
				c.Children = append(c.Children, NewNode(fmt.Sprintf("细节 %d", k)))
			}
		}
	}
	return f
}

func BenchmarkFileJSON(b *testing.B) {
	f := keepFile()
	data, _ := json.MarshalIndent(f, "", "  ")
	b.Logf("%d KB", len(data)/1024)
	b.Run("marshal", func(b *testing.B) {
		for b.Loop() {
			json.MarshalIndent(f, "", "  ")
		}
	})
	b.Run("unmarshal", func(b *testing.B) {
		for b.Loop() {
			var g File
			g.parse(data)
		}
	})
}
