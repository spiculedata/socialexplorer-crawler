package dapr

import (
	"testing"

	"github.com/researchaccelerator-hub/telegram-scraper/common"
	"github.com/stretchr/testify/assert"
)

// TestMergeConfigWithJobData_ClampsJobControlledLimits verifies that every
// job-controlled numeric limit is clamped to the operator-set maximum, that
// in-range values pass through untouched, and that zero values keep inheriting
// the operator CLI configuration. Out-of-range payloads previously copied
// straight into the config, letting one job exhaust memory or start an
// unbounded crawl.
func TestMergeConfigWithJobData_ClampsJobControlledLimits(t *testing.T) {
	tests := []struct {
		name    string
		jobData JobData
		base    common.CrawlerConfig
		check   func(t *testing.T, got common.CrawlerConfig)
	}{
		{
			name:    "maxDepth above maximum is clamped",
			jobData: JobData{MaxDepth: 500},
			base:    common.CrawlerConfig{MaxDepth: 2},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobMaxDepth, got.MaxDepth)
			},
		},
		{
			name:    "negative maxDepth with unbounded CLI value is clamped to maximum",
			jobData: JobData{MaxDepth: -3},
			base:    common.CrawlerConfig{MaxDepth: -1},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobMaxDepth, got.MaxDepth)
			},
		},
		{
			name:    "negative maxDepth with bounded CLI value falls back to CLI value",
			jobData: JobData{MaxDepth: -3},
			base:    common.CrawlerConfig{MaxDepth: 3},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 3, got.MaxDepth)
			},
		},
		{
			name:    "maxDepth zero inherits CLI value",
			jobData: JobData{},
			base:    common.CrawlerConfig{MaxDepth: 4},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 4, got.MaxDepth)
			},
		},
		{
			name:    "maxDepth in range passes through",
			jobData: JobData{MaxDepth: 5},
			base:    common.CrawlerConfig{MaxDepth: 2},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 5, got.MaxDepth)
			},
		},
		{
			name:    "concurrency above maximum is clamped",
			jobData: JobData{Concurrency: 100000},
			base:    common.CrawlerConfig{Concurrency: 1},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobConcurrency, got.Concurrency)
			},
		},
		{
			name:    "negative concurrency falls back to CLI value",
			jobData: JobData{Concurrency: -8},
			base:    common.CrawlerConfig{Concurrency: 4},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 4, got.Concurrency)
			},
		},
		{
			name:    "concurrency in range passes through",
			jobData: JobData{Concurrency: 8},
			base:    common.CrawlerConfig{Concurrency: 1},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 8, got.Concurrency)
			},
		},
		{
			name:    "maxPosts above maximum is clamped",
			jobData: JobData{MaxPosts: 9999999},
			base:    common.CrawlerConfig{MaxPosts: 100},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobMaxPosts, got.MaxPosts)
			},
		},
		{
			name:    "negative maxPosts with unbounded CLI default cannot request unlimited history",
			jobData: JobData{MaxPosts: -1},
			base:    common.CrawlerConfig{MaxPosts: -1},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobMaxPosts, got.MaxPosts)
			},
		},
		{
			name:    "negative maxPosts with bounded CLI value falls back to CLI value",
			jobData: JobData{MaxPosts: -7},
			base:    common.CrawlerConfig{MaxPosts: 250},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 250, got.MaxPosts)
			},
		},
		{
			name:    "maxPages above maximum is clamped",
			jobData: JobData{MaxPages: 5000000},
			base:    common.CrawlerConfig{MaxPages: 1000},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobMaxPages, got.MaxPages)
			},
		},
		{
			name:    "negative maxPages falls back to CLI value",
			jobData: JobData{MaxPages: -2},
			base:    common.CrawlerConfig{MaxPages: 108000},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 108000, got.MaxPages)
			},
		},
		{
			name:    "sampleSize above maximum is clamped",
			jobData: JobData{SampleSize: 2000000},
			base:    common.CrawlerConfig{SampleSize: 100},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, maxJobSampleSize, got.SampleSize)
			},
		},
		{
			name:    "sampleSize in range passes through",
			jobData: JobData{SampleSize: 50},
			base:    common.CrawlerConfig{},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 50, got.SampleSize)
			},
		},
		{
			name:    "minChannelVideos above maximum is clamped",
			jobData: JobData{MinChannelVideos: 9999999},
			base:    common.CrawlerConfig{MinChannelVideos: 10},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, int64(maxJobMinChannelVideos), got.MinChannelVideos)
			},
		},
		{
			name:    "minChannelVideos in range passes through",
			jobData: JobData{MinChannelVideos: 25},
			base:    common.CrawlerConfig{MinChannelVideos: 10},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, int64(25), got.MinChannelVideos)
			},
		},
		{
			name: "bounded payload passes through unmodified",
			jobData: JobData{
				MaxDepth:         3,
				Concurrency:      4,
				MaxPosts:         500,
				MaxPages:         2000,
				SampleSize:       100,
				MinChannelVideos: 20,
			},
			base: common.CrawlerConfig{
				MaxDepth:         1,
				Concurrency:      1,
				MaxPosts:         -1,
				MaxPages:         108000,
				SampleSize:       0,
				MinChannelVideos: 10,
			},
			check: func(t *testing.T, got common.CrawlerConfig) {
				assert.Equal(t, 3, got.MaxDepth)
				assert.Equal(t, 4, got.Concurrency)
				assert.Equal(t, 500, got.MaxPosts)
				assert.Equal(t, 2000, got.MaxPages)
				assert.Equal(t, 100, got.SampleSize)
				assert.Equal(t, int64(20), got.MinChannelVideos)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeConfigWithJobData(tt.base, tt.jobData)
			tt.check(t, got)
		})
	}
}
