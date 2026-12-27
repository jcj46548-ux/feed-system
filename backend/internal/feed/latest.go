package feed

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"short-video-feed-system/internal/video"

	redis "github.com/redis/go-redis/v9"
)

// 查询最新视频 (冷热分离 + 游标分页)
func (f *FeedService) ListLatest(ctx context.Context, limit int, latestBefore time.Time, viewerAccountID uint) (ListLatestResponse, error) {
	const timeline = "feed:global_timeline"
	cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	zsetTail, err := f.rediscache.ZRangeWithScores(cacheCtx, timeline, 0, 0)
	cancel()
	if err != nil {
		return f.listLatestFromDB(ctx, limit, latestBefore, viewerAccountID)
	}
	if len(zsetTail) == 0 {
		_, _, _ = f.requestGroup.Do("sf:fallback:global_timeline_rebuild", func() (interface{}, error) {
			videos, err := f.repo.ListLatest(ctx, 1000, time.Time{})
			if err != nil || len(videos) == 0 {
				return nil, err
			}
			elements := make([]redis.Z, 0, len(videos))
			for _, vid := range videos {
				elements = append(elements, redis.Z{
					Score:  float64(vid.CreateTime.UnixMilli()),
					Member: strconv.FormatUint(uint64(vid.ID), 10),
				})
			}
			cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
			defer cancel()
			return nil, f.rediscache.ZAdd(cacheCtx, timeline, elements...)
		})
		// Serve the requested page even if rebuilding the timeline failed.
		return f.listLatestFromDB(ctx, limit, latestBefore, viewerAccountID)
	}

	watermark := int64(zsetTail[0].Score)
	reqTime := time.Now().UnixMilli()
	if !latestBefore.IsZero() {
		reqTime = latestBefore.UnixMilli()
	}

	var baseVideos []*video.Video

	if reqTime <= watermark {
		//冷数据降级查库

		// 针对个别用户的防并发（此时可以用时间戳做锁，因为冷尾流量极小）
		sfKey := fmt.Sprintf("sf:cold:listLatest:%d:%d", limit, reqTime)
		v, err, _ := f.requestGroup.Do(sfKey, func() (interface{}, error) {
			return f.repo.ListLatest(ctx, limit, latestBefore)
		})
		if err != nil {
			return ListLatestResponse{}, err
		}
		baseVideos = v.([]*video.Video)
		// 不回写 ZSET，防止冷数据污染热点时间线

	} else {
		// 热数据直接查redis
		maxScore := "+inf"
		if !latestBefore.IsZero() {
			maxScore = fmt.Sprintf("%d", reqTime-1) // 防重复
		}

		cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		videoIDsStr, err := f.rediscache.ZRevRangeByScore(cacheCtx, timeline, maxScore, "-inf", 0, int64(limit))
		cancel()
		if err != nil {
			return f.listLatestFromDB(ctx, limit, latestBefore, viewerAccountID)
		}

		var videoIDs []uint
		for _, idStr := range videoIDsStr {
			if id, err := strconv.ParseUint(idStr, 10, 64); err == nil {
				videoIDs = append(videoIDs, uint(id))
			}
		}

		if len(videoIDs) > 0 {
			baseVideos, err = f.GetVideoByIDs(ctx, videoIDs)
			if err != nil {
				return ListLatestResponse{}, err
			}
		}

		// 刚好击穿了冷热边界
		if len(baseVideos) < limit {
			remainLimit := limit - len(baseVideos) // 计算还差几个

			var coldCursor time.Time
			if len(baseVideos) > 0 {
				coldCursor = baseVideos[len(baseVideos)-1].CreateTime
			} else {
				coldCursor = latestBefore
			}

			sfKey := fmt.Sprintf("sf:stitch:listLatest:%d:%d", remainLimit, coldCursor.UnixMilli())
			v, err, _ := f.requestGroup.Do(sfKey, func() (interface{}, error) {
				return f.repo.ListLatest(ctx, remainLimit, coldCursor)
			})

			if err != nil {
				return ListLatestResponse{}, err
			}
			baseVideos = append(baseVideos, v.([]*video.Video)...)
		}
	}

	return f.latestResponse(ctx, baseVideos, limit, viewerAccountID)
}

func (f *FeedService) listLatestFromDB(ctx context.Context, limit int, before time.Time, viewerAccountID uint) (ListLatestResponse, error) {
	videos, err := f.repo.ListLatest(ctx, limit+1, before)
	if err != nil {
		return ListLatestResponse{}, err
	}
	hasMore := len(videos) > limit
	if hasMore {
		videos = videos[:limit]
	}
	resp, err := f.latestResponse(ctx, videos, limit, viewerAccountID)
	resp.HasMore = hasMore
	return resp, err
}

func (f *FeedService) latestResponse(ctx context.Context, baseVideos []*video.Video, limit int, viewerAccountID uint) (ListLatestResponse, error) {
	var nextTime int64
	if len(baseVideos) > 0 {
		// 将本页最后一条视频的时间作为下一次请求的游标
		nextTime = baseVideos[len(baseVideos)-1].CreateTime.UnixMilli()
	}

	feedVideos, err := f.buildFeedVideos(ctx, baseVideos, viewerAccountID)
	if err != nil {
		return ListLatestResponse{}, err
	}

	return ListLatestResponse{
		VideoList: feedVideos,
		NextTime:  nextTime,
		HasMore:   len(baseVideos) == limit,
	}, nil
}
