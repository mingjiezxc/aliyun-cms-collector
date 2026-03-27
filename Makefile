.PHONY: all build  run  docker help release clean
BIN_FILE=aliyun-collection
DIST_DIR=dist
PLATFORMS="linux/amd64" "linux/arm64" "darwin/amd64" "darwin/arm64" "windows/amd64"

all: build docker
push: build pushGithub
run: runBuild runStart

build:
	# build os alpine file: go build -a -installsuffix cgo -o "${BIN_FILE}"
	@CGO_ENABLED=0 go build -a -installsuffix cgo -o "${BIN_FILE}"
	
test:
	@go test

runBuild:
	@go build -o "${BIN_FILE}"

runStart:
	@./"${BIN_FILE}"

docker:
	@docker build -t "${BIN_FILE}":latest .

pushGithub:
	# push 至 gitlab
	@  git add . ; git commit -m "up `cat commit_msg.txt`"; git push



clean:
	@rm -rf $(DIST_DIR)
	@rm -f $(BIN_FILE)

release: clean
	@echo "Building release binaries..."
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*}; \
		GOARCH=$${platform#*/}; \
		OUTPUT=$(DIST_DIR)/$(BIN_FILE)-$${GOOS}-$${GOARCH}; \
		if [ "$${GOOS}" = "windows" ]; then OUTPUT=$${OUTPUT}.exe; fi; \
		echo "  -> $$OUTPUT"; \
		CGO_ENABLED=0 GOOS=$${GOOS} GOARCH=$${GOARCH} go build -a -installsuffix cgo -o $$OUTPUT .; \
	done
	@echo "Release build completed in $(DIST_DIR)/"

help:
	@echo "make 格式化go代码 并编译生成二进制文件"
	@echo "make build 编译go代码生成二进制文件"
	@echo "make test 执行测试case"
	@echo "make run 直接运行程序"
	@echo "make docker 构建docker镜像"
	@echo "make release 交叉编译生成各平台 release 版本"
	@echo "make clean 清理构建产物"



	