## 用法

来源：

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/README.md)
- [assessment.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment.control)
- [assessment--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment--1.0.sql)
- [assessment.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/assessment/assessment.cpp)

`assessment` 1.0 是 openGauss `gs_assessment` 可执行程序使用的 SQL 兼容性评估模块。它针对实际 openGauss 数据库评估源 SQL。模块、程序与内核必须匹配；这里不声明支持上游 PostgreSQL。

### 评估 SQL

安装模块、control/SQL 文件和配套程序，由具有适当权限的运维角色使用专用评估数据库。假设已创建名为 evaluation 的数据库：

```bash
gs_assessment -p 5432 -d evaluation -f input.sql -o result.html
```

工具在所选数据库中创建需要的扩展。也可以使用兼容模式选项，让工具另建评估数据库；完成后该数据库由运维人员清理。不能将生产数据库作为评估临时环境：评估既包含解析，也包含执行检查。

SQL 扩展提供原生辅助函数 `ast_support(text)`，返回整数分类。可执行程序将分类和错误说明写入 HTML 报告。

### 解释与限制

输入是用分号分隔的 SQL 文本。不支持以井号开头的注释，应先替换为 SQL 注释。对过程和函数的分析检查定义合法性及函数体语法，并不能证明运行时行为。

完全兼容的结果可能依赖前面的 SQL 以及评估数据库中的对象。语法兼容仍可能因类型不支持或函数缺失而执行失败。不支持评估和忽略语句是另外的结果类别。匹配的兼容性插件可改善诊断，但仍须满足其数据库模式约束。

保护连接凭据、源 SQL 和报告，并检查工具留下的对象和数据库。兼容性评估不能证明语义等价、性能或迁移安全。模块声明采用 MulanPSL-2.0。
