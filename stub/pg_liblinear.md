## Usage

Sources:

- [README.md](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/README.md)
- [pg_liblinear.control](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear.control)
- [pg_liblinear--1.1.sql](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear--1.1.sql)
- [pg_liblinear--1.0--1.1.sql](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/pg_liblinear--1.0--1.1.sql)
- [Makefile](https://github.com/bojan-janjic-nz/pg_liblinear/blob/9dd74f487c6b4d489e13d5d8d6f1a83ce5b8654f/Makefile)

Fits and scores binary logistic regression models with LIBLINEAR.

### Enable and Use

```sql
CREATE EXTENSION pg_liblinear;
SELECT pg_liblinear_train(ARRAY[0,1]::smallint[], ARRAY[[0.0],[1.0]]::double precision[]);
```

Install the LIBLINEAR runtime before creating the extension as a superuser. `pg_liblinear_train_balanced` weights each class by its frequency. `pg_liblinear_predict_probability` returns the probability of class 1 using the training feature order. Training data must fit in backend memory. The supplied SQL supports upgrading from 1.0 to 1.1.
