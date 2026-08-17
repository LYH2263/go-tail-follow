package tailfollow
import ("io"; "os")
func Read(f *os.File, off int64) (int, error) {
	n, err := f.ReadAt(make([]byte, 1), off)
	if err == io.EOF { return 0, io.ErrUnexpectedEOF }
	return n, err
}
