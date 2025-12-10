package metrics

func (m *Metrics) UpdateTaskCount(count int) {
	m.Redis.Set(ctx, "metrics: task_count", count, 0)
}

func (m *Metrics) GetTaskCount() (int, error) {
	return m.Redis.Get(ctx, "metrics: task_count").Int()
}

func (m *Metrics) WSConnected() {
	m.Redis.Incr(ctx, "metrics:ws_active")
}

func (m *Metrics) WSDisconnected() {
	m.Redis.Decr(ctx, "metrics:ws_active")
}

func (m *Metrics) GetActiveWS() (int, error) {
	return m.Redis.Get(ctx, "metrics:ws_active").Int()
}
