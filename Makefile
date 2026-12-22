Version ?= v0.16.0
TestProto = test/integration/testdata/AllTypes.proto
GeneratedRoot = build/generated

# 快照名默认取当前时间；用 := 只求值一次，避免同一次 make 内时间漂移
Snapshot ?= $(shell date +%Y-%m-%d_%H%M%S)
SnapshotRoot := build/generated_$(Snapshot)
# gen-diff 的对比基准与目标目录
Old ?=
New ?= $(GeneratedRoot)

.PHONY: build install test gen go csharp QiWa.rpc generated-build utils_coverage snapshot gen-diff

build:
	go build -ldflags "-X main.Version=$(Version)" -o ./build/hulu ./cmd/hulu/

install:
	go install -ldflags "-X main.Version=$(Version)" ./cmd/hulu/

test:
	go test ./cmd/... ./internal/... ./test/... ./dependencies/... ./templates/...

gen: go csharp

go: build
	./build/hulu -src=$(TestProto) -template.dir=builtin:golang -out=$(GeneratedRoot)/golang

csharp: build
	./build/hulu -src=$(TestProto) -template.dir=builtin:csharp -out=$(GeneratedRoot)/csharp

# 把 AllTypes.proto 的 golang/csharp 生成结果存为独立快照，便于前后对比
# 用法：make snapshot [Snapshot=before_fix]  -> build/generated_<Snapshot>/{golang,csharp}
snapshot: build
	@if [ -e "$(SnapshotRoot)" ]; then echo "$(SnapshotRoot) 已存在，请换一个 Snapshot 名称"; exit 1; fi
	./build/hulu -src=$(TestProto) -template.dir=builtin:golang -out=$(SnapshotRoot)/golang
	./build/hulu -src=$(TestProto) -template.dir=builtin:csharp -out=$(SnapshotRoot)/csharp
	@echo "snapshot: $(SnapshotRoot)"

# 对比两份生成结果（忽略编译产物）
# 用法：make gen-diff Old=build/generated_before_fix [New=build/generated_after_fix]
gen-diff:
	@if [ -z "$(Old)" ]; then echo "用法: make gen-diff Old=<目录> [New=<目录>，默认 $(GeneratedRoot)]"; exit 1; fi
	@diff -ru -x bin -x obj -x go.sum -x .DS_Store $(Old) $(New); \
		status=$$?; if [ $$status -eq 0 ]; then echo "无差异"; elif [ $$status -gt 1 ]; then exit $$status; fi

QiWa.rpc: build
	./build/hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:csharp/QiWa.rpc -out=$(GeneratedRoot)/rpc

generated-build: gen
	cd $(GeneratedRoot)/golang && go mod edit -replace=github.com/ahfuzhang/BaoHuLu=$(CURDIR) && go mod tidy && go test -run '^$$' ./...
	cd $(GeneratedRoot)/csharp && dotnet build AllTypes.csproj --nologo
	cd $(GeneratedRoot)/csharp && dotnet build Tests/AllTypes.Tests.csproj --nologo
	cd $(GeneratedRoot)/csharp && dotnet build Benchmarks/AllTypes.Benchmarks.csproj --nologo

util_converage_path=build/golang/utils/coverage

utils_coverage:
	mkdir -p $(util_converage_path)
	go test -coverprofile=$(util_converage_path)/coverage.out -v ./dependencies/golang/utils/...
	go tool cover -html=$(util_converage_path)/coverage.out -o $(util_converage_path)/coverage.html
