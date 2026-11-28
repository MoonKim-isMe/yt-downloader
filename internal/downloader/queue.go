package downloader

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Queue owns task state and context cancellation. Callbacks are always invoked
// without the queue mutex. A revision is incremented on every transition so
// persistence can reject stale progress events written out of order.
type Queue struct {
	mu            sync.Mutex
	notifyMu      sync.Mutex // Serializes persistence callbacks with history deletion.
	tasks         map[string]*Task
	requests      map[string]Request
	order         []string
	pending       []string
	active        map[string]context.CancelFunc
	maxConcurrent int
	runner        Runner
	onUpdate      func(Task)
	closed        bool
	wg            sync.WaitGroup
}

func NewQueue(concurrency int, recovered []Task, runner Runner, onUpdate func(Task)) *Queue {
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 8 {
		concurrency = 8
	}
	q := &Queue{tasks: map[string]*Task{}, requests: map[string]Request{}, active: map[string]context.CancelFunc{}, maxConcurrent: concurrency, runner: runner, onUpdate: onUpdate}
	for _, t := range recovered {
		t := t
		if t.Status == "running" || t.Status == "queued" {
			t.Status = "failed"
			t.Error = "이전 실행이 중단되었습니다. 재시도할 수 있습니다"
			updateTask(&t)
			if onUpdate != nil {
				onUpdate(t)
			}
		}
		q.tasks[t.ID] = &t
		q.requests[t.ID] = t.Request
		q.order = append(q.order, t.ID)
	}
	return q
}
func (q *Queue) List() []Task {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]Task, 0, len(q.order))
	for i := len(q.order) - 1; i >= 0; i-- {
		if t, ok := q.tasks[q.order[i]]; ok {
			out = append(out, *t)
		}
	}
	return out
}
func (q *Queue) SetConcurrency(n int) error {
	if n < 1 || n > 8 {
		return errors.New("동시 다운로드는 1~8개까지 설정할 수 있습니다")
	}
	q.mu.Lock()
	q.maxConcurrent = n
	q.mu.Unlock()
	q.start()
	return nil
}
func (q *Queue) Enqueue(reqs []Request) ([]Task, error) {
	if len(reqs) == 0 || len(reqs) > MaxBatch {
		return nil, fmt.Errorf("한 번에 최대 %d개의 영상만 추가할 수 있습니다", MaxBatch)
	}
	validated := make([]Request, len(reqs))
	for i, r := range reqs {
		v, err := Validate(r)
		if err != nil {
			return nil, fmt.Errorf("%d번째 영상: %w", i+1, err)
		}
		validated[i] = v
	}
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil, errors.New("다운로드 관리자가 종료되었습니다")
	}
	if len(q.order)+len(reqs) > MaxTasks {
		q.mu.Unlock()
		return nil, errors.New("다운로드 이력이 가득 찼습니다. 완료된 작업을 정리해 주세요")
	}
	// Duplicated active media jobs may overwrite each other's .part files.
	activeKeys := make(map[string]bool)
	for _, id := range q.order {
		t := q.tasks[id]
		if t != nil && (t.Status == "queued" || t.Status == "running") {
			activeKeys[requestKey(t.Request)] = true
		}
	}
	for _, r := range validated {
		key := requestKey(r)
		if activeKeys[key] {
			q.mu.Unlock()
			return nil, fmt.Errorf("이미 진행 중이거나 대기 중인 영상입니다: %s", r.VideoID)
		}
		activeKeys[key] = true
	}
	output := make([]Task, 0, len(validated))
	for _, v := range validated {
		t := newTask(v)
		q.tasks[t.ID] = &t
		q.requests[t.ID] = v
		q.order = append(q.order, t.ID)
		q.pending = append(q.pending, t.ID)
		output = append(output, t)
	}
	q.mu.Unlock()
	for _, t := range output {
		q.notify(t)
	}
	q.start()
	return output, nil
}
func requestKey(r Request) string {
	key := r.VideoID + ":" + r.Mode + ":" + r.Format + ":" + r.OutputDir
	if r.Segment != nil {
		key += fmt.Sprintf(":%d:%d", r.Segment.StartSeconds, r.Segment.EndSeconds)
	}
	return key
}

func (q *Queue) Retry(id string) (Task, error) {
	return q.retry(id, nil)
}

// RetryWithTransferOptions uses the latest global settings on an explicit retry.
func (q *Queue) RetryWithTransferOptions(id string, options TransferOptions) (Task, error) {
	return q.retry(id, &options)
}

func (q *Queue) retry(id string, options *TransferOptions) (Task, error) {
	q.mu.Lock()
	t := q.tasks[id]
	if t == nil {
		q.mu.Unlock()
		return Task{}, errors.New("작업을 찾을 수 없습니다")
	}
	if t.Status != "failed" && t.Status != "cancelled" {
		q.mu.Unlock()
		return Task{}, errors.New("실패하거나 취소된 작업만 재시도할 수 있습니다")
	}
	if _, stillActive := q.active[id]; stillActive {
		q.mu.Unlock()
		return Task{}, errors.New("이전 다운로드 프로세스가 종료된 후 재시도할 수 있습니다")
	}
	request := t.Request
	if options != nil {
		validated, err := Validate(options.Apply(request))
		if err != nil {
			q.mu.Unlock()
			return Task{}, err
		}
		request = validated
	}
	for _, other := range q.tasks {
		if other.ID != id && (other.Status == "queued" || other.Status == "running") && requestKey(other.Request) == requestKey(request) {
			q.mu.Unlock()
			return Task{}, errors.New("같은 영상의 다운로드가 이미 진행 중입니다")
		}
	}
	t.Request = request
	q.requests[id] = request
	t.Status = "queued"
	t.Error = ""
	t.ErrorCode = ""
	t.Progress = Progress{}
	t.FinalPath = ""
	updateTask(t)
	value := *t
	q.pending = append(q.pending, id)
	q.mu.Unlock()
	q.notify(value)
	q.start()
	return value, nil
}
func (q *Queue) Cancel(id string) error {
	q.mu.Lock()
	t := q.tasks[id]
	if t == nil {
		q.mu.Unlock()
		return errors.New("작업을 찾을 수 없습니다")
	}
	if t.Status != "running" && t.Status != "queued" {
		q.mu.Unlock()
		return nil
	}
	t.Status = "cancelled"
	t.Error = ""
	updateTask(t)
	value := *t
	var cancel context.CancelFunc
	if c, ok := q.active[id]; ok {
		cancel = c
	} else {
		for i, current := range q.pending {
			if current == id {
				q.pending = append(q.pending[:i], q.pending[i+1:]...)
				break
			}
		}
	}
	q.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	q.notify(value)
	q.start()
	return nil
}
func (q *Queue) CancelAll() int {
	q.mu.Lock()
	ids := make([]string, 0)
	for _, id := range q.order {
		t := q.tasks[id]
		if t.Status == "running" || t.Status == "queued" {
			ids = append(ids, id)
		}
	}
	q.mu.Unlock()
	for _, id := range ids {
		_ = q.Cancel(id)
	}
	return len(ids)
}
// RemoveCompleted deletes only completed history. Persist the deletion first;
// if it fails, retain all in-memory state. No downloaded files are touched.
// The persistence callback must not call back into the queue.
func (q *Queue) RemoveCompleted(persist func([]string) error) ([]string, error) {
	q.notifyMu.Lock()
	defer q.notifyMu.Unlock()
	q.mu.Lock()
	defer q.mu.Unlock()

	removed := make([]string, 0)
	for _, id := range q.order {
		if t := q.tasks[id]; t != nil && t.Status == "completed" {
			removed = append(removed, id)
		}
	}
	if len(removed) == 0 {
		return removed, nil
	}
	if persist == nil {
		return nil, errors.New("다운로드 이력 저장소가 준비되지 않았습니다")
	}
	if err := persist(removed); err != nil {
		return nil, err
	}
	order := q.order[:0]
	for _, id := range q.order {
		if t := q.tasks[id]; t != nil && t.Status == "completed" {
			delete(q.tasks, id)
			delete(q.requests, id)
		} else {
			order = append(order, id)
		}
	}
	q.order = order
	return removed, nil
}

func (q *Queue) RemoveFinished() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	order := q.order[:0]
	removed := make([]string, 0)
	for _, id := range q.order {
		t := q.tasks[id]
		if t.Status == "completed" || t.Status == "failed" || t.Status == "cancelled" {
			delete(q.tasks, id)
			delete(q.requests, id)
			removed = append(removed, id)
		} else {
			order = append(order, id)
		}
	}
	q.order = order
	return removed
}
func (q *Queue) Close() {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		q.wg.Wait()
		return
	}
	q.closed = true
	ids := append([]string(nil), q.order...)
	q.mu.Unlock()
	for _, id := range ids {
		_ = q.Cancel(id)
	}
	q.wg.Wait()
}
func (q *Queue) notify(t Task) {
	if q.onUpdate == nil {
		return
	}
	// A completion/progress notification can be delayed until after history
	// deletion. Serialize it with deletion and ignore IDs no longer in the queue.
	q.notifyMu.Lock()
	defer q.notifyMu.Unlock()
	q.mu.Lock()
	_, exists := q.tasks[t.ID]
	q.mu.Unlock()
	if exists {
		q.onUpdate(t)
	}
}
func (q *Queue) start() {
	for {
		q.mu.Lock()
		if q.closed || len(q.active) >= q.maxConcurrent || len(q.pending) == 0 {
			q.mu.Unlock()
			return
		}
		id := q.pending[0]
		q.pending = q.pending[1:]
		t := q.tasks[id]
		if t == nil || t.Status != "queued" {
			q.mu.Unlock()
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		q.active[id] = cancel
		t.Status = "running"
		updateTask(t)
		value := *t
		req := q.requests[id]
		q.wg.Add(1)
		q.mu.Unlock()
		q.notify(value)
		go q.run(ctx, id, req)
	}
}
func (q *Queue) run(ctx context.Context, id string, req Request) {
	defer q.wg.Done()
	result, err := q.runner(ctx, req, func(p Progress) {
		q.mu.Lock()
		t := q.tasks[id]
		if t == nil || t.Status != "running" {
			q.mu.Unlock()
			return
		}
		t.Progress = p
		updateTask(t)
		v := *t
		q.mu.Unlock()
		q.notify(v)
	})
	q.mu.Lock()
	t := q.tasks[id]
	cancel := q.active[id]
	delete(q.active, id)
	if t != nil && t.Status == "running" {
		switch {
		case ctx.Err() != nil:
			t.Status = "cancelled"
		case err != nil:
			t.Status = "failed"
			t.Error = err.Error()
            var failure *Failure
            if errors.As(err, &failure) { t.ErrorCode = failure.Code }
			t.FinalPath = result.FinalPath
		default:
			t.Status = "completed"
			t.Progress.Percent = 100
			t.FinalPath = result.FinalPath
		}
		updateTask(t)
	}
	var value Task
	if t != nil {
		value = *t
	}
	q.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if t != nil {
		q.notify(value)
	}
	q.start()
}
