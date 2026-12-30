package httpfs

import (
	"io"
	"sync"
)

type ReaderAtBuffered struct {
	r io.Reader

	mtx  sync.Mutex
	cond *sync.Cond

	buf []byte
	off int64
	err error
}

func NewReaderAt(r io.Reader) *ReaderAtBuffered {
	ra := &ReaderAtBuffered{r: r}
	ra.cond = sync.NewCond(&ra.mtx)

	go ra.fill()

	return ra
}

func (r *ReaderAtBuffered) fill() {
	buf := make([]byte, 1024*32)

	for {
		n, err := r.r.Read(buf)

		r.mtx.Lock()

		if n > 0 {
			r.buf = append(r.buf, buf[:n]...)
		}

		if err != nil {
			r.err = err
		}

		r.cond.Broadcast()
		r.mtx.Unlock()

		if err != nil {
			return
		}
	}
}

func (r *ReaderAtBuffered) Read(p []byte) (int, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	for r.off >= int64(len(r.buf)) && r.err == nil {
		r.cond.Wait()
	}

	if r.off >= int64(len(r.buf)) {
		return 0, r.err
	}

	n := copy(p, r.buf[r.off:])
	r.off += int64(n)

	return n, nil
}

func (r *ReaderAtBuffered) ReadAt(p []byte, off int64) (int, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	for int64(len(r.buf)) < off+int64(len(p)) && r.err == nil {
		r.cond.Wait()
	}

	if off >= int64(len(r.buf)) {
		if r.err != nil {
			return 0, r.err
		}

		return 0, io.EOF
	}

	n := copy(p, r.buf[off:])
	if n < len(p) {
		return n, io.EOF
	}

	return n, nil
}
