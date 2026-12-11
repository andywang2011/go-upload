package upload

import (
	"context"
	"io"
	"sync"
)

// UploadParts (for drivers) reads r sequentially in partSize chunks and uploads up to
// mp.Concurrency of them at a time (values below 1 mean one at a time), so at
// most Concurrency parts are buffered. size <= 0 reads r to EOF. It returns the
// upload results in part order, after every started upload has finished, so the
// caller can safely abort. The first failure cancels the context of the others.
func UploadParts[T any](ctx context.Context, r io.Reader, size int64, mp MultipartConfig,
	upload func(ctx context.Context, partNum int, data []byte) (T, error),
) ([]T, error) {
	partSize := mp.PartSize
	if partSize <= 0 {
		partSize = DefaultPartSize
	}
	pctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		results  []T
	)
	fail := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
		cancel()
	}
	slots := make(chan struct{}, max(mp.Concurrency, 1))
	remaining := size
	for partNum := 1; ; partNum++ {
		slots <- struct{}{}
		if pctx.Err() != nil {
			// Either the caller's ctx ended or an upload failed (already recorded).
			if err := ctx.Err(); err != nil {
				fail(err)
			}
			break
		}
		n := partSize
		if size > 0 && remaining < n {
			n = remaining
		}
		buf := make([]byte, n)
		got, readErr := io.ReadFull(r, buf)
		if got == 0 && readErr == io.EOF {
			break
		}
		mu.Lock()
		var zero T
		results = append(results, zero)
		mu.Unlock()
		wg.Add(1)
		go func(num int, data []byte) {
			defer wg.Done()
			defer func() { <-slots }()
			res, err := upload(pctx, num, data)
			if err != nil {
				fail(err)
				return
			}
			mu.Lock()
			results[num-1] = res
			mu.Unlock()
		}(partNum, buf[:got])
		if size > 0 {
			remaining -= int64(got)
			if remaining <= 0 {
				break
			}
		}
		if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
			break
		}
		if readErr != nil {
			fail(readErr)
			break
		}
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return results, nil
}
