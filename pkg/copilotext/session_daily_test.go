package copilotext

import (
	"math"
	"testing"
	"time"
)

func TestDailyUsageKeepsWindowEligibilityAndSnapshotDeltas(t *testing.T) {
	old := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = old })
	root := t.TempDir()
	events := `{"type":"permission.requested","timestamp":"2030-01-01T10:00:00Z","data":{"requestId":"r","agentMode":"plan","permissionRequest":{"kind":"write"}}}
{"type":"session.usage_record","id":"a","timestamp":"2030-01-01T11:00:00Z","data":{"usage":{"model":"model-a","inputTokens":12,"outputTokens":3,"copilotUsage":{"totalNanoAiu":1000000000}}}}
{"type":"session.usage_checkpoint","timestamp":"2030-01-02T11:00:00Z","data":{"totalNanoAiu":3000000000}}
`
	writeSessionDir(t, root, "session-a", "id: session-a\ncwd: /repo/a\n", events)
	stats, err := CollectPermissionStats(PermissionStatsOptions{
		Root: root, IncludeDailyUsage: true, UsageByAgentMode: true, AgentMode: []string{"plan"}, Top: 1,
		Since: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		Until: time.Date(2030, 1, 3, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}

	daily := stats.DailyUsage
	if daily == nil || daily.Version != 1 || len(daily.Days) != 2 {
		t.Fatalf("daily usage = %+v", daily)
	}

	first, second := daily.Days[0], daily.Days[1]
	if first.Date != "2030-01-01" || first.Total.Sessions != 1 || first.Total.AIU != 1 ||
		first.Total.Requests != 1 || len(first.ByModel) != 1 || first.ByModel[0].Key != "model-a" {
		t.Fatalf("first day = %+v", first)
	}
	if second.Date != "2030-01-02" || second.Total.Sessions != 1 || second.Total.AIU != 2 ||
		second.Total.Requests != 0 || second.IncompleteSessions != 1 || len(second.ByModel) != 0 {
		t.Fatalf("snapshot day = %+v", second)
	}
	if first.Total.AIU+second.Total.AIU != stats.UsageAIU {
		t.Fatal("daily AIU does not reconcile with the full-window total")
	}
}

func TestDailyUsageMidnightClockTransition(t *testing.T) {
	location, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = location
	t.Cleanup(func() { time.Local = old })
	root := t.TempDir()
	events := `{"type":"session.usage_record","id":"a","timestamp":"2026-09-06T03:30:00Z","data":{"usage":{"model":"model-a","copilotUsage":{"totalNanoAiu":1000000000}}}}
{"type":"session.usage_record","id":"b","timestamp":"2026-09-07T02:30:00Z","data":{"usage":{"model":"model-a","copilotUsage":{"totalNanoAiu":2000000000}}}}
`
	writeSessionDir(t, root, "session-a", "id: session-a\ncwd: /repo/a\n", events)
	stats, err := CollectPermissionStats(PermissionStatsOptions{Root: root, IncludeDailyUsage: true})
	if err != nil {
		t.Fatal(err)
	}
	days := stats.DailyUsage.Days
	if len(days) != 2 || days[0].Date != "2026-09-05" || days[0].Total.AIU != 1 ||
		days[1].Date != "2026-09-06" || days[1].Total.AIU != 2 {
		t.Fatalf("daily usage around midnight DST = %+v", days)
	}
}

func TestDailyUsageDoesNotAttributeSnapshotCatchupToModel(t *testing.T) {
	old := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = old })
	root := t.TempDir()
	events := `{"type":"session.usage_checkpoint","timestamp":"2031-02-01T22:00:00Z","data":{"totalNanoAiu":40000000000,"modelMetrics":{"model-a":{"requests":{"count":10},"totalNanoAiu":10000000000}}}}
{"type":"session.usage_record","id":"record-a","timestamp":"2031-02-02T10:00:00Z","data":{"usage":{"model":"model-a","copilotUsage":{"totalNanoAiu":2000000000}}}}
{"type":"session.usage_record","id":"record-b","timestamp":"2031-02-02T11:00:00Z","data":{"usage":{"model":"model-a","copilotUsage":{"totalNanoAiu":1000000000}}}}
{"type":"session.usage_checkpoint","timestamp":"2031-02-02T12:00:00Z","data":{"totalNanoAiu":43000000000}}
{"type":"session.shutdown","timestamp":"2031-02-02T23:00:00Z","data":{"totalNanoAiu":43000000000,"modelMetrics":{"model-a":{"requests":{"count":20},"totalNanoAiu":25000000000}}}}
`
	writeSessionDir(t, root, "session-a", "id: session-a\ncwd: /repo/a\n", events)

	stats, err := CollectPermissionStats(PermissionStatsOptions{
		Root: root, IncludeDailyUsage: true,
		Since: time.Date(2031, 2, 2, 0, 0, 0, 0, time.UTC),
		Until: time.Date(2031, 2, 3, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	days := stats.DailyUsage.Days
	if len(days) != 1 {
		t.Fatalf("daily usage = %+v", days)
	}
	day := days[0]
	if math.Abs(day.Total.AIU-3) > 1e-9 {
		t.Fatalf("daily total AIU = %v, want 3", day.Total.AIU)
	}
	if len(day.ByModel) != 1 || day.ByModel[0].Key != "model-a" ||
		math.Abs(day.ByModel[0].AIU-3) > 1e-9 || day.ByModel[0].Requests != 2 || day.ByModel[0].Sessions != 1 {
		t.Fatalf("daily model attribution = %+v, want AIU 3, 2 requests, and 1 session", day.ByModel)
	}
	if day.IncompleteSessions != 1 {
		t.Fatalf("incomplete sessions = %d, want 1", day.IncompleteSessions)
	}
}

func TestDailyUsageReconcilesCompleteSnapshotResiduals(t *testing.T) {
	old := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = old })
	root := t.TempDir()
	events := `{"type":"session.usage_checkpoint","timestamp":"2030-01-01T23:00:00Z","data":{"totalNanoAiu":10000000000,"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}},"modelMetrics":{"model-a":{"requests":{"count":0,"cost":0},"totalNanoAiu":10000000000,"usage":{"inputTokens":100,"cacheReadTokens":0,"cacheWriteTokens":0,"outputTokens":0},"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}}}}}}
{"type":"session.usage_record","id":"record-a","timestamp":"2030-01-02T10:00:00Z","data":{"usage":{"model":"model-a","inputTokens":10,"outputTokens":0,"copilotUsage":{"totalNanoAiu":2000000000,"tokenDetails":[{"tokenType":"input","tokenCount":10},{"tokenType":"cache_read","tokenCount":0},{"tokenType":"cache_write","tokenCount":0},{"tokenType":"output","tokenCount":0}]}}}}
{"type":"session.shutdown","timestamp":"2030-01-02T23:00:00Z","data":{"totalNanoAiu":13000000000,"tokenDetails":{"input":{"tokenCount":115},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}},"modelMetrics":{"model-a":{"requests":{"count":50,"cost":0},"totalNanoAiu":13000000000,"usage":{"inputTokens":115,"cacheReadTokens":0,"cacheWriteTokens":0,"outputTokens":0},"tokenDetails":{"input":{"tokenCount":115},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}}}}}}
`
	writeSessionDir(t, root, "session-a", "id: session-a\ncwd: /repo/a\n", events)
	stats, err := CollectPermissionStats(PermissionStatsOptions{
		Root: root, IncludeDailyUsage: true,
		Since: time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC),
		Until: time.Date(2030, 1, 3, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	days := stats.DailyUsage.Days
	if len(days) != 1 || len(days[0].ByModel) != 1 {
		t.Fatalf("daily usage = %+v", stats.DailyUsage)
	}
	model := days[0].ByModel[0]
	if math.Abs(model.AIU-3) > 1e-9 || model.InputTokens != 15 || model.Requests != 1 {
		t.Fatalf("model usage = %+v, want AIU 3, 15 tokens, and 1 request", model)
	}
}

func TestDailyUsageKeepsSnapshotResidualTokenCategories(t *testing.T) {
	old := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = old })
	root := t.TempDir()
	events := `{"type":"session.usage_checkpoint","timestamp":"2030-01-01T23:00:00Z","data":{"totalNanoAiu":1000000000,"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}},"modelMetrics":{"model-a":{"requests":{"count":0,"cost":0},"totalNanoAiu":1000000000,"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":0},"cache_write":{"tokenCount":0},"output":{"tokenCount":0}}}}}}
{"type":"session.shutdown","timestamp":"2030-01-02T23:00:00Z","data":{"totalNanoAiu":1000000000,"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":2},"cache_write":{"tokenCount":0},"output":{"tokenCount":5}},"modelMetrics":{"model-a":{"requests":{"count":1,"cost":0},"totalNanoAiu":1000000000,"tokenDetails":{"input":{"tokenCount":100},"cache_read":{"tokenCount":2},"cache_write":{"tokenCount":0},"output":{"tokenCount":5}}}}}}
`
	writeSessionDir(t, root, "session-a", "id: session-a\ncwd: /repo/a\n", events)
	stats, err := CollectPermissionStats(PermissionStatsOptions{
		Root: root, IncludeDailyUsage: true,
		Since: time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC),
		Until: time.Date(2030, 1, 3, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	days := stats.DailyUsage.Days
	if len(days) != 1 || len(days[0].ByModel) != 1 {
		t.Fatalf("daily usage = %+v", stats.DailyUsage)
	}
	model := days[0].ByModel[0]
	if model.InputTokens != 0 || model.CacheReadTokens != 2 || model.OutputTokens != 5 {
		t.Fatalf("model usage = %+v, want 0 input, 2 cache read, and 5 output tokens", model)
	}
}
