package main

import (
	"strings"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/ocr"
)

// A picture's words are read on the computer itself (0.110, the user's:
// a screenshot's words were found only once an AI was asked, with a key
// and for a price): macOS's Vision, offline, Chinese and English
// (internal/ocr). They are the picture's text, which the search reads and
// the AI is given; read before the AI is asked, and whether or not it is,
// in the clips' queue (nextClipJob). A phone reads none: what a computer
// read comes with the sync.

// ocrReader is the system's reader where there is one: a Mac.
func ocrReader() ocr.Reader {
	if onPhone {
		return nil
	}
	r, err := ocr.NewReader()
	if err != nil {
		return nil
	}
	return r
}

// wantsWords tells whether a clip is a picture whose words are to be read.
func (a *app) wantsWords(c *library.Clip) bool {
	return a.reader != nil && c.Kind == library.KindImage && !c.Scanned && strings.TrimSpace(c.Text) == "" && !c.Locked
}

// readWords reads a picture's words away from the window, keeps them as
// its text, and goes on with its job: the AI, if it was to be asked.
func (a *app) readWords(c *library.Clip, job clipJob) {
	defer wrote(inLib | inMemo)
	a.libWorking = c.ID
	a.libStatus[c.ID] = "正在识别图中文字…"
	path, id, r := a.lib.FilePath(c), c.ID, a.reader
	a.async(func() (any, error) {
		defer wrote(inServices)
		return r.Read(path)
	}, func(v any, err error) {
		defer wrote(inLib | inMemo)
		a.libWorking = ""
		delete(a.libStatus, id)
		if c := a.lib.Find(id); c != nil {
			c.Scanned = true // a failure too: not tried at every start
			if words, _ := v.(string); err == nil && strings.TrimSpace(c.Text) == "" {
				c.Text = strings.TrimSpace(words)
			}
			a.saveClip(c)
			a.libQueue = append([]clipJob{job}, a.libQueue...)
		} else {
			a.orgDone++
		}
		a.nextClipJob()
	})
}

// scanOld reads, once, the words of the pictures kept before the app
// could: in the queue, the AI not asked for them.
func (a *app) scanOld() {
	if a.reader == nil {
		return
	}
	for _, c := range a.lib.Clips {
		if a.wantsWords(c) {
			a.enqueueClip(c.ID, false)
		}
	}
}
