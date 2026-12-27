package feed

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"short-video-feed-system/internal/video"
)

func (f *FeedService) GetVideoByIDs(ctx context.Context, videoIDs []uint) ([]*video.Video, error) {
	videoMap := make(map[uint]*video.Video, len(videoIDs))
	seen := make(map[uint]bool, len(videoIDs))
	var missing []uint
	var keys []string
	for _, id := range videoIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		key := videoEntityKey(id)
		if f.localcache != nil {
			if cached, ok := f.localcache.Get(key); ok {
				if v, ok := cached.(video.Video); ok {
					videoMap[id] = &v
					continue
				}
			}
		}
		missing = append(missing, id)
		keys = append(keys, key)
	}

	if f.rediscache != nil && len(missing) > 0 {
		cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		values, err := f.rediscache.MGet(cacheCtx, keys...)
		cancel()

		if err == nil {
			unresolved := missing[:0]
			for i, id := range missing {
				raw, ok := values[i].(string)
				var v video.Video
				if !ok || json.Unmarshal([]byte(raw), &v) != nil || v.ID != id {
					unresolved = append(unresolved, id)
					continue
				}
				videoMap[id] = &v
				f.cacheVideoLocally(keys[i], v)
			}
			missing = unresolved
		}
	}

	if len(missing) > 0 {
		videos, err := f.repo.GetByIDs(ctx, missing)
		if err != nil {
			return nil, err
		}
		entries := make(map[string][]byte, len(videos))
		for _, v := range videos {
			videoMap[v.ID] = v
			key := videoEntityKey(v.ID)
			f.cacheVideoLocally(key, *v)
			if f.rediscache != nil {
				if raw, err := json.Marshal(v); err == nil {
					entries[key] = raw
				}
			}
		}
		if len(entries) > 0 {
			cacheCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
			_ = f.rediscache.SetBatchBytes(cacheCtx, entries, time.Hour)
			cancel()
		}
	}
	return buildOrderedResult(videoIDs, videoMap), nil
}

func videoEntityKey(id uint) string {
	return "video:entity:" + strconv.FormatUint(uint64(id), 10)
}

func (f *FeedService) cacheVideoLocally(key string, v video.Video) {
	if f.localcache != nil {
		f.localcache.Set(key, v, 5*time.Second)
	}
}

func buildOrderedResult(orderedIDs []uint, dataMap map[uint]*video.Video) []*video.Video {
	res := make([]*video.Video, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		if v := dataMap[id]; v != nil {
			res = append(res, v)
		}
	}
	return res
}
