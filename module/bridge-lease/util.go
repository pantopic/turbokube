package main

import (
	"github.com/pantopic/ext-shard-client/sdk-go"
)

var (
	componentName  = []byte(`default`)
	shardNameKv    = []byte(`kv`)
	shardNameLease = []byte(`lease`)
)

func shardKv() shard_client.Client {
	return shard_client.New(componentName, shardNameKv)
}

func shardLease() shard_client.Client {
	return shard_client.New(componentName, shardNameLease)
}
