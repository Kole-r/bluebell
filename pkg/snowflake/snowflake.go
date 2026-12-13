package snowflake

import (
	"time"

	sf "github.com/bwmarrin/snowflake"
)

var node *sf.Node

// Init 在服务启动时调用，集群中每个实例须使用不同的 machineID。
func Init(startTime string, machineID int64) error {
	st, err := time.Parse(time.DateOnly, startTime)
	if err != nil {
		return err
	}

	sf.Epoch = st.UnixMilli()
	n, err := sf.NewNode(machineID)
	if err != nil {
		return err
	}
	node = n
	return nil
}

// GenID 在 Init 成功后生成雪花 ID。
func GenID() int64 {
	return node.Generate().Int64()
}
