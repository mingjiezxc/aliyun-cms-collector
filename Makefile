SHELL := /bin/bash
.PHONY: all build  run  docker help release clean
BIN_FILE=aliyun-collection
DIST_DIR=dist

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
	@echo "🚀 准备发布版本..."
	@if ! command -v gh &> /dev/null; then \
		echo "❌ 错误: 未找到 GitHub CLI (gh) 命令。"; \
		echo "   请先根据文档安装: https://github.com/cli/cli#installation"; \
		exit 1; \
	fi
	@if ! git diff-index --quiet HEAD --; then \
		echo "❌ 错误: 你的 Git 工作区有未提交的更改。请先提交或暂存。"; \
		exit 1; \
	fi
	@echo "✅ Git 工作区干净，准备开始构建..."
	@last_tag=$$(git describe --tags --abbrev=0 2>/dev/null || true); \
	if [ -z "$$last_tag" ]; then \
		VERSION="v0.0.1"; \
	else \
		numver=$${last_tag#v}; \
		IFS='.' read -r MAJOR MINOR PATCH <<< "$$numver"; \
		PATCH=$$((PATCH + 1)); \
		VERSION="v$${MAJOR}.$${MINOR}.$${PATCH}"; \
	fi; \
	echo "ℹ️ 自动计算版本为: $$VERSION"; \
	echo "🛠️ 正在为 Linux, Windows, macOS 交叉编译..."; \
	mkdir -p $(DIST_DIR); \
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "$(DIST_DIR)/$(BIN_FILE)-linux-amd64" .; \
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "$(DIST_DIR)/$(BIN_FILE)-windows-amd64.exe" .; \
	GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$(DIST_DIR)/$(BIN_FILE)-macos-amd64" .; \
	if [ $$? -ne 0 ]; then echo "❌ 编译失败。"; exit 1; fi; \
	echo "✅ 编译成功！"; \
	echo "📦 正在打包文件..."; \
	cd $(DIST_DIR); \
	zip "$(BIN_FILE)-windows-amd64.zip" "$(BIN_FILE)-windows-amd64.exe"; \
	tar -czvf "$(BIN_FILE)-linux-amd64.tar.gz" "$(BIN_FILE)-linux-amd64"; \
	tar -czvf "$(BIN_FILE)-macos-amd64.tar.gz" "$(BIN_FILE)-macos-amd64"; \
	rm "$(BIN_FILE)-windows-amd64.exe" "$(BIN_FILE)-linux-amd64" "$(BIN_FILE)-macos-amd64"; \
	cd ..; \
	echo "✅ 打包完成！"; \
	echo "🔖 正在创建并推送 Git 标签: $$VERSION"; \
	git tag -a "$$VERSION" -m "Release $$VERSION"; \
	git push origin "$$VERSION"; \
	if [ $$? -ne 0 ]; then echo "❌ 推送标签失败。请检查你的 Git 远程配置和权限。"; exit 1; fi; \
	echo "✅ 标签已成功推送到远程仓库！"; \
	echo "🎉 正在创建 GitHub Release 并上传产物..."; \
	gh release create "$$VERSION" ./$(DIST_DIR)/* --title "Release $$VERSION" --generate-notes; \
	if [ $$? -ne 0 ]; then echo "❌ 创建 Release 失败。请检查 gh 是否已登录 (gh auth status) 并有足够权限。"; exit 1; fi; \
	echo "✅ 发布完成！"

help:
	@echo "make 格式化go代码 并编译生成二进制文件"
	@echo "make build 编译go代码生成二进制文件"
	@echo "make test 执行测试case"
	@echo "make run 直接运行程序"
	@echo "make docker 构建docker镜像"
	@echo "make release 交叉编译生成各平台 release 版本"
	@echo "make clean 清理构建产物"



	