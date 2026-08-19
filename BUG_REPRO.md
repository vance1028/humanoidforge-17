# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

请修复以下问题：分配窗口已经结束但状态仍是 queued 时，后台激活任务仍会把它改成 active。

期望行为：后台只能激活 starts_at 已到且 ends_at 尚未到的 queued 分配，过期分配保持原状态。

请只修改必要的生产代码，不得新增、删除或修改测试文件，不得跳过测试或放宽断言。

修复后请确保相关既有功能不受影响。

## 含 Bug 版本

- 仓库：vance1028/humanoidforge-17
- 仓库地址：https://github.com/vance1028/humanoidforge-17.git
- parent SHA：5263cac8e07b0a8079a76c9aa0bc152e0077d3a8

## 复现步骤

```bash
git clone -- https://github.com/vance1028/humanoidforge-17.git bug-repro
cd bug-repro
git checkout --detach 5263cac8e07b0a8079a76c9aa0bc152e0077d3a8
go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsQueued$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsQueued$" -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsQueued
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsQueued (0.58s)
FAIL
FAIL	personal-robot-control/internal/integration	0.586s
FAIL

```

stderr：

```text
warning: internal/integration/assignment_worker_test.go has type 100755, expected 100644
warning: internal/integration/assignment_worker_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestAssignmentWorkerLeavesEndedAssignmentsQueued$" -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsQueued
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsQueued (0.40s)
FAIL
FAIL	personal-robot-control/internal/integration	0.560s
FAIL

```

stderr：

```text
warning: internal/integration/assignment_worker_test.go has type 100755, expected 100644
warning: internal/integration/assignment_worker_test.go has type 100755, expected 100644

```

## 通过条件

修复后，后台只能激活 starts_at 已到且 ends_at 尚未到的 queued 分配，过期分配保持原状态。
定向验证 go test ./internal/integration -run '^TestAssignmentWorkerLeavesEndedAssignmentsQueued$' -count=1 -v 必须通过，相关包测试、go test ./... -count=1、go vet ./... 和 go build ./... 必须通过。
不得删除或跳过公开测试、降低断言强度或绕过目标业务逻辑。
