package tailfollow_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-tail-follow/internal/tailfollow")
func TestEOFNotError(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t")
	f, _ := os.Create(p)
	defer f.Close()
	n, err := tailfollow.Read(f, 100)
	if err != nil { t.Fatalf("err=%v", err) }
	if n != 0 { t.Fatalf("n=%d", n) }
}
