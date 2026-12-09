## 用法

来源：

- [README.md](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/README.md)
- [pg_liblinear.control](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear.control)
- [pg_liblinear--1.1.sql](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear--1.1.sql)
- [pg_liblinear--1.0--1.1.sql](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear--1.0--1.1.sql)
- [Makefile](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/Makefile)

使用 LIBLINEAR 训练二元逻辑回归模型并打分。

### 启用与使用

```sql
CREATE EXTENSION pg_liblinear;
SELECT pg_liblinear_train(ARRAY[0,1]::smallint[], ARRAY[[0.0],[1.0]]::double precision[]);
```

先安装 LIBLINEAR 运行库，再由超级用户创建扩展。`pg_liblinear_train_balanced` 按类别频次调整权重。`pg_liblinear_predict_probability` 按训练时的特征顺序计算类别 1 的概率。训练数据须能放入后端内存。随附的 SQL 支持从 1.0 升到 1.1。
