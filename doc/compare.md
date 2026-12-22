# 目标

测试多个库，对比性能差异，输出性能报告。

# 步骤

* 主要处理两种类型：
  - AllTypes: 包含了所有可能出现的 protobuf 的类型
  - ValueTypes: 仅仅只包含值类型
* 先生成 AllTypes 和 ValueTypes 对应的 json 文件
* 把 BaoHuLu 的序列化/反序列化 代码写成对应的 benchmark 程序
  - 计算每秒的以下数值
    - 处理的字节数
    - 处理次数
    - 平均每次内存分配次数
    - 平均每次内存分配字节数
  - 核心指标是每秒处理字节数，以这个为基准，与其他库进行比较
* 比较的维度分为:
  - protobuf encode
  - protobuf decode
  - json encode
  - json decode
* 产生的数据
  - 2 种业务字段模式: AllTypes / ValueTypes
  - 2 种数据格式: protobuf / json
  - 2 种操作方式 encode / decode
  - 一共产生 2 * 2 * 2 = 8 种数据
* 待对比的库，如果是 golang，则可以生成对应的 benchmark 代码来测试
* 如果不是 golang，编译为二进制进行测试
* 待对比的库有:
  - https://github.com/goccy/go-json
  - simd json
  - https://github.com/go-faster/jx
  - bytedance sonic
  - buf 中推荐的性能好的库
  - google 版本的库
  - encoding/json
  - encoding/json/v2
  - VT 库
  - 通过网络搜索，把已知性能好和 star 很多的库拉下来进行性能对比

# 输出要求

* 把代码放在 ./test/benchmark/ 下面，一种待对比的库一个目录
* 每种库生成一个报告的 md 文件
* 生成一个全局的报告
  - 其中有柱图，可以看见各个库的性能排行榜
* 如果某个库的性能超过了 BaoHuLu，说明另一个库为什么更快，优势在哪里
* 创建分支，在分支里面生成测试代码。每完成一个库的测试，提交一次 PR
  - 使用本机已经安装的 ph 命令
* 深入思考，不要节约 token，反复验证，不要太早给出结论

