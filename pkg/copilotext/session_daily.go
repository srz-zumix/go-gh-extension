package copilotext

import (
	"sort"
	"time"
)

// SessionDailyUsage reports recorded usage updates by the collector's local date.
type SessionDailyUsage struct {
	Version         int
	UntimedSessions int
	Days            []SessionUsageDay
}

// SessionUsageDay retains independent totals and untruncated model breakdowns.
type SessionUsageDay struct {
	Date               string
	Total              UsageCount
	IncompleteSessions int
	ByModel            []UsageCount
}

type sessionDailyDay struct {
	total      *usageCounter
	models     *usageCounter
	incomplete int
}

type sessionDailyCollector struct {
	days    map[string]*sessionDailyDay
	untimed int
}

type localDateSpan struct {
	date       string
	start, end time.Time
}

type dailyMetricAttribution struct {
	baseline       bool
	baselineTotal  int64
	baselineModels map[string]int64
	pendingTotal   int64
	pendingModels  map[string]int64
	pendingValid   bool
}

func addDailyValue(a, b int64) (int64, bool) {
	if b > 0 && a > int64(^uint64(0)>>1)-b {
		return 0, false
	}
	if b < 0 && a < -int64(^uint64(0)>>1)-1-b {
		return 0, false
	}
	return a + b, true
}

func subtractDailyValue(a, b int64) (int64, bool) {
	if b == -int64(^uint64(0)>>1)-1 {
		if a >= 0 {
			return 0, false
		}
		return a - b, true
	}
	return addDailyValue(a, -b)
}

func newDailyMetricAttribution() *dailyMetricAttribution {
	return &dailyMetricAttribution{pendingModels: make(map[string]int64), pendingValid: true}
}

func (a *dailyMetricAttribution) addRecord(model string, value int64, complete bool) {
	if !complete || value < 0 || !a.pendingValid {
		a.pendingValid = false
		return
	}
	total, ok := addDailyValue(a.pendingTotal, value)
	if !ok {
		a.pendingValid = false
		return
	}
	modelTotal, ok := addDailyValue(a.pendingModels[model], value)
	if !ok {
		a.pendingValid = false
		return
	}
	a.pendingTotal = total
	a.pendingModels[model] = modelTotal
}

func (a *dailyMetricAttribution) snapshot(total int64, models map[string]int64, complete bool) (map[string]int64, bool) {
	if !complete || total < 0 {
		a.baseline = false
		a.resetPending()
		return nil, false
	}
	if !a.baseline {
		a.setBaseline(total, models)
		return nil, false
	}

	residuals := make(map[string]int64)
	totalChange, ok := subtractDailyValue(total, a.baselineTotal)
	if ok {
		totalChange, ok = subtractDailyValue(totalChange, a.pendingTotal)
	}
	var modelChange int64
	if ok && a.pendingValid {
		keys := make(map[string]struct{}, len(a.baselineModels)+len(models)+len(a.pendingModels))
		for key := range a.baselineModels {
			keys[key] = struct{}{}
		}
		for key := range models {
			keys[key] = struct{}{}
		}
		for key := range a.pendingModels {
			keys[key] = struct{}{}
		}
		for key := range keys {
			delta, valid := subtractDailyValue(models[key], a.baselineModels[key])
			if valid {
				delta, valid = subtractDailyValue(delta, a.pendingModels[key])
			}
			if !valid || delta < 0 {
				ok = false
				break
			}
			modelChange, valid = addDailyValue(modelChange, delta)
			if !valid {
				ok = false
				break
			}
			if delta > 0 {
				residuals[key] = delta
			}
		}
	}
	accepted := ok && a.pendingValid && totalChange >= 0 && modelChange == totalChange
	a.setBaseline(total, models)
	if !accepted {
		return nil, false
	}
	return residuals, true
}

func (a *dailyMetricAttribution) setBaseline(total int64, models map[string]int64) {
	a.baseline = true
	a.baselineTotal = total
	a.baselineModels = make(map[string]int64, len(models))
	for key, value := range models {
		a.baselineModels[key] = value
	}
	a.resetPending()
}

func (a *dailyMetricAttribution) resetPending() {
	a.pendingTotal = 0
	a.pendingModels = make(map[string]int64)
	a.pendingValid = true
}

func localDate(t time.Time) string {
	return t.In(time.Local).Format("2006-01-02")
}

func localDateBoundary(at time.Time, backwards bool) time.Time {
	date := localDate(at)
	inside := at
	step := time.Hour
	if backwards {
		step = -step
	}
	outside := inside.Add(step)
	for localDate(outside) == date {
		inside = outside
		outside = inside.Add(step)
	}
	for inside.Sub(outside).Abs() > time.Nanosecond {
		mid := outside.Add(inside.Sub(outside) / 2)
		if localDate(mid) == date {
			inside = mid
		} else {
			outside = mid
		}
	}
	if backwards {
		return inside
	}
	return outside
}

func newSessionDailyCollector() *sessionDailyCollector {
	return &sessionDailyCollector{days: make(map[string]*sessionDailyDay)}
}

func (c *sessionDailyCollector) add(uc *usageCollector, since, until time.Time) {
	spansByDate := make(map[string][]localDateSpan)
	untimed := false
	for _, entry := range uc.entries {
		if entry.at.IsZero() {
			untimed = true
			continue
		}
		if (!since.IsZero() && entry.at.Before(since)) || (!until.IsZero() && !entry.at.Before(until)) {
			continue
		}
		covered := false
		date := localDate(entry.at)
		for _, span := range spansByDate[date] {
			if !entry.at.Before(span.start) && entry.at.Before(span.end) {
				covered = true
				break
			}
		}
		if !covered {
			spansByDate[date] = append(spansByDate[date], localDateSpan{
				date: date, start: localDateBoundary(entry.at, true), end: localDateBoundary(entry.at, false),
			})
		}
	}
	if untimed {
		c.untimed++
	}
	var spans []localDateSpan
	for _, day := range spansByDate {
		spans = append(spans, day...)
	}
	sort.SliceStable(uc.entries, func(i, j int) bool { return uc.entries[i].at.Before(uc.entries[j].at) })
	indices := make([]int, 0, len(spans)*2)
	for i := range spans {
		start, end := spans[i].start, spans[i].end
		if !since.IsZero() && since.After(start) {
			start = since
		}
		if !until.IsZero() && until.Before(end) {
			end = until
		}
		spans[i].start, spans[i].end = start, end
		indices = append(indices,
			sort.Search(len(uc.entries), func(i int) bool { return !uc.entries[i].at.Before(start) }),
			sort.Search(len(uc.entries), func(i int) bool { return !uc.entries[i].at.Before(end) }))
	}
	uc.prepareFolds(indices)
	usages := make(map[string]SessionUsage)
	modelUsages := dailyModelUsage(uc.entries, since, until)
	for _, span := range spans {
		start, end := span.start, span.end
		usage, found := uc.resultWithin(start, end)
		if !found {
			continue
		}
		first := sort.Search(len(uc.entries), func(i int) bool { return !uc.entries[i].at.Before(start) })
		last := sort.Search(len(uc.entries), func(i int) bool { return !uc.entries[i].at.Before(end) })
		incomplete := false
		for _, entry := range uc.entries[first:last] {
			incomplete = incomplete || entry.dailyIncomplete
		}
		combined := usages[span.date]
		usage.Models = nil
		combined.add(usage)
		combined.Incomplete = combined.Incomplete || incomplete
		usages[span.date] = combined
	}
	for date, usage := range usages {
		day := c.days[date]
		if day == nil {
			day = &sessionDailyDay{total: newUsageCounter(), models: newUsageCounter()}
			c.days[date] = day
		}
		day.total.add("", usage)
		if usage.Incomplete {
			day.incomplete++
		}
		for model, value := range modelUsages[date] {
			day.models.add(model, value)
		}
	}
}

func dailyModelUsage(entries []usageEntry, since, until time.Time) map[string]map[string]SessionUsage {
	result := make(map[string]map[string]SessionUsage)
	aiu := newDailyMetricAttribution()
	var tokens [len(dailyTokenTypes)]*dailyMetricAttribution
	for i := range tokens {
		tokens[i] = newDailyMetricAttribution()
	}
	inWindow := func(at time.Time) bool {
		return !at.IsZero() && (since.IsZero() || !at.Before(since)) && (until.IsZero() || at.Before(until))
	}
	add := func(date, model string, usage SessionUsage) {
		byModel := result[date]
		if byModel == nil {
			byModel = make(map[string]SessionUsage)
			result[date] = byModel
		}
		entry := byModel[model]
		entry.add(usage)
		byModel[model] = entry
	}
	for _, entry := range entries {
		if entry.snapshot == nil {
			aiu.addRecord(entry.model, entry.dailyRecord.aiuNano, entry.dailyRecord.aiuComplete)
			for i, attribution := range tokens {
				attribution.addRecord(entry.model, entry.dailyRecord.tokens[i], entry.dailyRecord.tokensComplete)
			}
			if !inWindow(entry.at) {
				continue
			}
			add(localDate(entry.at), entry.model, entry.record)
			continue
		}

		residualAIU, acceptedAIU := aiu.snapshot(
			entry.dailySnapshot.aiuTotal, entry.dailySnapshot.aiuModels,
			entry.dailySnapshot.aiuTotalPresent && entry.dailySnapshot.aiuComplete,
		)
		if acceptedAIU && inWindow(entry.at) {
			for model, value := range residualAIU {
				add(localDate(entry.at), model, SessionUsage{AIU: float64(value) / 1e9})
			}
		}
		// Reconcile each token category independently so that residuals keep their
		// category instead of being reported as input tokens.
		tokensComplete := entry.dailySnapshot.tokensPresent && entry.dailySnapshot.tokensComplete
		for i, attribution := range tokens {
			var models map[string]int64
			if entry.dailySnapshot.tokensModels != nil {
				models = make(map[string]int64, len(entry.dailySnapshot.tokensModels))
				for model, values := range entry.dailySnapshot.tokensModels {
					models[model] = values[i]
				}
			}
			residual, accepted := attribution.snapshot(entry.dailySnapshot.tokensTotal[i], models, tokensComplete)
			if !accepted || !inWindow(entry.at) {
				continue
			}
			for model, value := range residual {
				var usage SessionUsage
				switch i {
				case dailyTokenInput:
					usage.InputTokens = value
				case dailyTokenCacheRead:
					usage.CacheReadTokens = value
				case dailyTokenCacheWrite:
					usage.CacheWriteTokens = value
				case dailyTokenOutput:
					usage.OutputTokens = value
				}
				add(localDate(entry.at), model, usage)
			}
		}
	}
	return result
}

func (c *sessionDailyCollector) finish() *SessionDailyUsage {
	result := &SessionDailyUsage{Version: 1, UntimedSessions: c.untimed, Days: []SessionUsageDay{}}
	for date, day := range c.days {
		result.Days = append(result.Days, SessionUsageDay{
			Date: date, Total: day.total.finish(0)[0], IncompleteSessions: day.incomplete,
			ByModel: day.models.finish(0),
		})
	}
	sort.Slice(result.Days, func(i, j int) bool { return result.Days[i].Date < result.Days[j].Date })
	return result
}
