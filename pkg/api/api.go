package api

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"resty.dev/v3"
)

type API struct {
	panelVersion   string
	client         *resty.Client
	releaseBaseURL string
}

func NewAPI(panelVersion, locale string, url ...string) *API {
	if len(panelVersion) == 0 {
		panic("panel version is required")
	}
	if len(url) == 0 || url[0] == "" {
		url = []string{"https://raw.githubusercontent.com/Hong98/acepanel-store/main/api"}
	}

	hostInfo, err := host.Info()
	if err != nil {
		log.Fatalf("failed to get host info: %v", err)
	}

	client := resty.New()
	client.SetRetryCount(3)
	client.SetTimeout(10 * time.Second)
	client.SetBaseURL(url[0])
	client.SetHeader(
		"User-Agent",
		fmt.Sprintf("acepanel/%s/%s %s/%s arch/%s kernel/%s",
			panelVersion, locale, hostInfo.Platform, hostInfo.PlatformVersion, hostInfo.KernelArch, hostInfo.KernelVersion,
		),
	)
	client.SetQueryParam("locale", locale)

	return &API{
		panelVersion:   panelVersion,
		client:         client,
		releaseBaseURL: "https://api.github.com/repos/Hong98/acepanel/releases",
	}
}

func (r *API) callback(path string) error {
	// 静态仓库（如 GitHub raw）不支持 POST 回调，直接跳过
	if !strings.Contains(r.client.BaseURL(), "api.acepanel.net") {
		return nil
	}
	resp, err := r.client.R().Post(path)
	if err != nil {
		return err
	}
	if !resp.IsStatusSuccess() {
		return fmt.Errorf("failed to post %s: %s", path, resp.String())
	}

	return nil
}

func get[T any](r *API, path string, query map[string]string) (*T, error) {
	var result struct {
		Data T `json:"data"`
	}
	resp, err := r.client.R().SetQueryParams(query).Get(path)
	if err != nil {
		return nil, err
	}
	if !resp.IsStatusSuccess() {
		return nil, fmt.Errorf("failed to get %s: %s", path, resp.String())
	}
	if err = json.Unmarshal(resp.Bytes(), &result); err != nil {
		return nil, fmt.Errorf("failed to decode %s: %w", path, err)
	}

	return &result.Data, nil
}
