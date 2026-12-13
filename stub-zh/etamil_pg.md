## 用法

来源：

- [README.md](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/README.md)
- [etamil_pg.control](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/etamil_pg.control)
- [Cargo.toml](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/Cargo.toml)
- [lib.rs](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/src/lib.rs)
- [handler.rs](https://github.com/Maruff/eTamil_lang/blob/c8fc6acd80a0686491a515070d0d191ec9b71a8b/eTamil_pg/src/handler.rs)

`etamil_pg` 是 eTamil 的实验性 PostgreSQL 集成，SQL/control 版本为 0.0.1。它提供表达式和程序求值，以及不可信过程语言 `pletamil`。上游明确将其称为验证原型，而非完成的发行版；已记录的数据库测试覆盖 Linux x86-64 上的 PostgreSQL 14、16、17。

### 使用

安装匹配的文件后，由超级用户创建扩展：

```sql
CREATE EXTENSION etamil_pg;
SELECT etamil_expr('0.1 + 0.2');
SELECT etamil_eval('அச்சு("வணக்கம்");');
CREATE FUNCTION gst_total(amount numeric, rate numeric)
RETURNS numeric LANGUAGE pletamil AS $$
    திரும்பு amount * (1 + rate / 100);
$$;
SELECT gst_total(250.50, 18);
```

函数参数名成为程序变量；未命名参数依次使用 `arg1`、`arg2` 等名称。支持 numeric、各类整数、浮点、text/varchar、布尔值和 SQL NULL。不支持数组、复合结果、集合返回函数，以及 OUT/INOUT/VARIADIC 参数。

### 安全与运维

过程语言和扩展均不可信。语法允许列表拒绝导入、文件和网络访问及部分主机操作，但上游明确不将其视为安全沙箱。程序有一百万条指令和 256 层递归的上限，两者都不能限制任意内存分配或单个内置函数的开销。

启用 `check_function_bodies` 时，验证器会检查函数体；与具体值有关的错误在执行时发生。函数定义按后端缓存，每次调用仍会查询目录。Rust 分配的内存不计入 PostgreSQL 内存核算。长时间会话、并发使用和其他服务器版本仍未经上游验证。依赖时钟的函数不能声明为不可变。扩展 crate 声明 AGPL-3.0-or-later。
