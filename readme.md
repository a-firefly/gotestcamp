## 要点

### 概念
- 单元测试
- 覆盖率测试
- 性能测试
- 集成测试
- 测试样例

### 测试命令

- 面向 package (官方推荐)
  不需要关心代码中的包依赖
- 面向 测试文件(xxx_test.go)
  需要关心同package 的其它文件


#### 黑色测试、白盒测试
- 白盒测试(推荐)：测试文件和被测文件 package 相同
  测试被别人使用的行为
  通过 `import` 引用被测文件，`go test`命令中不用列出被测文件
- 黑盒测试：测试文件和被测文件 package 不同
  深入被测文件内部实现细节
  不需要通过 `import` 引用被测文件，`go test`的文件模式下，需要列出被测文件

**go test + 相对路径/包的导入路径/文件路径**
- `go test`本质上是要测试 `package`
- `go test 相对路径`要测试的是相对路径下的`package`
- `go test 包的导入路径`要测试的是 `包的导入路径`所定位到的`package`

- `go test 文件路径`要测试的是指定的源代码
  `import` 的 `package` 不需要在 `go test` 中列出，同`package`的其他文件需要列出

相对路径：
  - .
  - ./coord
  - ./...
包的导入路径：
  - gotestcamp
  - gotestcamp/coord
    这是 package coordinate 的导入路径
执行对象有：
- package
  - 使用相对的 package 名。如 . ./...
    `package name` 可以是`gotestcamp`，也可以是`github/a-firefly/gotestcamp`

### 常用命令与解释
- `go test`/`go test .`	测试当前目录所在的包
- go test ./point	测试当前目录下 point 子目录的包
- go test ./...	递归测试当前目录及所有子目录的包
- go test ./point ./other	同时测试多个指定的包


    

> 说明：
> - `-v` 输出详细日志；`-run`/`-bench` 接收正则，`^Name$` 表示精确匹配。
> - 跑基准测试时强烈建议加 `-run=^$`，否则会先把所有单元测试也跑一遍。
> - 单文件测试需要把"测试文件 + 被测源文件"一起列出，否则会因找不到符号而编译失败；更常用的方式是直接以包为单位执行。
> - `-coverpkg=./...` 可让 A 包的测试统计 B 包代码的覆盖率，适合做整体项目覆盖率统计。

**go test命令会将每个TestXxx函数放在单独的goroutine中执行，保持相互之间的隔离性。**
**go test命令会将每个TestXxx函数放在单独的goroutine中执行，保持相互之间的隔离性。**

#### subtest
- 独立的错误处理逻辑 ??
- 独立的 goroutine
- 指定具体定测试用例 go test -run=TestAdd/Zero .

#### 单元测试
- 执行指定文件中的指定测试函数(单个、或一类函数)
  ```bash
  # 单个：精确匹配函数名（^$ 锚定）
  go test -v -run ^TestAdd$ ./path/to/pkg
  # 一类：使用正则匹配前缀
  go test -v -run ^TestAdd ./path/to/pkg
  # 指定单个文件 + 其依赖的被测文件一起编译运行
  go test -v -run ^TestAdd$ ./path/to/pkg/foo_test.go ./path/to/pkg/foo.go
  ```
- 执行整个测试文件中的测试函数
  ```bash
  # 把测试文件和被测源文件一起传入
  go test -v ./path/to/pkg/foo_test.go ./path/to/pkg/foo.go
  ```
- 执行整个包下的所有测试函数
  ```bash
  go test -v ./path/to/pkg
  ```
- 执行整个项目中的所有测试函数
  ```bash
  go test -v ./...
  ```

  t.Errorf 同 gorountine 后续的代码仍然会执行
  t.Fatalf 同 gorountine 后续的代码仍然会执行

### 本地目录模式、包列表模式
Go test runs in two different modes
- local directory mode
- package list mode
  会被缓存


#### 缓存测试结果
- 以单个package为单位进行缓存
  编译后的二进制未改变，再次执行相同的测试变量会取缓存
  只修改注释的话，不会导致编译后的二进制改变
- 相同的命令才会缓存
  `go test .` 和 `go test -v .` 不同
  `go test . -v` 和 `go test -v .` 相同

##### 指定文件列表测试
**不会缓存测试结果**
go test -v point_test.go
go test -v ./coord/point_test.go

#### 性能测试

一个对比记忆法
flag 类型	例子	可省略值吗
布尔型	-v、-race、-cover	✅ 可以单独写
字符串/数值型	-bench、-run、-count、-timeout	❌ 必须带值

go test -bench=Bench -v ./coord 默认行为是：先跑所有单元测试（TestXxx），再跑匹配的基准测试（BenchmarkXxx）。


- 执行指定文件中的指定测试函数(单个、或一类函数)
  ```bash
  # 单个：精确匹配
  go test -run=^$ -bench=^BenchmarkAdd$ -benchmem ./path/to/pkg
  # 一类：正则匹配前缀
  go test -run=^$ -bench=^BenchmarkAdd -benchmem ./path/to/pkg
  ```
- 执行整个测试文件中的测试函数
  ```bash
  go test -run=^$ -bench=. -benchmem ./path/to/pkg/foo_test.go ./path/to/pkg/foo.go
  ```
- 执行整个包下的所有测试函数
  ```bash
  go test -run=^$ -bench=. -benchmem ./path/to/pkg
  ```
- 执行整个项目中的所有测试函数
  ```bash
  go test -run=^$ -bench=. -benchmem ./...
  ```

## 示例测试

#### 覆盖率测试
- 指定文件的测试覆盖率
  ```bash
  # 把测试文件和被测源文件一起传入，并生成覆盖率文件
  go test -cover -coverprofile=cover.out ./path/to/pkg/foo_test.go ./path/to/pkg/foo.go
  # 查看每行覆盖详情（HTML）
  go tool cover -html=cover.out
  # 查看函数级覆盖详情
  go tool cover -func=cover.out
  ```
- 指定包的测试覆盖率
  ```bash
  go test -cover -coverprofile=cover.out ./path/to/pkg
  go tool cover -html=cover.out
  ```
- 整个项目的测试覆盖率
  ```bash
  # 统计当前包的覆盖率
  go test -cover -coverprofile=cover.out ./...
  # 跨包统计（被测代码可能在其它包中）
  go test -coverpkg=./... -coverprofile=cover.out ./...
  go tool cover -func=cover.out
  ```
- 有没有指定类型的测试覆盖率？
  ```bash
  # -covermode 可选三种统计方式
  #   set    : 是否被执行过（默认）
  #   count  : 每行被执行的次数
  #   atomic : 与 count 类似，并发安全（用于含 -race 场景）
  go test -covermode=set    -coverprofile=cover.out ./...
  go test -covermode=count  -coverprofile=cover.out ./...
  go test -covermode=atomic -coverprofile=cover.out -race ./...
  ```

#### 测试样例

# 为啥会报错: go test coordinate
# coordinate
package coordinate is not in std (/usr/local/go/src/coordinate)
FAIL    coordinate [setup failed]
FAIL

## 性能测试
基准测试