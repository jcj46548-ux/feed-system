package feed

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"short-video-feed-system/internal/video"
)

type testRepository struct {
	feedRepository
	getByIDs func([]uint) ([]*video.Video, error)
	latest   func(int, time.Time) ([]*video.Video, error)
}

func (r testRepository) GetByIDs(_ context.Context, ids []uint) ([]*video.Video, error) {
	return r.getByIDs(ids)
}

func (r testRepository) ListLatest(_ context.Context, limit int, before time.Time) ([]*video.Video, error) {
	return r.latest(limit, before)
}

func TestGetVideoByIDsBatchesCacheMisses(t *testing.T) {
	f := NewFeedService(nil, nil, nil)
	f.cacheVideoLocally(videoEntityKey(7), video.Video{ID: 7})
	calls := 0
	f.repo = testRepository{getByIDs: func(ids []uint) ([]*video.Video, error) {
		calls++
		if !slices.Equal(ids, []uint{3, 5, 9}) {
			t.Fatalf("database IDs = %v", ids)
		}
		return []*video.Video{{ID: 5}, {ID: 3}}, nil
	}}
	got, err := f.GetVideoByIDs(context.Background(), []uint{7, 3, 5, 3, 9})
	if err != nil {
		t.Fatal(err)
	}
	var ids []uint
	for _, v := range got {
		ids = append(ids, v.ID)
	}
	if calls != 1 || !slices.Equal(ids, []uint{7, 3, 5, 3}) {
		t.Fatalf("database calls = %d, result IDs = %v", calls, ids)
	}
	if _, err := f.GetVideoByIDs(context.Background(), []uint{3, 5}); err != nil || calls != 1 {
		t.Fatalf("expected warm local cache, database calls = %d, error = %v", calls, err)
	}
}

func TestGetVideoByIDsReturnsDatabaseFailure(t *testing.T) {
	want := errors.New("database offline")
	f := FeedService{repo: testRepository{getByIDs: func([]uint) ([]*video.Video, error) {
		return nil, want
	}}}
	if _, err := f.GetVideoByIDs(context.Background(), []uint{1}); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestListLatestFallsBackWithoutRedis(t *testing.T) {
	before := time.Unix(100, 0)
	for _, hasMore := range []bool{false, true} {
		repo := testRepository{latest: func(limit int, cursor time.Time) ([]*video.Video, error) {
			if limit != 2 || !cursor.Equal(before) {
				t.Fatalf("database limit = %d, cursor = %v", limit, cursor)
			}
			videos := []*video.Video{{ID: 1, CreateTime: before.Add(-time.Second)}}
			if hasMore {
				videos = append(videos, &video.Video{ID: 2})
			}
			return videos, nil
		}}
		f := FeedService{repo: repo, likeRepo: video.NewLikeRepository(nil)}
		got, err := f.ListLatest(context.Background(), 1, before, 0)
		if err != nil || len(got.VideoList) != 1 || got.HasMore != hasMore || got.NextTime != 99000 {
			t.Fatalf("response = %+v, error = %v, want hasMore = %t", got, err, hasMore)
		}
	}
}
