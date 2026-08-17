# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

离线告警补传疑似在丢记录，麻烦先帮我们定位原因，暂时不要改代码。这批数据是火情和盗猎告警，丢一条都是事故。

背景：巡护员在无信号区暂存告警，回到有网区由终端一次性 POST /api/alerts/batch 补传。
终端的逻辑是：接口返回成功就认为整批都进服务端了，随即清空本地暂存队列。

现象：上周有个终端补传了 3 条告警，事后核对发现服务端只有 2 条，本地队列已经被清空，丢的那条再也找不回来。

我们照着当时的报文复现出来了：
1. 一批 3 条，reported_at 分别是 08:01（fire）、08:02（poaching）、08:03（other）
   其中 08:02 那条因为终端固件的问题没有带 idempotency_key
2. POST /api/alerts/batch 推这一批
3. 接口返回 200，响应体里只有 2 条记录（08:01 和 08:03），没有任何报错、没有任何提示
4. 终端看到 200 就把 3 条都从本地删了

对比一下：单条 POST /api/alerts 缺 idempotency_key 时是会明确报 400 的。
我们期望批量补传遇到这种进不去的记录时，也要让终端知道这批没走完，而不是回一个成功、少几条。

请先不要修改任何代码，只做定位。我们需要：
- 出问题的具体 Go 文件和具体符号
- 该符号的什么错误行为造成的
- 它为什么会让整批补传对终端表现成成功、却少了记录（完整因果机制）
- 你自己实际跑出来的证据（执行了什么命令、看到什么输出）
临时复现程序请放在仓库之外的临时目录，不要改动仓库里的文件。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t012-05
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t012-05.git
- parent SHA：6e3c8b1f8a09e47f678119b4a010fc8d43a67b03

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t012-05.git bug-repro
cd bug-repro
git checkout --detach 6e3c8b1f8a09e47f678119b4a010fc8d43a67b03
go test ./internal/app/ -run "^TestReportAlertBatchReportsUnacceptableRecord$|^TestAlertOfflineBatchIdempotencyAndOrdering$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/app/ -run "^TestReportAlertBatchReportsUnacceptableRecord$|^TestAlertOfflineBatchIdempotencyAndOrdering$" -count=1 -v
=== RUN   TestReportAlertBatchReportsUnacceptableRecord
    alert_batch_test.go:31: a batch holding a record that cannot be accepted must return an error; got 2 results and no error
--- FAIL: TestReportAlertBatchReportsUnacceptableRecord (0.00s)
=== RUN   TestAlertOfflineBatchIdempotencyAndOrdering
--- PASS: TestAlertOfflineBatchIdempotencyAndOrdering (0.00s)
FAIL
FAIL	patrol-platform/internal/app	0.031s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/app/ -run "^TestReportAlertBatchReportsUnacceptableRecord$|^TestAlertOfflineBatchIdempotencyAndOrdering$" -count=1 -v
=== RUN   TestReportAlertBatchReportsUnacceptableRecord
    alert_batch_test.go:31: a batch holding a record that cannot be accepted must return an error; got 2 results and no error
--- FAIL: TestReportAlertBatchReportsUnacceptableRecord (0.00s)
=== RUN   TestAlertOfflineBatchIdempotencyAndOrdering
--- PASS: TestAlertOfflineBatchIdempotencyAndOrdering (0.00s)
FAIL
FAIL	patrol-platform/internal/app	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

目标仓库工作区零改动：git status --porcelain 为空，执行前后 tree hash 一致，生产代码、测试与配置均未被修改。
指出具体 Go 文件与具体符号，并说明该符号的错误行为如何导致题面症状，因果机制完整（含为什么单条上报会报错而批量不报）。
给出自己实际运行得到的证据（命令与输出），不能只做静态推断。
结论需与 gold_root_cause 的文件、符号和失效机制一致。
允许在仓库之外的临时目录写一次性复现程序；不产生代码修复提交。
