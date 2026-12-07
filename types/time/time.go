package time

import (
	"sort"
	"time"
)

// Now returns the current time in UTC with no monotonic component.
func Now() time.Time {
	return Canonical(time.Now())
}

// Canonical returns UTC time with no monotonic component.
// Stripping the monotonic component is for time equality.
// See https://github.com/tendermint/tendermint/pull/2203#discussion_r215064334
func Canonical(t time.Time) time.Time {
	return t.Round(0).UTC()
}

// WeightedTime for computing a median.
type WeightedTime struct {
	Time   time.Time
	Weight int64
}

// NewWeightedTime with time and weight.
func NewWeightedTime(time time.Time, weight int64) *WeightedTime {
	return &WeightedTime{
		Time:   time,
		Weight: weight,
	}
}

// WeightedMedian returns the earliest time whose cumulative weight is strictly
// greater than half the total voting power.
func WeightedMedian(weightedTimes []*WeightedTime, totalVotingPower int64) time.Time {
	return weightedMedian(weightedTimes, totalVotingPower, false)
}

// WeightedMedianLegacy preserves UnixNano ordering and the inclusive crossing
// rule for historical blocks.
func WeightedMedianLegacy(weightedTimes []*WeightedTime, totalVotingPower int64) time.Time {
	return weightedMedian(weightedTimes, totalVotingPower, true)
}

func weightedMedian(weightedTimes []*WeightedTime, totalVotingPower int64, legacy bool) (res time.Time) {
	median := totalVotingPower / 2

	sort.Slice(weightedTimes, func(i, j int) bool {
		if weightedTimes[i] == nil {
			return false
		}
		if weightedTimes[j] == nil {
			return true
		}
		if legacy {
			return weightedTimes[i].Time.UnixNano() < weightedTimes[j].Time.UnixNano()
		}
		return weightedTimes[i].Time.Before(weightedTimes[j].Time)
	})

	for _, weightedTime := range weightedTimes {
		if weightedTime != nil {
			if median < weightedTime.Weight || (legacy && median == weightedTime.Weight) {
				res = weightedTime.Time
				break
			}
			median -= weightedTime.Weight
		}
	}
	return
}
