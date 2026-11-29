package kea

import "context"

type ConfigFile struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

func WriteConfig(ctx context.Context, trans Transport) (*ConfigFile, error) {
	return ExecWithResponse[ConfigFile](ctx, trans, "config-write", nil)
}
