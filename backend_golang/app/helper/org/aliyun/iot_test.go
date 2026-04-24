package aliyun

import (
	"context"
	"fmt"
	"testing"
)

func TestAliyun(t *testing.T) {
	ctx := context.Background()

	aliyun := NewAliyun(&Config{
		AccessKey:    "",
		AccessSecret: "",
		Region:       "cn-shanghai",
	})
	iot := NewIotManager(ctx, *aliyun, &IotConfig{
		InstanceId: "",
		ProductKey: "",
		DeviceName: "",
	})
	err := iot.Publish(AliyunTopicUserGet, "haha")
	if err != nil {
		fmt.Println(err)
	}
}
