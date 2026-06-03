package applicationrecommendation

import (
	domainrecommendation "SwiftFeed/internal/domain/recommendation"
	"math"
	"testing"
	"time"
)

func TestRankScoreWithUserVector(t *testing.T) {
	// With user vector: similarity*0.70 + hot*0.20 + freshness*0.10
	// similarity=0.8, hotScore=100 (log1p(100)/10 ≈ 0.46), freshness=1.0
	score := rankScore(0.8, 100, 1.0, true)
	expected := 0.8*0.70 + math.Log1p(100)/10*0.20 + 1.0*0.10
	if math.Abs(score-expected) > 0.001 {
		t.Fatalf("expected %f, got %f", expected, score)
	}
}

func TestRankScoreWithoutUserVector(t *testing.T) {
	// Without user vector: hot*0.65 + freshness*0.35
	score := rankScore(0.8, 100, 1.0, false)
	expected := math.Log1p(100)/10*0.65 + 1.0*0.35
	if math.Abs(score-expected) > 0.001 {
		t.Fatalf("expected %f, got %f", expected, score)
	}
}

func TestRankScoreHotScoreCompression(t *testing.T) {
	// log1p compresses large values: log1p(1000)/10 ≈ 0.69, log1p(10000)/10 ≈ 0.92
	small := rankScore(0, 1000, 0, false)
	large := rankScore(0, 10000, 0, false)
	if large <= small {
		t.Fatalf("expected larger hotScore to produce higher rank: small=%f large=%f", small, large)
	}
	// The difference should be compressed (not 10x)
	ratio := large / small
	if ratio > 2.0 {
		t.Fatalf("expected log compression, ratio=%f", ratio)
	}
}

func TestFreshnessScoreDecay(t *testing.T) {
	now := time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC)

	// At time 0: score = 1.0
	score0 := freshnessScore(now, now)
	if math.Abs(score0-1.0) > 0.001 {
		t.Fatalf("expected 1.0 at t=0, got %f", score0)
	}

	// At 72 hours: score = 0.5
	score72 := freshnessScore(now, now.Add(-72*time.Hour))
	if math.Abs(score72-0.5) > 0.001 {
		t.Fatalf("expected 0.5 at t=72h, got %f", score72)
	}

	// At 216 hours (9 days): score ≈ 0.25
	score216 := freshnessScore(now, now.Add(-216*time.Hour))
	if math.Abs(score216-0.25) > 0.01 {
		t.Fatalf("expected ~0.25 at t=216h, got %f", score216)
	}
}

func TestFreshnessScoreZeroTime(t *testing.T) {
	score := freshnessScore(time.Now(), time.Time{})
	if score != 0 {
		t.Fatalf("expected 0 for zero time, got %f", score)
	}
}

func TestRecommendationReason(t *testing.T) {
	if r := recommendationReason(true, 0.1, 10); r != "interest_match" {
		t.Fatalf("expected interest_match, got %s", r)
	}
	if r := recommendationReason(true, 0.01, 10); r != "hot" {
		t.Fatalf("expected hot, got %s", r)
	}
	if r := recommendationReason(false, 0, 0); r != "fresh" {
		t.Fatalf("expected fresh, got %s", r)
	}
}

func TestInterleaveByAuthorDedup(t *testing.T) {
	candidates := []*domainrecommendation.Candidate{
		{VideoID: 1, AuthorID: 100, RankScore: 0.9},
		{VideoID: 2, AuthorID: 100, RankScore: 0.8}, // same author, delayed
		{VideoID: 3, AuthorID: 200, RankScore: 0.7},
		{VideoID: 4, AuthorID: 300, RankScore: 0.6},
	}
	result := interleaveByAuthor(candidates)

	// With 2 authors having 2+1+1 items, dedup should work
	for i := 1; i < len(result); i++ {
		if result[i].AuthorID == result[i-1].AuthorID {
			t.Fatalf("consecutive same author at index %d: authorID=%d", i, result[i].AuthorID)
		}
	}
	if len(result) != 4 {
		t.Fatalf("expected 4 items, got %d", len(result))
	}
}

func TestInterleaveByAuthorAllSame(t *testing.T) {
	candidates := []*domainrecommendation.Candidate{
		{VideoID: 1, AuthorID: 100, RankScore: 0.9},
		{VideoID: 2, AuthorID: 100, RankScore: 0.8},
		{VideoID: 3, AuthorID: 100, RankScore: 0.7},
	}
	result := interleaveByAuthor(candidates)
	// All same author - should still return all items (no infinite loop)
	if len(result) != 3 {
		t.Fatalf("expected 3 items, got %d", len(result))
	}
}

func TestInterleaveByAuthorSmall(t *testing.T) {
	// <= 2 items returns as-is
	candidates := []*domainrecommendation.Candidate{
		{VideoID: 1, AuthorID: 100},
		{VideoID: 2, AuthorID: 100},
	}
	result := interleaveByAuthor(candidates)
	if len(result) != 2 {
		t.Fatalf("expected 2, got %d", len(result))
	}
}

func TestCandidatePoolLimit(t *testing.T) {
	if v := candidatePoolLimit(5); v != 50 { // min is 50
		t.Fatalf("expected 50, got %d", v)
	}
	if v := candidatePoolLimit(10); v != 80 { // 10*8=80
		t.Fatalf("expected 80, got %d", v)
	}
	if v := candidatePoolLimit(100); v != 500 { // max is 500
		t.Fatalf("expected 500, got %d", v)
	}
}

func TestSortCandidates(t *testing.T) {
	now := time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC)
	candidates := []*domainrecommendation.Candidate{
		{VideoID: 1, RankScore: 0.5, PublishedAt: now},
		{VideoID: 2, RankScore: 0.9, PublishedAt: now},
		{VideoID: 3, RankScore: 0.9, PublishedAt: now.Add(-time.Hour)}, // same score, older
	}
	sortCandidates(candidates)

	if candidates[0].VideoID != 2 {
		t.Fatalf("expected VideoID 2 first (highest score + newest), got %d", candidates[0].VideoID)
	}
	if candidates[1].VideoID != 3 {
		t.Fatalf("expected VideoID 3 second (same score, older), got %d", candidates[1].VideoID)
	}
}
