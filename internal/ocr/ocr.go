// Package ocr reads the words in a picture on the computer itself, with
// no AI asked and nothing sent: macOS's Vision (MyMind's ocr.go). It is a
// native module of MyGo, its Swift in swift/; elsewhere NewReader returns
// errors.ErrUnsupported.
package ocr

// Reader reads pictures.
//
//mygo:native
type Reader interface {
	// Read is the words in the picture at path, a line a line in the
	// order they are read, Chinese and English; "" when it has none.
	Read(path string) (string, error)
}
