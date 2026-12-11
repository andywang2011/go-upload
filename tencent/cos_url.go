package tencent

import (
	"fmt"
	"net/url"
	"strings"

	upload "github.com/andywang2011/go-upload"
)

func cosBucketURL(cfg upload.COSConfig) (*url.URL, error) {
	if cfg.BaseURL != "" {
		u, err := url.Parse(strings.TrimSuffix(cfg.BaseURL, "/"))
		if err != nil {
			return nil, err
		}
		return u, nil
	}
	region := cfg.RegionOrDefault()
	bucket := cfg.Bucket
	if cfg.AppID != "" && !strings.Contains(bucket, "-") {
		bucket = fmt.Sprintf("%s-%s", bucket, cfg.AppID)
	}
	raw := fmt.Sprintf("https://%s.cos.%s.myqcloud.com", bucket, region)
	return url.Parse(raw)
}
