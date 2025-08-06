#!/bin/bash

# 编译 server
go build -o Server ./server/main

# 编译 client（如果需要）
go build -o Client ./client/main

echo "编译完成"

